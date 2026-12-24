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
		return "__Host-ir-" + kind
	}
	return "ir-" + kind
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
			fail(w, 401, "请重新登录")
			return
		}
		if r.Method == "POST" && subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
			fail(w, 403, "请刷新页面后重试")
			return
		}
		next(w, r)
	}
}
func (a *app) sessionInfo(w http.ResponseWriter, r *http.Request) {
	user, csrf, ok := a.current(r)
	v := response{"authenticated": ok, "maxBytes": MaxBytes, "totp": true, "version": a.Version}
	if ok {
		v["user"] = user
		v["csrf"] = csrf
		v["publicURL"] = a.PublicURL
	}
	send(w, 200, v)
}

type credentials struct {
	User, Password, Code, Name string
	Remember                   bool
}

func (a *app) verifyPassword(w http.ResponseWriter, r *http.Request, in credentials, login bool) (string, bool) {
	if !a.attempts.allow(a.ip(r)) {
		fail(w, 429, "尝试过多，请在 5 分钟后重试")
		return "", false
	}
	select {
	case a.passwords <- struct{}{}:
		defer func() { <-a.passwords }()
	default:
		fail(w, 429, "请稍后重试")
		return "", false
	}
	var user, secret string
	var salt, hash []byte
	if e := a.db.QueryRow("SELECT user,salt,password,secret FROM admin").Scan(&user, &salt, &hash, &secret); e != nil {
		internal(w, e)
		return "", false
	}
	if subtle.ConstantTimeCompare(hash, passwordHash(in.Password, salt)) != 1 || login && user != in.User {
		fail(w, 401, "凭证无效")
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
	secret, ok := a.verifyPassword(w, r, in, true)
	if !ok {
		return
	}
	device := a.cookie(r, "device")
	var trusted int
	if e := a.db.QueryRow("SELECT count(*) FROM sessions WHERE hash=? AND kind='device' AND expires>?", device, now()).Scan(&trusted); e != nil {
		internal(w, e)
		return
	}
	if trusted == 0 && in.Code == "" {
		send(w, 202, response{"needCode": true})
		return
	}
	agent := r.UserAgent()
	if len(agent) > 180 {
		agent = agent[:180]
	}
	session, remember := random(32), random(32)
	const loginTTL = 12 * 3600
	const deviceTTL = 24 * 3600
	e := a.transaction(func(tx *sql.Tx) error {
		if trusted == 0 {
			if err := checkFactor(tx, secret, strings.TrimSpace(in.Code)); err != nil {
				return err
			}
		} else {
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
		if in.Remember && trusted == 0 {
			if _, err := tx.Exec("INSERT INTO sessions(hash,kind,agent,expires,csrf) VALUES(?,'device',?,?,'')", digest(remember), agent, now()+deviceTTL); err != nil {
				return err
			}
		}
		_, err := tx.Exec("INSERT INTO sessions(hash,kind,agent,expires,csrf) VALUES(?,'session',?,?,?)", digest(session), agent, now()+loginTTL, random(32))
		return err
	})
	if errors.Is(e, errCode) {
		fail(w, 401, "动态验证码或恢复码无效，已使用的验证码不能重复使用")
		return
	}
	if e != nil {
		internal(w, e)
		return
	}
	a.setCookie(w, "session", session, loginTTL)
	if in.Remember && trusted == 0 {
		a.setCookie(w, "device", remember, deviceTTL)
	}
	success(w)
}
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if _, e := a.db.Exec("DELETE FROM sessions WHERE hash=? AND kind='session'", a.cookie(r, "session")); e != nil {
		internal(w, e)
		return
	}
	a.setCookie(w, "session", "", -1)
	success(w)
}
func (a *app) revokeAll(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !parse(w, r, &in) {
		return
	}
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
	send(w, 200, response{"items": items})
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
func (a *app) tokens(w http.ResponseWriter, r *http.Request) {
	rows, e := a.db.Query("SELECT id,name,created FROM tokens ORDER BY id DESC")
	if e != nil {
		internal(w, e)
		return
	}
	defer rows.Close()
	items := []response{}
	for rows.Next() {
		var id, created int64
		var name string
		if e = rows.Scan(&id, &name, &created); e != nil {
			internal(w, e)
			return
		}
		items = append(items, response{"id": id, "name": name, "created": created})
	}
	if e = rows.Err(); e != nil {
		internal(w, e)
		return
	}
	send(w, 200, response{"items": items})
}
func (a *app) newToken(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !parse(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if len(in.Name) == 0 || len(in.Name) > 128 {
		fail(w, 400, "名称应为 1–128 字节")
		return
	}
	if _, ok := a.verifyPassword(w, r, in, false); !ok {
		return
	}
	key := random(32)
	if _, e := a.db.Exec("INSERT INTO tokens(name,hash,created) VALUES(?,?,?)", in.Name, digest(key), now()); e != nil {
		internal(w, e)
		return
	}
	send(w, 200, response{"token": key})
}
func (a *app) revokeToken(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID int64 }
	if !parse(w, r, &in) {
		return
	}
	if _, e := a.db.Exec("DELETE FROM tokens WHERE id=?", in.ID); e != nil {
		internal(w, e)
		return
	}
	success(w)
}
