package server

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gogongxt/imageflow/internal/media"
)

var types = map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp", ".gif": "image/gif", ".bmp": "image/bmp"}

func contentType(p string) string { return types[strings.ToLower(path.Ext(p))] }
func validPath(p string) bool {
	if !fs.ValidPath(p) || strings.ContainsAny(p, "\\\r\n\x00") || contentType(p) == "" {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if strings.HasPrefix(part, ".") || part == "cache" || part == "recycle" || strings.HasSuffix(part, "_auto_delete") {
			return false
		}
	}
	return true
}

type imageRow struct {
	ID      int64  `json:"id"`
	Path    string `json:"-"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Created int64  `json:"created"`
	URL     string `json:"url"`
	Thumb   string `json:"thumb"`
}

func (a *app) links(i *imageRow, trash bool) {
	preview := fmt.Sprintf("/api/preview/%d", i.ID)
	i.Thumb = preview + "?thumb=1"
	i.URL = preview
	if !trash {
		p := a.ImagePath + i.Path
		if a.ImagePath == "/" && (reserved(p) || strings.HasPrefix(i.Path, "i/")) {
			p = "/i/" + i.Path
		}
		i.URL = a.PublicURL + (&url.URL{Path: p}).EscapedPath()
	}
}

func (a *app) searchTerm(query string) (term string, exact bool) {
	term = strings.TrimSpace(query)
	if u, err := url.Parse(term); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		// Only the decoded path identifies a public image, even on an old hostname.
		term, exact = u.Path, true
	}
	if p, ok := strings.CutPrefix(term, "/i/"); ok {
		return p, exact
	}
	return strings.TrimPrefix(term, a.ImagePath), exact
}

const galleryPageSize = 60

func (a *app) gallery(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	trash := q.Get("trash") == "1"
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 || page > 10000000 {
		page = 1
	}
	start, end := int64(-1<<63), int64(1<<63-1)
	if q.Has("start") || q.Has("end") {
		var e1, e2 error
		start, e1 = strconv.ParseInt(q.Get("start"), 10, 64)
		end, e2 = strconv.ParseInt(q.Get("end"), 10, 64)
		if e1 != nil || e2 != nil || start >= end {
			fail(w, 400, "Invalid date range.", "无效日期范围")
			return
		}
	}
	order := "created DESC,id DESC"
	switch q.Get("sort") {
	case "", "newest":
	case "oldest":
		order = "created,id"
	case "largest":
		order = "size DESC,id DESC"
	case "smallest":
		order = "size,id"
	default:
		fail(w, 400, "Invalid sort order.", "排序方式无效")
		return
	}
	where := " FROM images WHERE deleted=?"
	args := []any{trash}
	// Keep searches out of request URLs and proxy access logs.
	if r.Method == http.MethodPost {
		var in struct{ Query string }
		if !parse(w, r, &in) {
			return
		}
		term, exact := a.searchTerm(in.Query)
		if len(term) > 2048 || strings.ContainsRune(term, 0) {
			fail(w, 400, "Invalid search text.", "搜索内容无效")
			return
		}
		if exact {
			where += " AND path=?"
			args = append(args, term)
		} else if term != "" {
			where += " AND (instr(lower(name),lower(?))>0 OR instr(lower(path),lower(?))>0)"
			args = append(args, term, term)
		}
	}
	ctx := r.Context()
	queryError := func(err error) {
		if ctx.Err() == nil {
			internal(w, err)
		}
	}
	filtered := where + " AND created>=? AND created<?"
	filteredArgs := append(args, start, end)
	result := response{}
	var count int
	// Date choices span the whole search, not just the selected period or page.
	if zone := q.Get("dates"); zone != "" {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			fail(w, 400, "Invalid time zone.", "无效时区")
			return
		}
		rows, err := a.db.QueryContext(ctx, "SELECT created"+where, args...)
		if err != nil {
			queryError(err)
			return
		}
		days, total, err := galleryDates(rows, loc, start, end)
		if err != nil {
			queryError(err)
			return
		}
		result["dates"] = days
		count = total
	} else if e := a.db.QueryRowContext(ctx, "SELECT COUNT(*)"+filtered, filteredArgs...).Scan(&count); e != nil {
		queryError(e)
		return
	}
	rows, e := a.db.QueryContext(ctx, "SELECT id,path,name,size,width,height,created"+filtered+" ORDER BY "+order+" LIMIT ? OFFSET ?", append(filteredArgs, galleryPageSize, (page-1)*galleryPageSize)...)
	if e != nil {
		queryError(e)
		return
	}
	defer rows.Close()
	items := []imageRow{}
	for rows.Next() {
		var i imageRow
		if e = rows.Scan(&i.ID, &i.Path, &i.Name, &i.Size, &i.Width, &i.Height, &i.Created); e != nil {
			queryError(e)
			return
		}
		a.links(&i, trash)
		items = append(items, i)
	}
	if e = rows.Err(); e != nil {
		queryError(e)
		return
	}
	result["items"], result["total"] = items, count
	send(w, 200, result)
}

func galleryDates(rows *sql.Rows, loc *time.Location, start, end int64) (map[string]int, int, error) {
	defer rows.Close()
	days := make(map[string]int)
	total := 0
	for rows.Next() {
		var created int64
		if err := rows.Scan(&created); err != nil {
			return nil, 0, err
		}
		days[time.Unix(created, 0).In(loc).Format(time.DateOnly)]++
		if created >= start && created < end {
			total++
		}
	}
	return days, total, rows.Err()
}

func (a *app) public(w http.ResponseWriter, r *http.Request, p string) {
	if !validPath(p) {
		http.NotFound(w, r)
		return
	}
	a.files.RLock()
	var id int64
	err := a.db.QueryRow("SELECT id FROM images WHERE path=? AND deleted=0", p).Scan(&id)
	var f *os.File
	if err == nil {
		f, err = a.root.Open("images/" + p)
	}
	a.files.RUnlock()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cache-Control", "public, no-cache")
	serveFile(w, r, f, contentType(p))
}
func serveFile(w http.ResponseWriter, r *http.Request, f *os.File, typ string) {
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || typ == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", typ)
	http.ServeContent(w, r, "", info.ModTime(), f)
}
func thumbName(p string) string { return fmt.Sprintf("thumbs/%x.jpg", digest(p)) }
func original(p string, trash bool) string {
	if trash {
		return "trash/" + p
	}
	return "images/" + p
}
func (a *app) preview(w http.ResponseWriter, r *http.Request) {
	a.files.RLock()
	var p string
	var trash bool
	err := a.db.QueryRow("SELECT path,deleted FROM images WHERE id=?", r.PathValue("id")).Scan(&p, &trash)
	var f *os.File
	typ := contentType(p)
	if err == nil {
		if r.URL.Query().Get("thumb") == "1" {
			f, err = a.root.Open(thumbName(p))
			typ = "image/jpeg"
		} else {
			f, err = a.root.Open(original(p, trash))
		}
	}
	a.files.RUnlock()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	serveFile(w, r, f, typ)
}

var errImageChanged = errors.New("image state changed")
var errDestination = errors.New("destination unavailable")

func (a *app) changeImage(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID  *int64
		IDs []int64
	}
	if !parse(w, r, &in) {
		return
	}
	if in.ID != nil && in.IDs == nil {
		err := a.changeOne(r.URL.Path, *in.ID)
		switch err {
		case nil:
			success(w)
		case sql.ErrNoRows:
			fail(w, 404, "Image not found.", "图片不存在")
		case errImageChanged:
			fail(w, 409, "This image has changed. Refresh the gallery.", "图片状态已更改")
		case errDestination:
			fail(w, 409, "The destination already exists or is unavailable.", "目标路径已存在或不可用")
		default:
			internal(w, err)
		}
		return
	}
	if in.ID != nil || len(in.IDs) == 0 || len(in.IDs) > galleryPageSize {
		fail(w, 400, "Select images from one page.", "请选择同一页的图片")
		return
	}
	seen := make(map[int64]bool, len(in.IDs))
	for _, id := range in.IDs {
		if id <= 0 || seen[id] {
			fail(w, 400, "Invalid image selection.", "选择的图片无效")
			return
		}
		seen[id] = true
	}
	// Filesystem operations cannot be rolled back as a batch. Report each failure separately.
	failed := []int64{}
	for _, id := range in.IDs {
		if r.Context().Err() != nil {
			return
		}
		if err := a.changeOne(r.URL.Path, id); err != nil {
			failed = append(failed, id)
			if err != sql.ErrNoRows && err != errImageChanged && err != errDestination {
				slog.Error("image change failed", "id", id, "error", err)
			}
		}
	}
	send(w, 200, response{"failed": failed})
}

func (a *app) changeOne(action string, id int64) error {
	a.files.Lock()
	defer a.files.Unlock()
	var p string
	var deleted bool
	if err := a.db.QueryRow("SELECT path,deleted FROM images WHERE id=?", id).Scan(&p, &deleted); err != nil {
		return err
	}
	if (action == "/api/trash") == deleted {
		return errImageChanged
	}
	from := original(p, deleted)
	if action == "/api/purge" {
		for _, file := range []string{from, thumbName(p)} {
			if err := a.root.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		_, err := a.db.Exec("DELETE FROM images WHERE id=?", id)
		return err
	}
	to := original(p, !deleted)
	if err := a.root.MkdirAll(path.Dir(to), 0700); err != nil {
		return err
	}
	if _, err := a.root.Lstat(to); !errors.Is(err, fs.ErrNotExist) {
		return errDestination
	}
	if err := a.root.Rename(from, to); err != nil {
		return err
	}
	if _, err := a.db.Exec("UPDATE images SET deleted=? WHERE id=?", !deleted, id); err != nil {
		return errors.Join(err, a.root.Rename(to, from))
	}
	return nil
}

func (a *app) upload(w http.ResponseWriter, r *http.Request) {
	select {
	case a.uploads <- struct{}{}:
		defer func() { <-a.uploads }()
	case <-r.Context().Done():
		return
	case <-time.After(30 * time.Second):
		fail(w, 429, "Upload queue busy. Try again shortly.", "上传队列繁忙")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxBytes+65536)
	if err := r.ParseMultipartForm(MaxBytes + 65536); err != nil {
		fail(w, 400, "Choose a file of at most 16 MiB.", "需要 multipart 表单，文件上限 16 MiB")
		return
	}
	f, header, e := r.FormFile("file")
	if e != nil {
		fail(w, 400, "Choose an image.", "请选择图片")
		return
	}
	defer f.Close()
	if header.Size > MaxBytes || len(header.Filename) > 512 {
		fail(w, 413, "The file or its name is too large.", "文件或文件名过大")
		return
	}
	data, e := io.ReadAll(f)
	if e != nil {
		fail(w, 400, "Could not read the file.", "读取失败")
		return
	}
	quality := 85
	if raw := r.PostForm.Get("quality"); raw != "" {
		quality, e = strconv.Atoi(raw)
		if e != nil || quality < 1 || quality > 100 {
			fail(w, 400, "Quality must be between 1 and 100.", "质量范围 1–100")
			return
		}
	}
	result, e := media.Process(data, r.PostForm.Get("format"), quality)
	if e != nil {
		switch {
		case errors.Is(e, media.ErrAnimated):
			fail(w, 422, "Keep the original format for animated images.", "动图仅支持原图上传")
		case errors.Is(e, media.ErrLimit):
			fail(w, 422, "This image exceeds the size or animation limits.", "图片尺寸或动图帧数超出限制")
		default:
			fail(w, 422, "Unsupported or invalid image.", "图片格式或尺寸不支持")
		}
		return
	}
	if a.Quota > 0 {
		var used int64
		if e = a.db.QueryRow("SELECT COALESCE(SUM(size),0) FROM images").Scan(&used); e != nil {
			internal(w, e)
			return
		}
		if used+int64(len(result.Data)) > a.Quota {
			fail(w, 507, "Storage quota exceeded.", "存储配额不足")
			return
		}
	}
	t := time.Now()
	p := t.Format("2006/01/02/") + random(16) + "." + result.Ext
	i, e := a.insert(p, header.Filename, "web", t.Unix(), result, false)
	if e != nil {
		internal(w, e)
		return
	}
	a.links(&i, false)
	send(w, 200, i)
}

func (s *Store) writeNew(name string, data []byte) error {
	if e := s.root.MkdirAll(path.Dir(name), 0700); e != nil {
		return e
	}
	f, e := s.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e != nil {
		s.root.Remove(name)
	}
	return e
}
func (s *Store) insert(p, name, source string, created int64, result media.Result, existing bool) (imageRow, error) {
	i := imageRow{Path: p, Name: name, Size: int64(len(result.Data)), Width: result.Width, Height: result.Height, Created: created}
	if !validPath(p) || contentType(p) != contentType("x."+result.Ext) {
		return i, errors.New("file extension does not match image")
	}
	file := original(p, false)
	if !existing {
		if err := s.writeNew(file, result.Data); err != nil {
			return i, err
		}
	}
	sum := sha256.Sum256(result.Data)
	thumb := thumbName(p)
	if e := s.root.WriteFile(thumb, result.Thumb, 0600); e != nil {
		if !existing {
			s.root.Remove(file)
		}
		return i, e
	}
	res, e := s.db.Exec("INSERT INTO images(path,name,size,width,height,created,sha256,source) VALUES(?,?,?,?,?,?,?,?)", p, name, i.Size, i.Width, i.Height, created, sum[:], source)
	if e != nil {
		if !existing {
			s.root.Remove(file)
		}
		return i, e
	}
	i.ID, e = res.LastInsertId()
	return i, e
}
func sameData(data, expected []byte) bool {
	h := sha256.Sum256(data)
	return bytes.Equal(h[:], expected)
}
