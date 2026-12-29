package server

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGallerySearch(t *testing.T) {
	s, en := openTest(t)
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public, ImagePath: "/photos/"})
	check(t, err)
	c := client{t, h, map[string]*http.Cookie{}, ""}
	search := func(q, params string, status int) response {
		t.Helper()
		return c.api("images/search?"+params, response{"query": q}, status)
	}
	search("album", "", 401)
	c.api("login", credentials{User: "admin", Password: testPass, Code: en.Recovery[0]}, 200)
	search("album", "", 403)
	c.refresh(true)
	page := c.request(httptest.NewRequest("GET", admin+"/", nil), 200)
	if policy := page.Header().Get("Content-Security-Policy"); !strings.Contains(policy, "img-src 'self' data:;") || strings.Contains(policy, public) {
		t.Fatalf("unexpected image policy: %s", policy)
	}
	add := func(path, name string, size, created, deleted int) {
		t.Helper()
		_, err := s.db.Exec(`INSERT INTO images(path,name,size,width,height,created,deleted,sha256,source) VALUES(?,?,?,10,12,?,?,?,'web')`, path, name, size, created, deleted, digest(path))
		check(t, err)
	}
	add("2024/Album/海 边+日落#50%.png", "海 边+日落#50%.png", 200, 20, 0)
	add("2025/album/opaque.webp", "Screen_SHOT.PNG", 300, 10, 0)
	add("2025/album/another.png", "Screenshot.png", 100, 20, 0)
	add("2025/album/old.png", "Screen_SHOT.PNG", 800, 12, 1)
	ids := func(result response, want ...int) {
		t.Helper()
		items := result["items"].([]any)
		if len(items) != len(want) || result["total"] != float64(len(want)) {
			t.Fatalf("got %v, want %v", result, want)
		}
		for i, item := range items {
			if item.(map[string]any)["id"] != float64(want[i]) {
				t.Fatalf("got %v, want %v", result, want)
			}
		}
	}
	ids(search("AlBuM", "", 200), 3, 1, 2)
	ids(search(" screen ", "sort=oldest", 200), 2, 3)
	ids(search("_", "", 200), 2)
	ids(search("%", "", 200), 1)
	ids(search("海 边", "", 200), 1)
	ids(search("/photos/2025/album/", "", 200), 3, 2)
	ids(search("/i/2025/album/opaque", "", 200), 2)
	ids(search("https://previous.example.test/i/2025/album/opaque.webp", "", 200), 2)
	ids(search(public+"/photos/opaque.webp", "", 200))
	ids(search(public+"/photos/", "", 200))
	ids(search(public, "", 200))
	ids(search(public+"/photos/2025/album/old.png", "trash=1", 200), 4)
	ids(search("screen", "start=10&end=20", 200), 2)
	ids(search("screen", "start=1&end=10", 200))
	ids(search("screen", "trash=1", 200), 4)
	ids(search("album", "sort=largest", 200), 2, 1, 3)
	ids(c.api("images?sort=smallest", nil, 200), 3, 1, 2)
	for _, prefix := range []string{"/photos/", "/i/"} {
		ids(search(public+prefix+"2024/Album/%E6%B5%B7%20%E8%BE%B9+%E6%97%A5%E8%90%BD%2350%25.png?v=5#view", "", 200), 1)
	}
	search("album", "sort=unknown", 400)
	search(strings.Repeat("x", 2049), "", 400)
	search("bad\x00query", "", 400)
	for i := range 61 {
		add(fmt.Sprintf("batch/%02d.png", i), "scan.png", 100, 11, 0)
	}
	last := search("batch", "sort=largest&page=2", 200)
	items := last["items"].([]any)
	if last["total"] != float64(61) || len(items) != 1 || items[0].(map[string]any)["id"] != float64(5) {
		t.Fatalf("unstable pagination: %v", last)
	}
}

func TestBatchImageChanges(t *testing.T) {
	s, en := openTest(t)
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public})
	check(t, err)
	c := client{t, h, map[string]*http.Cookie{}, ""}
	selection := response{"ids": []int{1, 2}}
	c.api("trash", selection, 401)
	c.api("login", credentials{User: "admin", Password: testPass, Code: en.Recovery[0]}, 200)
	c.api("purge", selection, 403)
	c.refresh(true)
	a, b, other := c.upload(200), c.upload(200), c.upload(200)
	oversized := make([]int, galleryPageSize+1)
	for i := range oversized {
		oversized[i] = i + 1
	}
	for _, bad := range []response{
		{"ids": []int{}}, {"ids": []int{1, 0}}, {"ids": []int{1, 1}}, {"id": 1, "ids": []int{2}},
		{"ids": oversized},
	} {
		c.api("trash", bad, 400)
	}
	get := func(item response, status int) {
		t.Helper()
		c.request(httptest.NewRequest("GET", item["url"].(string), nil), status)
	}
	batch := func(action string, ids []int, want ...any) {
		t.Helper()
		result := c.api(action, response{"ids": ids}, 200)
		if failed, ok := result["failed"].([]any); !ok || !slices.Equal(failed, want) {
			t.Fatalf("%s: got %v, want failures %v", action, result, want)
		}
	}
	get(a, 200)
	get(b, 200)
	batch("trash", []int{1, 2})
	get(a, 404)
	get(b, 404)
	get(other, 200)
	batch("restore", []int{1, 3, 2, 99}, 3.0, 99.0)
	get(a, 200)
	get(b, 200)
	c.api("trash", response{"id": 1}, 200)
	batch("trash", []int{1, 2}, 1.0)
	batch("purge", []int{1, 3, 2}, 3.0)
	get(other, 200)
	c.api("restore", response{"id": 1}, 404)
	c.api("restore", response{"id": 2}, 404)
	if c.api("images?trash=1", nil, 200)["total"] != 0.0 {
		t.Fatal("trash not empty after purge")
	}
}

func TestGalleryDates(t *testing.T) {
	s, en := openTest(t)
	h, err := s.Handler(Config{AdminURL: admin, PublicURL: public, ImagePath: "/i/"})
	check(t, err)
	c := client{t, h, map[string]*http.Cookie{}, ""}
	c.api("images?dates=UTC", nil, 401)
	c.api("login", credentials{User: "admin", Password: testPass, Code: en.Recovery[0]}, 200)
	c.refresh(true)
	c.api("images?dates=Unknown/Zone", nil, 400)

	add := func(path string, when int64, deleted bool) {
		t.Helper()
		_, err := s.db.Exec(`INSERT INTO images(path,name,size,width,height,created,deleted,sha256,source) VALUES(?,?,1,1,1,?,?,?,'web')`, path, path, when, deleted, digest(path))
		check(t, err)
	}
	// New York changes to daylight saving time on this 23-hour day.
	start := time.Date(2024, 3, 10, 5, 0, 0, 0, time.UTC).Unix()
	end := start + 23*3600
	add("trip/before.png", start-1, false)
	for i := range 60 {
		add(fmt.Sprintf("trip/%02d.png", i), start, false)
	}
	add("trip/last.png", end-1, false)
	add("trip/after.png", end, false)
	add("other.png", end, false)
	add("trash.png", end-1, true)

	assertDates := func(result response, want map[string]any) {
		t.Helper()
		if dates, ok := result["dates"].(map[string]any); !ok || !maps.Equal(dates, want) {
			t.Fatalf("dates: got %v, want %v", result["dates"], want)
		}
	}
	const zone = "dates=America%2FNew_York"
	result := c.api(fmt.Sprintf("images/search?%s&start=%d&end=%d&page=2&sort=oldest", zone, start, end), response{"query": "trip"}, 200)
	assertDates(result, map[string]any{"2024-03-09": 1.0, "2024-03-10": 61.0, "2024-03-11": 1.0})
	if result["total"] != 61.0 || len(result["items"].([]any)) != 1 {
		t.Fatalf("expected the last item from the selected day: %v", result)
	}
	assertDates(c.api("images?dates=UTC", nil, 200), map[string]any{"2024-03-10": 61.0, "2024-03-11": 3.0})
	assertDates(c.api("images?trash=1&"+zone, nil, 200), map[string]any{"2024-03-10": 1.0})
	assertDates(c.api("images/search?"+zone, response{"query": "missing"}, 200), map[string]any{})
}
