package server

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
)

func (a *app) cookieName(kind string) string {
	if a.secure {
		return "__Host-if-" + kind
	}
	return "if-" + kind
}
func (a *app) cookie(r *http.Request, kind string) []byte {
	c, e := r.Cookie(a.cookieName(kind))
	if e != nil || len(c.Value) != 64 {
		return nil
	}
	return digest(c.Value)
}
func (a *app) setCookie(w http.ResponseWriter, kind, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: a.cookieName(kind), Path: "/", Value: value, MaxAge: age, Secure: a.secure, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}
func (a *app) clear(w http.ResponseWriter) {
	for _, kind := range []string{"session", "device"} {
		a.setCookie(w, kind, "", -1)
	}
}
func (a *app) current(r *http.Request) (user, csrf string, ok bool) {
	hash := a.cookie(r, "session")
	if hash == nil {
		return
	}
	err := a.db.QueryRow("SELECT user,csrf FROM sessions CROSS JOIN admin WHERE kind='session' AND hash=? AND expires>?", hash, now()).Scan(&user, &csrf)
	return user, csrf, err == nil
}
func (a *app) protect(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, csrf, ok := a.current(r)
		if !ok {
			fail(w, 401, "Sign in again.", "请重新登录")
			return
		}
		if r.Method == "POST" && subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
			fail(w, 403, "Refresh the page and try again.", "请刷新页面后重试")
			return
		}
		next(w, r)
	}
}
func (a *app) trustedDevice(device []byte) (bool, error) {
	if device == nil {
		return false, nil
	}
	var trusted bool
	err := a.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM sessions WHERE kind='device' AND hash=? AND expires>?)`, device, now()).Scan(&trusted)
	return trusted, err
}
func (a *app) sessionInfo(w http.ResponseWriter, r *http.Request) {
	user, csrf, ok := a.current(r)
	var exists, enabled bool
	if err := a.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM admin),EXISTS(SELECT 1 FROM admin WHERE secret!='')`).Scan(&exists, &enabled); err != nil {
		internal(w, err)
		return
	}
	v := response{"authenticated": ok, "maxBytes": MaxBytes, "setupRequired": !exists, "version": a.Version}
	if ok {
		v["totp"] = enabled
		if device := a.cookie(r, "device"); enabled && device != nil {
			trusted, err := a.trustedDevice(device)
			if err != nil {
				internal(w, err)
				return
			}
			v["trusted"] = trusted
		}
		v["user"] = user
		v["csrf"] = csrf
		v["publicURL"] = a.PublicURL
	}
	send(w, 200, v)
}

type credentials struct {
	User, Password, Code string
	Remember             bool
}

func (a *app) verifyPassword(w http.ResponseWriter, r *http.Request, in credentials, login bool) (string, bool) {
	var user, secret string
	var salt, hash []byte
	if e := a.db.QueryRow("SELECT user,salt,password,secret FROM admin").Scan(&user, &salt, &hash, &secret); errors.Is(e, sql.ErrNoRows) {
		fail(w, 409, "Complete setup first.", "请先完成初始设置")
		return "", false
	} else if e != nil {
		internal(w, e)
		return "", false
	}
	if subtle.ConstantTimeCompare(hash, passwordHash(in.Password, salt)) != 1 || login && user != in.User {
		fail(w, 401, "Invalid credentials.", "凭证无效")
		return "", false
	}
	return secret, true
}

var errCode = errors.New("invalid second factor")

func checkFactor(tx *sql.Tx, secret, code string) error {
	if len(code) == 24 {
		res, err := tx.Exec("DELETE FROM recovery WHERE hash=?", digest(code))
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			return nil
		}
	}
	if len(code) == 6 {
		step := now() / 30
		for _, t := range []int64{step, step - 1, step + 1} {
			want, err := totp.GenerateCode(secret, time.Unix(30*t, 0))
			if err != nil {
				return err
			}
			if subtle.ConstantTimeCompare([]byte(code), []byte(want)) != 1 {
				continue
			}
			res, err := tx.Exec("UPDATE admin SET last_step=? WHERE last_step<?", t, t)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 1 {
				return nil
			}
		}
	}
	return errCode
}
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !parse(w, r, &in) {
		return
	}
	if !a.beginAccount(w, r, false) {
		return
	}
	defer a.account.Unlock()
	secret, ok := a.verifyPassword(w, r, in, true)
	if !ok {
		return
	}
	device := a.cookie(r, "device")
	trusted, err := a.trustedDevice(device)
	if err != nil {
		internal(w, err)
		return
	}
	if secret != "" && !trusted && in.Code == "" {
		send(w, 202, response{"needCode": true})
		return
	}
	agent := userAgent(r)
	session, remember := random(32), random(32)
	const deviceTTL = 24 * 3600
	e := a.transaction(func(tx *sql.Tx) error {
		if secret != "" && !trusted {
			if err := checkFactor(tx, secret, strings.TrimSpace(in.Code)); err != nil {
				return err
			}
		} else if secret != "" {
			var n int
			if err := tx.QueryRow("SELECT count(*) FROM sessions WHERE hash=? AND kind='device' AND expires>?", device, now()).Scan(&n); err != nil {
				return err
			}
			if n == 0 {
				return errCode
			}
		}
		if _, err := tx.Exec("DELETE FROM sessions WHERE expires<=? OR hash=?", now(), a.cookie(r, "session")); err != nil {
			return err
		}
		if secret != "" && in.Remember && !trusted {
			if _, err := tx.Exec("INSERT INTO sessions(hash,kind,agent,expires,csrf) VALUES(?,'device',?,?,'')", digest(remember), agent, now()+deviceTTL); err != nil {
				return err
			}
		}
		return saveSession(tx, session, agent)
	})
	if errors.Is(e, errCode) {
		fail(w, 401, "Enter a valid, unused authenticator or recovery code.", "动态验证码或恢复码无效，已使用的验证码不能重复使用")
		return
	}
	if e != nil {
		internal(w, e)
		return
	}
	a.setCookie(w, "session", session, loginTTL)
	if secret != "" && in.Remember && !trusted {
		a.setCookie(w, "device", remember, deviceTTL)
	}
	success(w)
}
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	var in struct{ Forget bool }
	if r.ContentLength != 0 && !parse(w, r, &in) {
		return
	}
	var device []byte
	if in.Forget {
		device = a.cookie(r, "device")
	}
	if _, e := a.db.Exec(`DELETE FROM sessions WHERE (kind='session' AND hash=?) OR (kind='device' AND hash=?)`, a.cookie(r, "session"), device); e != nil {
		internal(w, e)
		return
	}
	if in.Forget {
		a.clear(w)
	} else {
		a.setCookie(w, "session", "", -1)
	}
	success(w)
}
func (a *app) revokeAll(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !parse(w, r, &in) {
		return
	}
	if !a.beginAccount(w, r, true) {
		return
	}
	defer a.account.Unlock()
	if _, ok := a.verifyPassword(w, r, in, false); !ok {
		return
	}
	if _, e := a.db.Exec("DELETE FROM sessions"); e != nil {
		internal(w, e)
		return
	}
	a.clear(w)
	success(w)
}
func (a *app) devices(w http.ResponseWriter, r *http.Request) {
	rows, e := a.db.Query("SELECT id,kind,agent,expires,hash FROM sessions WHERE expires>? ORDER BY id DESC", now())
	if e != nil {
		internal(w, e)
		return
	}
	defer rows.Close()
	items := []response{}
	for rows.Next() {
		var id, expires int64
		var kind, agent string
		var hash []byte
		if e = rows.Scan(&id, &kind, &agent, &expires, &hash); e != nil {
			internal(w, e)
			return
		}
		items = append(items, response{"id": id, "kind": kind, "agent": agent, "expires": expires, "current": subtle.ConstantTimeCompare(hash, a.cookie(r, kind)) == 1})
	}
	if e = rows.Err(); e != nil {
		internal(w, e)
		return
	}
	var remaining int
	if err := a.db.QueryRow("SELECT count(*) FROM recovery").Scan(&remaining); err != nil {
		internal(w, err)
		return
	}
	send(w, 200, response{"items": items, "recoveryRemaining": remaining})
}
func (a *app) revoke(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID int64 }
	if !parse(w, r, &in) {
		return
	}
	if _, e := a.db.Exec("DELETE FROM sessions WHERE id=?", in.ID); e != nil {
		internal(w, e)
		return
	}
	success(w)
}
