package server

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gogongxt/imgroost/internal/media"
)

var types = map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp", ".gif": "image/gif"}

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
		p := "/i/" + i.Path
		if a.HiddenPaths && !reserved("/"+i.Path) && !strings.HasPrefix(i.Path, "i/") {
			p = "/" + i.Path
		}
		i.URL = a.PublicURL + (&url.URL{Path: p}).EscapedPath()
	}
}
func (a *app) gallery(w http.ResponseWriter, r *http.Request) {
	trash := r.URL.Query().Get("trash") == "1"
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 || page > 10000000 {
		page = 1
	}
	start, end := int64(-1<<63), int64(1<<63-1)
	if q := r.URL.Query(); q.Has("start") || q.Has("end") {
		var e1, e2 error
		start, e1 = strconv.ParseInt(q.Get("start"), 10, 64)
		end, e2 = strconv.ParseInt(q.Get("end"), 10, 64)
		if e1 != nil || e2 != nil || start >= end {
			fail(w, 400, "无效日期范围")
			return
		}
	}
	const where = " FROM images WHERE deleted=? AND created>=? AND created<?"
	var count int
	if e := a.db.QueryRow("SELECT COUNT(*)"+where, trash, start, end).Scan(&count); e != nil {
		internal(w, e)
		return
	}
	rows, e := a.db.Query("SELECT id,path,name,size,width,height,created"+where+" ORDER BY created DESC,id DESC LIMIT 60 OFFSET ?", trash, start, end, (page-1)*60)
	if e != nil {
		internal(w, e)
		return
	}
	defer rows.Close()
	items := []imageRow{}
	for rows.Next() {
		var i imageRow
		if e = rows.Scan(&i.ID, &i.Path, &i.Name, &i.Size, &i.Width, &i.Height, &i.Created); e != nil {
			internal(w, e)
			return
		}
		a.links(&i, trash)
		items = append(items, i)
	}
	if e = rows.Err(); e != nil {
		internal(w, e)
		return
	}
	send(w, 200, response{"items": items, "total": count})
}
func (a *app) public(w http.ResponseWriter, r *http.Request) {
	p, ok := strings.CutPrefix(r.URL.Path, "/i/")
	if !ok {
		p = strings.TrimPrefix(r.URL.Path, "/")
	}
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
func (a *app) changeImage(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID int64 }
	if !parse(w, r, &in) {
		return
	}
	a.files.Lock()
	defer a.files.Unlock()
	var p string
	var deleted bool
	err := a.db.QueryRow("SELECT path,deleted FROM images WHERE id=?", in.ID).Scan(&p, &deleted)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 404, "图片不存在")
		return
	}
	if err != nil {
		internal(w, err)
		return
	}
	if (r.URL.Path == "/api/trash") == deleted {
		fail(w, 409, "图片状态已更改")
		return
	}
	from := original(p, deleted)
	if r.URL.Path == "/api/purge" {
		for _, file := range []string{from, thumbName(p)} {
			if e := a.root.Remove(file); e != nil && !errors.Is(e, fs.ErrNotExist) {
				internal(w, e)
				return
			}
		}
		if _, e := a.db.Exec("DELETE FROM images WHERE id=?", in.ID); e != nil {
			internal(w, e)
			return
		}
	} else {
		to := original(p, !deleted)
		if e := a.root.MkdirAll(path.Dir(to), 0700); e != nil {
			internal(w, e)
			return
		}
		if _, e := a.root.Lstat(to); !errors.Is(e, fs.ErrNotExist) {
			fail(w, 409, "目标路径已存在或不可用")
			return
		}
		if e := a.root.Rename(from, to); e != nil {
			internal(w, e)
			return
		}
		if _, e := a.db.Exec("UPDATE images SET deleted=? WHERE id=?", !deleted, in.ID); e != nil {
			internal(w, errors.Join(e, a.root.Rename(to, from)))
			return
		}
	}
	success(w)
}

func (a *app) token(key string) int64 {
	var id int64
	if len(key) != 64 || a.db.QueryRow("SELECT id FROM tokens WHERE hash=?", digest(key)).Scan(&id) != nil {
		return 0
	}
	return id
}
func (a *app) externalUpload(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	var id int64
	if key, ok := strings.CutPrefix(auth, "Bearer "); ok {
		id = a.token(key)
	}
	if id == 0 && (!a.LegacyForm || auth != "") {
		fail(w, 401, "需要有效上传令牌")
		return
	}
	a.receive(w, r, true, id)
}
func (a *app) upload(w http.ResponseWriter, r *http.Request) { a.receive(w, r, false, 0) }
func (a *app) receive(w http.ResponseWriter, r *http.Request, external bool, id int64) {
	select {
	case a.uploads <- struct{}{}:
		defer func() { <-a.uploads }()
	case <-r.Context().Done():
		return
	case <-time.After(30 * time.Second):
		fail(w, 429, "上传队列繁忙")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxBytes+65536)
	if err := r.ParseMultipartForm(MaxBytes + 65536); err != nil {
		fail(w, 400, "需要 multipart 表单，文件上限 16 MiB")
		return
	}
	source := "web"
	field := "file"
	if external {
		if id == 0 {
			id = a.token(r.PostForm.Get("token"))
		}
		if id == 0 {
			fail(w, 401, "需要有效上传令牌")
			return
		}
		source = fmt.Sprintf("token:%d", id)
		if len(r.MultipartForm.File["image"]) != 0 {
			field = "image"
		}
	}
	f, header, e := r.FormFile(field)
	if e != nil {
		fail(w, 400, "请选择图片")
		return
	}
	defer f.Close()
	if header.Size > MaxBytes || len(header.Filename) > 512 {
		fail(w, 413, "文件或文件名过大")
		return
	}
	data, e := io.ReadAll(f)
	if e != nil {
		fail(w, 400, "读取失败")
		return
	}
	quality := 85
	if raw := r.PostForm.Get("quality"); raw != "" {
		quality, e = strconv.Atoi(raw)
		if e != nil || quality < 1 || quality > 100 {
			fail(w, 400, "质量范围 1–100")
			return
		}
	}
	result, e := media.Process(data, r.PostForm.Get("format"), quality)
	if e != nil {
		msg := "图片格式或尺寸不支持"
		if errors.Is(e, media.ErrAnimated) {
			msg = "动图仅支持原图上传"
		}
		fail(w, 422, msg)
		return
	}
	if a.Quota > 0 {
		var used int64
		if e = a.db.QueryRow("SELECT COALESCE(SUM(size),0) FROM images").Scan(&used); e != nil {
			internal(w, e)
			return
		}
		if used+int64(len(result.Data)) > a.Quota {
			fail(w, 507, "存储配额不足")
			return
		}
	}
	t := time.Now()
	p := t.Format("2006/01/02/") + random(16) + "." + result.Ext
	i, e := a.insert(p, header.Filename, source, t.Unix(), result, false)
	if e != nil {
		internal(w, e)
		return
	}
	a.links(&i, false)
	if external {
		send(w, 200, response{"code": 200, "result": "success", "url": i.URL, "srcName": i.Name, "id": i.ID, "message": "success"})
		return
	}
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
