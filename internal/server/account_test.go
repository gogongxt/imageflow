package server

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func unclaimed(t *testing.T) (*Store, *client) {
	t.Helper()
	s, err := Open(t.TempDir(), true)
	check(t, err)
	t.Cleanup(s.Close)
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public})
	check(t, err)
	c := &client{t, h, map[string]*http.Cookie{}, ""}
	if c.api("session", nil, 200)["setupRequired"] != true {
		t.Fatal("new instance not in setup state")
	}
	return s, c
}
func (c *client) refresh(totpEnabled bool) {
	c.t.Helper()
	info := c.api("session", nil, 200)
	if info["setupRequired"] != false || info["authenticated"] != true || info["totp"] != totpEnabled {
		c.t.Fatalf("unexpected session state: %#v", info)
	}
	csrf := info["csrf"].(string)
	if csrf == "" || csrf == c.csrf {
		c.t.Fatal("missing session rotation")
	}
	c.csrf = csrf
}
func enroll(t *testing.T, res response) string {
	t.Helper()
	qr, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(res["qr"].(string), "data:image/png;base64,"))
	check(t, e)
	_, e = png.Decode(bytes.NewReader(qr))
	check(t, e)
	code, e := totp.GenerateCode(res["secret"].(string), time.Now())
	check(t, e)
	return code
}
func TestFirstRun(t *testing.T) {
	s, c := unclaimed(t)
	c.request(httptest.NewRequest("GET", public+"/", nil), 404)
	in := response{"user": "管理员", "password": testPass}
	c.api("setup", in, 403)
	c.api("login", in, 409)
	expired, e := NewSetupCode(s.root.Name())
	check(t, e)
	_, e = s.db.Exec("UPDATE setup_code SET expires=0")
	check(t, e)
	in["setupCode"] = expired
	c.api("setup", in, 403)
	old, e := NewSetupCode(s.root.Name())
	check(t, e)
	code, e := NewSetupCode(s.root.Name())
	check(t, e)
	in["setupCode"] = old
	c.api("setup", in, 403)
	in["setupCode"] = code
	in["password"] = "short"
	c.api("setup", in, 400)
	in["password"] = testPass
	if len(c.api("setup", in, 200)["recovery"].([]any)) != 0 {
		t.Fatal("unexpected recovery codes")
	}
	c.refresh(false)
	c.api("security/recovery", response{"password": testPass}, 409)
	c.api("setup", in, 409)
	if _, e = NewSetupCode(s.root.Name()); e == nil {
		t.Fatal("issued another setup code")
	}
	c.api("logout", response{}, 200)
	c.api("login", credentials{User: "管理员", Password: testPass, Remember: true}, 200)
	c.refresh(false)
	if len(c.api("devices", nil, 200)["items"].([]any)) != 1 {
		t.Fatal("remembered a device without TOTP")
	}
}
func TestFirstRunWithTOTP(t *testing.T) {
	s, c := unclaimed(t)
	setup, e := NewSetupCode(s.root.Name())
	check(t, e)
	q := c.api("setup/totp", response{"setupCode": setup, "user": "a"}, 200)
	code := enroll(t, q)
	in := response{"user": "a", "password": testPass, "setupCode": setup, "enrollment": q["enrollment"], "code": "bad"}
	c.api("setup", in, 400)
	if c.api("session", nil, 200)["authenticated"] != false {
		t.Fatal("incomplete setup created a session")
	}
	in["code"] = code
	res := c.api("setup", in, 200)
	c.refresh(true)
	recovery := res["recovery"].([]any)
	if len(recovery) != 8 {
		t.Fatal("recovery count")
	}
	c.api("logout", response{}, 200)
	creds := credentials{User: "a", Password: testPass}
	c.api("login", creds, 202)
	creds.Code = code
	c.api("login", creds, 401)
	creds.Code = recovery[0].(string)
	c.api("login", creds, 200)
}
func TestAccountAndFactorChanges(t *testing.T) {
	s, c := unclaimed(t)
	setup, e := NewSetupCode(s.root.Name())
	check(t, e)
	c.api("setup", response{"user": "me", "password": testPass, "setupCode": setup}, 200)
	c.refresh(false)
	other := &client{t, c.h, map[string]*http.Cookie{}, ""}
	other.api("login", credentials{User: "me", Password: testPass}, 200)
	other.refresh(false)
	start := response{"password": testPass}
	q := c.api("security/totp/start", start, 200)
	code := enroll(t, q)
	enable := response{"enrollment": q["enrollment"], "code": code}
	other.api("security/totp/enable", enable, 400)
	recovery := c.api("security/totp/enable", enable, 200)["recovery"].([]any)
	c.refresh(true)
	other.api("devices", nil, 401)
	c.api("security/totp/enable", enable, 400)
	c.api("security/totp/disable", response{"password": testPass, "code": "nope"}, 400)
	c.api("security/totp/disable", response{"password": testPass, "code": recovery[1]}, 200)
	c.refresh(false)
	old := credentials{User: "me", Password: testPass}
	other.api("login", old, 200)
	other.refresh(false)
	c.api("security/account", response{"user": "me2", "password": "wrong", "newPassword": testPass + "2"}, 401)
	c.api("security/account", response{"user": "me2", "password": testPass, "newPassword": testPass + "2"}, 200)
	c.refresh(false)
	other.api("devices", nil, 401)
	other.api("login", old, 401)
	other.api("login", credentials{User: "me2", Password: testPass + "2"}, 200)
}

func TestProtectedEditsAndRecoveryRotation(t *testing.T) {
	s, en := openTest(t)
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public})
	check(t, err)
	c := &client{t, h, map[string]*http.Cookie{}, ""}
	other := &client{t, h, map[string]*http.Cookie{}, ""}
	c.api("security/recovery", response{}, 401)
	info := c.api("session", nil, 200)
	for _, key := range []string{"totp", "trusted", "csrf", "user"} {
		if _, found := info[key]; found {
			t.Fatalf("anonymous session exposes %s", key)
		}
	}
	c.api("login", credentials{User: "admin", Password: testPass, Code: en.Recovery[0], Remember: true}, 200)
	c.refresh(true)
	remaining := func(want int) {
		t.Helper()
		if got := c.api("devices", nil, 200)["recoveryRemaining"]; got != float64(want) {
			t.Fatalf("recovery codes remaining: got %v want %d", got, want)
		}
	}
	remaining(7)
	edit := response{"user": "renamed", "password": testPass}
	c.api("security/account", edit, 400)
	edit["code"] = en.Recovery[0]
	c.api("security/account", edit, 400)
	edit["code"], edit["newPassword"] = en.Recovery[1], "short"
	c.api("security/account", edit, 400)
	remaining(7)
	edit["newPassword"] = testPass + "!"
	c.api("security/account", edit, 200)
	c.refresh(true)
	remaining(6)
	creds := credentials{User: "renamed", Password: testPass + "!", Code: en.Recovery[2], Remember: true}
	other.api("login", creds, 200)
	other.refresh(true)
	remaining(5)
	rotate := response{"password": creds.Password, "code": en.Recovery[1]}
	c.api("security/recovery", rotate, 400)
	remaining(5)
	code, err := totp.GenerateCode(en.Secret, time.Now())
	check(t, err)
	rotate["code"] = code
	csrf := c.csrf
	c.csrf = ""
	c.api("security/recovery", rotate, 403)
	c.csrf = csrf
	fresh := c.api("security/recovery", rotate, 200)["recovery"].([]any)
	if len(fresh) != 8 {
		t.Fatal("expected eight replacement codes")
	}
	c.refresh(true)
	remaining(8)
	other.api("devices", nil, 401)
	creds.Code = ""
	other.api("login", creds, 202)
	for _, invalid := range []string{en.Recovery[3], code} {
		creds.Code = invalid
		other.api("login", creds, 401)
	}
	creds.Code = fresh[0].(string)
	other.api("login", creds, 200)
	remaining(7)
}

func TestForgetBrowserOnLogout(t *testing.T) {
	s, en := openTest(t)
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public})
	check(t, err)
	c := &client{t, h, map[string]*http.Cookie{}, ""}
	other := &client{t, h, map[string]*http.Cookie{}, ""}
	creds := credentials{User: "admin", Password: testPass, Remember: true}
	for i, browser := range []*client{c, other} {
		creds.Code = en.Recovery[i]
		browser.api("login", creds, 200)
		browser.refresh(true)
		if browser.api("session", nil, 200)["trusted"] != true {
			t.Fatal("trusted device not recognized")
		}
	}
	name := "__Host-if-device"
	remembered := c.cookies[name]
	c.api("logout", response{"forget": true}, 200)
	if c.cookies[name].MaxAge >= 0 {
		t.Fatal("device cookie not cleared")
	}
	c.cookies[name] = remembered
	creds.Code = ""
	c.api("login", creds, 202)
	other.api("logout", response{}, 200)
	other.api("login", creds, 200)
}

func TestImagePaths(t *testing.T) {
	s, _ := openTest(t)
	for _, prefix := range []string{"/api/", "/../", "/i/sub/", "images/", "//", "/p?q/"} {
		if _, e := s.Handler(Config{AdminURL: admin, ImagePath: prefix}); e == nil {
			t.Errorf("accepted %q", prefix)
		}
	}
	for _, prefix := range []string{"/", "/i/", "/img/photos/"} {
		a := app{Config: Config{PublicURL: public, ImagePath: prefix}}
		row := imageRow{Path: "2023/10/24/测 试#%.png"}
		a.links(&row, false)
		if want := public + prefix + "2023/10/24/%E6%B5%8B%20%E8%AF%95%23%25.png"; row.URL != want {
			t.Errorf("url=%s want=%s", row.URL, want)
		}
	}
}
