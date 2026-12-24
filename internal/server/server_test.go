package server

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"golang.org/x/image/bmp"
)

const testPass = "local test fixture only"
const admin = "https://admin.example.test"
const public = "https://img.example.test"

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func openTest(t *testing.T) (*Store, Enrollment) {
	dir := t.TempDir()
	s, err := Open(dir, true)
	check(t, err)
	t.Cleanup(s.Close)
	if other, e := Open(dir, true); e == nil {
		other.Close()
		t.Fatal("maintenance lock missing")
	}
	en, err := s.Setup("admin", testPass, false)
	check(t, err)
	return s, en
}
func pic(t *testing.T) []byte {
	var buf bytes.Buffer
	check(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 12, 5))))
	return buf.Bytes()
}

type client struct {
	t       *testing.T
	h       http.Handler
	cookies map[string]*http.Cookie
	csrf    string
}

func (c *client) request(req *http.Request, status int) *httptest.ResponseRecorder {
	c.t.Helper()
	for _, cookie := range c.cookies {
		req.AddCookie(cookie)
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	if w.Code != status {
		c.t.Fatalf("%s %s: got %d want %d: %.200s", req.Method, req.URL, w.Code, status, w.Body.String())
	}
	for _, cookie := range w.Result().Cookies() {
		if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
			c.t.Fatal("cookie attributes")
		}
		c.cookies[cookie.Name] = cookie
	}
	return w
}
func (c *client) api(route string, payload any, status int) response {
	c.t.Helper()
	method := "GET"
	if payload != nil {
		method = "POST"
	}
	b, e := json.Marshal(payload)
	check(c.t, e)
	req := httptest.NewRequest(method, admin+"/api/"+route, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := c.request(req, status)
	var out response
	check(c.t, json.Unmarshal(w.Body.Bytes(), &out))
	return out
}
func (c *client) upload(status int) response {
	c.t.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	part, e := m.CreateFormFile("file", "图.png")
	check(c.t, e)
	_, e = part.Write(pic(c.t))
	check(c.t, e)
	check(c.t, m.WriteField("format", "webp"))
	check(c.t, m.Close())
	req := httptest.NewRequest("POST", admin+"/api/upload", &b)
	req.Header.Set("Content-Type", m.FormDataContentType())
	w := c.request(req, status)
	var out response
	check(c.t, json.Unmarshal(w.Body.Bytes(), &out))
	return out
}
func TestLifecycle(t *testing.T) {
	s, en := openTest(t)
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public})
	check(t, err)
	c := client{t, h, map[string]*http.Cookie{}, ""}
	c.request(httptest.NewRequest("GET", public+"/api/session", nil), 404)
	c.request(httptest.NewRequest("GET", admin+"/", nil), 200)
	c.api("images", nil, 401)
	c.upload(401)
	req := httptest.NewRequest("POST", admin+"/api/login", nil)
	req.Header.Set("Origin", public)
	c.request(req, 403)
	in := credentials{User: "admin", Password: testPass}
	c.api("login", in, 202)
	in.Code = "bad"
	c.api("login", in, 401)
	in.Code, err = totp.GenerateCode(en.Secret, time.Now())
	check(t, err)
	c.api("login", in, 200)
	c.api("login", in, 401)
	c.upload(403)
	c.csrf = c.api("session", nil, 200)["csrf"].(string)
	item := c.upload(200)
	url := item["url"].(string)
	if !strings.HasPrefix(url, public+"/i/") || !strings.HasSuffix(url, ".webp") {
		t.Fatal(url)
	}
	get := func(url string, status int) *httptest.ResponseRecorder {
		t.Helper()
		return c.request(httptest.NewRequest("GET", url, nil), status)
	}
	if get(url, 200).Header().Get("Content-Type") != "image/webp" {
		t.Fatal("wrong type")
	}
	get(admin+item["thumb"].(string), 200)
	if c.api("images", nil, 200)["total"] != float64(1) {
		t.Fatal("missing image")
	}
	id := response{"id": item["id"]}
	c.api("purge", id, 409)
	c.api("trash", id, 200)
	get(url, 404)
	c.api("restore", id, 200)
	get(url, 200)
	c.api("trash", id, 200)
	c.api("purge", id, 200)
	get(url, 404)
	c.api("logout", response{}, 200)
	c.api("images", nil, 401)
	in.Code = en.Recovery[0]
	in.Remember = true
	c.api("login", in, 200)
	c.csrf = c.api("session", nil, 200)["csrf"].(string)
	c.api("logout", response{}, 200)
	in.Code = ""
	c.api("login", in, 200)
	c.csrf = c.api("session", nil, 200)["csrf"].(string)
	c.api("revoke-all", credentials{Password: testPass}, 200)
	in.Code = en.Recovery[0]
	c.api("login", in, 401)
}
func TestImportBackupRestore(t *testing.T) {
	s, _ := openTest(t)
	source := t.TempDir()
	p := "42/2020/02/10/你好 world.png"
	data := pic(t)
	for _, f := range []string{p, "cache/ignored.png", "recycle/ignored.png", "notes.txt"} {
		full := filepath.Join(source, f)
		check(t, os.MkdirAll(filepath.Dir(full), 0700))
		check(t, os.WriteFile(full, data, 0600))
	}
	check(t, os.Symlink(filepath.Join(source, p), filepath.Join(source, "skip.png")))
	check(t, s.Import(source, true, io.Discard))
	if _, e := s.root.Stat("images/" + p); !os.IsNotExist(e) {
		t.Fatal("dry run modified storage")
	}
	check(t, s.Import(source, false, io.Discard))
	check(t, s.Import(source, false, io.Discard))
	check(t, s.Doctor(io.Discard))
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public, ImagePath: "/"})
	check(t, err)
	c := client{t, h, map[string]*http.Cookie{}, ""}
	for _, prefix := range []string{"/", "/i/"} {
		w := c.request(httptest.NewRequest("GET", public+prefix+"42/2020/02/10/你好%20world.png", nil), 200)
		if !bytes.Equal(w.Body.Bytes(), data) {
			t.Fatal("content changed")
		}
	}
	var backup bytes.Buffer
	check(t, s.Backup(&backup))
	rd, e := gzip.NewReader(&backup)
	check(t, e)
	defer rd.Close()
	tr := tar.NewReader(rd)
	dir := t.TempDir()
	count := 0
	for {
		hdr, e := tr.Next()
		if e == io.EOF {
			break
		}
		check(t, e)
		if hdr.Name != "imageflow.db" && hdr.Name != "images/"+p {
			t.Fatalf("unexpected %s", hdr.Name)
		}
		file := filepath.Join(dir, hdr.Name)
		check(t, os.MkdirAll(filepath.Dir(file), 0700))
		b, e := io.ReadAll(tr)
		check(t, e)
		check(t, os.WriteFile(file, b, 0600))
		count++
	}
	if count != 2 {
		t.Fatal(count)
	}
	restored, e := Open(dir, false)
	check(t, e)
	defer restored.Close()
	check(t, restored.Import("", false, io.Discard))
	check(t, restored.Doctor(io.Discard))
	if _, e = restored.root.Stat(thumbName(p)); e != nil {
		t.Fatal(e)
	}
	check(t, os.WriteFile(filepath.Join(source, p), []byte("modified"), 0600))
	if s.Import(source, false, io.Discard) == nil {
		t.Fatal("missed conflict")
	}
	check(t, s.Doctor(io.Discard))
}
func TestConfig(t *testing.T) {
	for _, u := range []string{"http://example.org", "https://a.test/path", "https://user@example.org", ""} {
		if _, err := origin(u); err == nil {
			t.Error(fmt.Sprintf("accepted %q", u))
		}
	}
}

func TestOriginalURLs(t *testing.T) {
	s, _ := openTest(t)
	source := t.TempDir()
	var bmpFile bytes.Buffer
	check(t, bmp.Encode(&bmpFile, image.NewRGBA(image.Rect(0, 0, 5, 4))))
	fname := "Album 01/2019/02/10/a+b#c.BMP"
	check(t, os.MkdirAll(filepath.Join(source, filepath.Dir(fname)), 0700))
	check(t, os.WriteFile(filepath.Join(source, fname), bmpFile.Bytes(), 0600))
	check(t, s.Import(source, false, io.Discard))
	for _, prefix := range []string{"/i/", "/", "/gallery/photos/"} {
		h, e := s.Handler(Config{AdminURL: admin, PublicURL: public, ImagePath: prefix})
		check(t, e)
		c := client{t, h, map[string]*http.Cookie{}, ""}
		w := c.request(httptest.NewRequest("GET", public+prefix+"Album%2001/2019/02/10/a+b%23c.BMP", nil), 200)
		if !bytes.Equal(w.Body.Bytes(), bmpFile.Bytes()) || w.Header().Get("Content-Type") != "image/bmp" {
			t.Fatal("changed BMP")
		}
	}
}
