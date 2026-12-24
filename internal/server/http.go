package server

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gogongxt/imageflow/web"
)

const MaxBytes = 16 << 20

type Config struct {
	AdminURL, PublicURL, TrustedProxies, Version string
	ImagePath                                    string
	Quota                                        int64
}
type app struct {
	*Store
	Config
	secure   bool
	proxies  []netip.Prefix
	uploads  chan struct{}
	account  sync.Mutex
	pending  enrollment
	attempts limiter
	files    sync.RWMutex
}
type response map[string]any

func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, en, zh string) {
	message := en
	if w.Header().Get("Content-Language") == "zh-CN" {
		message = zh
	}
	send(w, status, response{"error": message})
}
func success(w http.ResponseWriter) { send(w, 200, response{"ok": true}) }
func internal(w http.ResponseWriter, err error) {
	slog.Error("request failed", "error", err)
	fail(w, 500, "Internal server error.", "服务内部错误")
}
func parse(w http.ResponseWriter, r *http.Request, dst any) bool {
	typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if typ != "application/json" {
		fail(w, 415, "Expected a JSON request.", "需要 JSON 请求")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil || d.Decode(&struct{}{}) != io.EOF {
		fail(w, 400, "Invalid request.", "请求格式错误")
		return false
	}
	return true
}
func origin(value string) (*url.URL, error) {
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.String() != value || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return nil, errors.New("configure a bare HTTPS origin (HTTP only on localhost)")
	}
	return u, nil
}
func (s *Store) Handler(c Config) (http.Handler, error) {
	c.AdminURL = strings.TrimSuffix(c.AdminURL, "/")
	c.PublicURL = strings.TrimSuffix(c.PublicURL, "/")
	if c.PublicURL == "" {
		c.PublicURL = c.AdminURL
	}
	admin, err := origin(c.AdminURL)
	if err != nil {
		return nil, err
	}
	pub, err := origin(c.PublicURL)
	if err != nil {
		return nil, err
	}
	if c.ImagePath == "" {
		c.ImagePath = "/i/"
	}
	if !regexp.MustCompile(`^/([A-Za-z0-9_-]+/)*$`).MatchString(c.ImagePath) || strings.HasPrefix(c.ImagePath, "/api/") || (c.ImagePath != "/i/" && strings.HasPrefix(c.ImagePath, "/i/")) {
		return nil, errors.New("invalid IMAGEFLOW_IMAGE_PATH; use / or /directory/")
	}
	a := &app{Store: s, Config: c, secure: admin.Scheme == "https", uploads: make(chan struct{}, 1)}
	for _, item := range strings.Split(c.TrustedProxies, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if addr, e := netip.ParseAddr(item); e == nil {
			a.proxies = append(a.proxies, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		p, e := netip.ParsePrefix(item)
		if e != nil || p.Bits() == 0 {
			return nil, errors.New("invalid trusted proxy")
		}
		a.proxies = append(a.proxies, p)
	}
	mux := http.NewServeMux()
	for _, name := range []string{"index.html", "app.js", "app.css", "logo.svg"} {
		data, e := web.Assets.ReadFile(name)
		if e != nil {
			return nil, e
		}
		route := name
		if name == "index.html" {
			route = "{$}"
		}
		mux.HandleFunc("GET /"+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", map[string]string{"index.html": "text/html; charset=utf-8", "app.js": "text/javascript; charset=utf-8", "app.css": "text/css; charset=utf-8", "logo.svg": "image/svg+xml"}[name])
			w.Write(data)
		})
	}
	mux.HandleFunc("GET /api/session", a.sessionInfo)
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/setup", a.setup)
	mux.HandleFunc("POST /api/setup/totp", a.setupTOTP)
	for pattern, f := range map[string]http.HandlerFunc{
		"POST /api/logout": a.logout, "POST /api/revoke-all": a.revokeAll, "GET /api/devices": a.devices, "POST /api/revoke": a.revoke,
		"POST /api/security/account":      a.changeAccount,
		"POST /api/security/totp/start":   a.startTOTP,
		"POST /api/security/totp/enable":  a.enableTOTP,
		"POST /api/security/totp/disable": a.changeFactor,
		"POST /api/security/recovery":     a.changeFactor,
		"GET /api/images":                 a.gallery,
		"POST /api/images/search":         a.gallery,
		"GET /api/preview/{id}":           a.preview,
		"POST /api/upload":                a.upload,
		"POST /api/trash":                 a.changeImage, "POST /api/restore": a.changeImage, "POST /api/purge": a.changeImage,
	} {
		mux.HandleFunc(pattern, a.protect(f))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "private, no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		if r.URL.Path == "/healthz" && r.Method == "GET" {
			if s.db.PingContext(r.Context()) != nil {
				w.WriteHeader(503)
				return
			}
			success(w)
			return
		}
		isAdmin := strings.EqualFold(r.Host, admin.Host)
		isPublic := strings.EqualFold(r.Host, pub.Host)
		if isPublic && (r.Method == "GET" || r.Method == "HEAD") && !reserved(r.URL.Path) {
			if p, ok := strings.CutPrefix(r.URL.Path, "/i/"); ok {
				a.public(w, r, p)
				return
			}
			if p, ok := strings.CutPrefix(r.URL.Path, c.ImagePath); ok {
				a.public(w, r, p)
				return
			}
		}
		if !isAdmin {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			lang := "en"
			if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "zh") {
				lang = "zh-CN"
			}
			h.Set("Content-Language", lang)
		}
		if r.Method == "POST" && ((r.Header.Get("Origin") != "" && r.Header.Get("Origin") != c.AdminURL) || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
			fail(w, 403, "Request origin does not match this site.", "请求来源不匹配")
			return
		}
		mux.ServeHTTP(w, r)
	}), nil
}
func reserved(p string) bool {
	return p == "/" || p == "/app.css" || p == "/app.js" || p == "/logo.svg" || strings.HasPrefix(p, "/api/")
}
func (a *app) ip(r *http.Request) string {
	addr, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	ip := addr.Addr().Unmap()
	for _, p := range a.proxies {
		if p.Contains(ip) {
			if real, e := netip.ParseAddr(r.Header.Get("X-Real-IP")); e == nil {
				return real.Unmap().String()
			}
			break
		}
	}
	return ip.String()
}

type limiter struct {
	sync.Mutex
	until  int64
	counts map[string]int
}

func (l *limiter) allow(key string) bool {
	l.Lock()
	defer l.Unlock()
	if now() >= l.until {
		l.counts = map[string]int{}
		l.until = now() + int64(5*time.Minute/time.Second)
	}
	if l.counts["total"] >= 120 || l.counts[key] >= 15 {
		return false
	}
	l.counts["total"]++
	l.counts[key]++
	return true
}
