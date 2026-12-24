package server

import (
	"bytes"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"image/png"
	"net/http"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
)

const loginTTL = 12 * 3600

// A pending secret must be verified by the same setup code or the same signed-in session.
type enrollment struct {
	id, secret, user string
	owner            []byte
	expires          int64
}

func (a *app) beginAccount(w http.ResponseWriter, r *http.Request, authenticated bool) bool {
	if !a.attempts.allow(a.ip(r)) {
		fail(w, 429, "Too many attempts. Try again in five minutes.", "尝试过多，请在 5 分钟后重试")
		return false
	}
	if !a.account.TryLock() {
		fail(w, 429, "Another account change is in progress. Try again shortly.", "正在处理另一项账号操作，请稍后重试")
		return false
	}
	if authenticated {
		if _, _, ok := a.current(r); !ok {
			a.account.Unlock()
			fail(w, 401, "Sign in again.", "请重新登录")
			return false
		}
	}
	return true
}
func userAgent(r *http.Request) string {
	agent := r.UserAgent()
	if len(agent) > 180 {
		agent = agent[:180]
	}
	return strings.ToValidUTF8(agent, "�")
}
func saveSession(tx *sql.Tx, value, agent string) error {
	_, err := tx.Exec("INSERT INTO sessions(hash,kind,agent,expires,csrf) VALUES(?,'session',?,?,?)", digest(value), agent, now()+loginTTL, random(32))
	return err
}

var errSetupCode = errors.New("invalid setup code")

func (a *app) checkSetup(w http.ResponseWriter, code string) bool {
	var initialized, valid bool
	err := a.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM admin),EXISTS(SELECT 1 FROM setup_code WHERE hash=? AND expires>?)`, digest(code), now()).Scan(&initialized, &valid)
	if err != nil {
		internal(w, err)
		return false
	}
	if initialized {
		fail(w, 409, "Setup is complete. Refresh to sign in.", "已完成初始化，请刷新后登录")
		return false
	}
	if !valid {
		fail(w, 403, "Invalid or expired setup code. Generate a new one on the server.", "初始化码无效或已过期，请从服务器重新获取")
		return false
	}
	return true
}

func (a *app) issueEnrollment(w http.ResponseWriter, user string, owner []byte) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "ImageFlow", AccountName: user})
	if err != nil {
		internal(w, err)
		return
	}
	img, err := key.Image(320, 320)
	if err != nil {
		internal(w, err)
		return
	}
	var buf bytes.Buffer
	if err = png.Encode(&buf, img); err != nil {
		internal(w, err)
		return
	}
	a.pending = enrollment{random(32), key.Secret(), user, owner, now() + 600}
	send(w, 200, response{"enrollment": a.pending.id, "secret": key.Secret(), "qr": "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())})
}
func (a *app) setupTOTP(w http.ResponseWriter, r *http.Request) {
	var in struct{ SetupCode, User string }
	if !parse(w, r, &in) || !a.beginAccount(w, r, false) {
		return
	}
	defer a.account.Unlock()
	if !a.checkSetup(w, in.SetupCode) {
		return
	}
	if !validUser(in.User) {
		fail(w, 400, "Enter a username of up to 64 bytes.", "请输入有效用户名（最多 64 字节）")
		return
	}
	a.issueEnrollment(w, in.User, digest(in.SetupCode))
}
func (a *app) confirm(w http.ResponseWriter, owner []byte, user, id, code string) (string, int64, bool) {
	p := a.pending
	if id == "" || p.expires <= now() || p.user != user || subtle.ConstantTimeCompare([]byte(id), []byte(p.id)) != 1 || subtle.ConstantTimeCompare(owner, p.owner) != 1 {
		fail(w, 400, "Enrollment expired. Start again.", "绑定已失效，请重新开始绑定")
		return "", 0, false
	}
	step := now() / 30
	for _, ts := range []int64{step, step - 1, step + 1} {
		expected, err := totp.GenerateCode(p.secret, time.Unix(30*ts, 0))
		if err != nil {
			internal(w, err)
			return "", 0, false
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(strings.TrimSpace(code))) == 1 {
			return p.secret, ts, true
		}
	}
	fail(w, 400, "Incorrect code. Check the time on your device and try again.", "验证码不正确，请检查设备时间后重试")
	return "", 0, false
}

// Credential changes and session rotation must commit together; never grant a new session on failure.
func (a *app) replaceIdentity(w http.ResponseWriter, r *http.Request, first bool, update func(*sql.Tx) ([]string, error)) {
	value := random(32)
	var recovery []string
	err := a.transaction(func(tx *sql.Tx) error {
		if !first {
			var valid bool
			if e := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE hash=? AND kind='session' AND expires>?)", a.cookie(r, "session"), now()).Scan(&valid); e != nil {
				return e
			}
			if !valid {
				return sql.ErrNoRows
			}
		}
		var e error
		recovery, e = update(tx)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("DELETE FROM sessions"); e != nil {
			return e
		}
		return saveSession(tx, value, userAgent(r))
	})
	switch {
	case errors.Is(err, errSetupCode):
		fail(w, 403, "Setup code expired.", "初始化码已失效")
	case errors.Is(err, sql.ErrNoRows):
		fail(w, 401, "Sign in again.", "请重新登录")
	case errors.Is(err, errCode):
		fail(w, 400, "Enter a valid, unused authenticator or recovery code.", "动态验证码或恢复码无效，请使用未使用过的验证码")
	case err != nil:
		internal(w, err)
	default:
		a.pending = enrollment{}
		a.setCookie(w, "device", "", -1)
		a.setCookie(w, "session", value, loginTTL)
		if recovery == nil {
			recovery = []string{}
		}
		send(w, 200, response{"ok": true, "recovery": recovery})
	}
}
func (a *app) setup(w http.ResponseWriter, r *http.Request) {
	var in struct{ SetupCode, User, Password, Enrollment, Code string }
	if !parse(w, r, &in) || !a.beginAccount(w, r, false) {
		return
	}
	defer a.account.Unlock()
	if !a.checkSetup(w, in.SetupCode) {
		return
	}
	if !validUser(in.User) || !validPassword(in.Password) {
		fail(w, 400, "Check the username (up to 64 bytes) and password (12–512 bytes).", "请输入有效的用户名（最多 64 字节）和密码（12–512 字节）")
		return
	}
	secret, step := "", int64(-1)
	if in.Enrollment != "" || in.Code != "" {
		var ok bool
		secret, step, ok = a.confirm(w, digest(in.SetupCode), in.User, in.Enrollment, in.Code)
		if !ok {
			return
		}
	}
	a.replaceIdentity(w, r, true, func(tx *sql.Tx) ([]string, error) {
		res, err := tx.Exec("DELETE FROM setup_code WHERE hash=? AND expires>? AND NOT EXISTS (SELECT 1 FROM admin)", digest(in.SetupCode), now())
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return nil, errSetupCode
		}
		if err := createAdmin(tx, in.User, in.Password); err != nil {
			return nil, err
		}
		return setFactor(tx, secret, step)
	})
}
func (a *app) startTOTP(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if !parse(w, r, &in) || !a.beginAccount(w, r, true) {
		return
	}
	defer a.account.Unlock()
	secret, ok := a.verifyPassword(w, r, credentials{Password: in.Password}, false)
	if !ok {
		return
	}
	if secret != "" {
		fail(w, 409, "Two-factor authentication is already on.", "两步验证已开启")
		return
	}
	user, _, valid := a.current(r)
	if !valid {
		fail(w, 401, "Sign in again.", "请重新登录")
		return
	}
	a.issueEnrollment(w, user, a.cookie(r, "session"))
}
func (a *app) enableTOTP(w http.ResponseWriter, r *http.Request) {
	var in struct{ Enrollment, Code string }
	if !parse(w, r, &in) || !a.beginAccount(w, r, true) {
		return
	}
	defer a.account.Unlock()
	user, _, valid := a.current(r)
	if !valid {
		fail(w, 401, "Sign in again.", "请重新登录")
		return
	}
	secret, step, ok := a.confirm(w, a.cookie(r, "session"), user, in.Enrollment, in.Code)
	if !ok {
		return
	}
	a.replaceIdentity(w, r, false, func(tx *sql.Tx) ([]string, error) { return setFactor(tx, secret, step) })
}
func (a *app) changeFactor(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password, Code string }
	if !parse(w, r, &in) || !a.beginAccount(w, r, true) {
		return
	}
	defer a.account.Unlock()
	secret, ok := a.verifyPassword(w, r, credentials{Password: in.Password}, false)
	if !ok {
		return
	}
	if secret == "" {
		fail(w, 409, "Two-factor authentication is off.", "两步验证未开启")
		return
	}
	a.replaceIdentity(w, r, false, func(tx *sql.Tx) ([]string, error) {
		if err := checkFactor(tx, secret, strings.TrimSpace(in.Code)); err != nil {
			return nil, err
		}
		if r.URL.Path == "/api/security/totp/disable" {
			return setFactor(tx, "", -1)
		}
		return replaceRecovery(tx, true)
	})
}
func (a *app) changeAccount(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password, User, NewPassword, Code string }
	if !parse(w, r, &in) || !a.beginAccount(w, r, true) {
		return
	}
	defer a.account.Unlock()
	secret, ok := a.verifyPassword(w, r, credentials{Password: in.Password}, false)
	if !ok {
		return
	}
	if !validUser(in.User) || in.NewPassword != "" && !validPassword(in.NewPassword) {
		fail(w, 400, "Check the username (up to 64 bytes) and new password (12–512 bytes).", "请输入有效的用户名（最多 64 字节）和新密码（12–512 字节）")
		return
	}
	a.replaceIdentity(w, r, false, func(tx *sql.Tx) ([]string, error) {
		if secret != "" {
			if err := checkFactor(tx, secret, strings.TrimSpace(in.Code)); err != nil {
				return nil, err
			}
		}
		if in.NewPassword == "" {
			_, err := tx.Exec("UPDATE admin SET user=?", in.User)
			return nil, err
		}
		salt := []byte(random(16))
		_, err := tx.Exec("UPDATE admin SET user=?,salt=?,password=?", in.User, salt, passwordHash(in.NewPassword, salt))
		return nil, err
	})
}
