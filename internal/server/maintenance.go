package server

import (
	"archive/tar"
	"compress/gzip"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/gogongxt/imgroost/internal/media"
)

// Maintenance and serving share an exclusive process lock. No online copy of a live database.
func (s *Store) Backup(out io.Writer) error {
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	for _, name := range []string{"imgroost.db", "images", "trash"} {
		err := fs.WalkDir(s.root.FS(), name, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("not a regular file: %q", p)
			}
			f, e := s.root.Open(p)
			if e != nil {
				return e
			}
			defer f.Close()
			if e = tw.WriteHeader(&tar.Header{Name: p, Mode: 0600, Size: info.Size(), ModTime: info.ModTime()}); e != nil {
				return e
			}
			_, e = io.Copy(tw, f)
			return e
		})
		if err != nil {
			return err
		}
	}
	return errors.Join(tw.Close(), gz.Close())
}

func readImage(root *os.Root, p string) ([]byte, error) {
	f, e := root.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if len(data) > MaxBytes {
		return nil, media.ErrLimit
	}
	return data, e
}
func (s *Store) Doctor(out io.Writer) error {
	var status string
	if err := s.db.QueryRow("PRAGMA integrity_check").Scan(&status); err != nil {
		return err
	}
	if status != "ok" {
		return errors.New(status)
	}
	rows, e := s.db.Query("SELECT path,deleted,sha256 FROM images")
	if e != nil {
		return e
	}
	defer rows.Close()
	checked, bad := 0, 0
	for rows.Next() {
		var p string
		var deleted bool
		var h []byte
		if e = rows.Scan(&p, &deleted, &h); e != nil {
			return e
		}
		checked++
		data, err := readImage(s.root, original(p, deleted))
		if err != nil || !sameData(data, h) {
			fmt.Fprintf(out, "missing or changed: %q\n", p)
			bad++
		}
	}
	if e = rows.Err(); e != nil {
		return e
	}
	fmt.Fprintf(out, "SQLite ok; checked=%d missing_or_changed=%d\n", checked, bad)
	if bad > 0 {
		return errors.New("file verification failed")
	}
	return nil
}

func (s *Store) Import(source string, dry bool, out io.Writer) error {
	rebuild := source == ""
	var root *os.Root
	var err error
	if rebuild {
		root, err = s.root.OpenRoot("images")
	} else {
		root, err = os.OpenRoot(source)
	}
	if err != nil {
		return err
	}
	defer root.Close()
	srcInfo, e := root.Stat(".")
	if e != nil {
		return e
	}
	dstInfo, e := s.root.Stat("images")
	if e != nil {
		return e
	}
	if !rebuild && os.SameFile(srcInfo, dstInfo) {
		return errors.New("use reindex for the active images directory")
	}
	imported, skipped, failed := 0, 0, 0
	walkErr := fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == "." {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "cache" || d.Name() == "recycle" || strings.HasSuffix(d.Name(), "_auto_delete") {
				skipped++
				return fs.SkipDir
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			if os.SameFile(info, dstInfo) {
				return errors.New("source contains destination")
			}
			return nil
		}
		if !validPath(p) || !d.Type().IsRegular() {
			skipped++
			fmt.Fprintf(out, "skip: %q\n", p)
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		added, e := s.importFile(root, p, info.ModTime(), rebuild, dry)
		if e != nil {
			failed++
			fmt.Fprintf(out, "error: %q: %v\n", p, e)
		} else if added {
			imported++
		} else {
			skipped++
		}
		return nil
	})
	if walkErr != nil {
		return walkErr
	}
	if rebuild && !dry {
		if e := s.rebuildTrash(); e != nil {
			return e
		}
	}
	fmt.Fprintf(out, "dry_run=%t new=%d skipped=%d failed=%d\n", dry, imported, skipped, failed)
	if failed > 0 {
		return errors.New("some images were not imported; review the report")
	}
	return nil
}
func (s *Store) importFile(root *os.Root, p string, t time.Time, rebuild, dry bool) (bool, error) {
	data, err := readImage(root, p)
	if err != nil {
		return false, err
	}
	var existing []byte
	var deleted bool
	err = s.db.QueryRow("SELECT sha256,deleted FROM images WHERE path=?", p).Scan(&existing, &deleted)
	switch {
	case err == nil:
		if !sameData(data, existing) || deleted {
			return false, errors.New("name conflict; not overwritten")
		}
		if !rebuild {
			stored, e := readImage(s.root, original(p, false))
			if e != nil || !sameData(stored, existing) {
				return false, errors.New("destination missing or changed")
			}
			return false, nil
		}
		if dry {
			return false, nil
		}
		return false, s.rebuildThumb(p, data)
	case !errors.Is(err, sql.ErrNoRows):
		return false, err
	}
	if !rebuild {
		if _, e := s.root.Lstat(original(p, false)); !errors.Is(e, fs.ErrNotExist) {
			return false, errors.New("destination occupied")
		}
	}
	result, err := media.Process(data, "original", 85)
	if err != nil {
		return false, err
	}
	if contentType(p) != contentType("x."+result.Ext) {
		return false, errors.New("extension mismatch")
	}
	if dry {
		return true, nil
	}
	parts := strings.Split(path.Dir(p), "/")
	if len(parts) >= 3 {
		if d, e := time.ParseInLocation("2006/01/02", strings.Join(parts[len(parts)-3:], "/"), time.Local); e == nil {
			t = time.Date(d.Year(), d.Month(), d.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local)
		}
	}
	_, err = s.insert(p, path.Base(p), "import", t.Unix(), result, rebuild)
	if err != nil {
		return false, err
	}
	stored, e := readImage(s.root, original(p, false))
	if e != nil || !sameData(stored, digest(string(data))) {
		return false, errors.New("verification failed")
	}
	return true, nil
}
func (s *Store) rebuildThumb(p string, data []byte) error {
	result, e := media.Process(data, "original", 85)
	if e != nil {
		return e
	}
	return s.root.WriteFile(thumbName(p), result.Thumb, 0600)
}
func (s *Store) rebuildTrash() error {
	rows, e := s.db.Query("SELECT path,sha256 FROM images WHERE deleted=1")
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		var h []byte
		if e = rows.Scan(&p, &h); e != nil {
			return e
		}
		data, e := readImage(s.root, original(p, true))
		if e != nil {
			return e
		}
		if !sameData(data, h) {
			return fmt.Errorf("changed: %q", p)
		}
		if e = s.rebuildThumb(p, data); e != nil {
			return e
		}
	}
	return rows.Err()
}
