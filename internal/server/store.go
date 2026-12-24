package server

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/argon2"
	"golang.org/x/sys/unix"
	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE admin(id INTEGER PRIMARY KEY CHECK(id=1), user TEXT NOT NULL, salt BLOB NOT NULL, password BLOB NOT NULL, secret TEXT NOT NULL, last_step INTEGER NOT NULL DEFAULT -1);
CREATE TABLE recovery(hash BLOB PRIMARY KEY);
CREATE TABLE sessions(id INTEGER PRIMARY KEY AUTOINCREMENT, hash BLOB NOT NULL UNIQUE, kind TEXT NOT NULL, agent TEXT NOT NULL, expires INTEGER NOT NULL, csrf TEXT NOT NULL);
CREATE TABLE tokens(id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, hash BLOB NOT NULL UNIQUE, created INTEGER NOT NULL);
CREATE TABLE images(id INTEGER PRIMARY KEY AUTOINCREMENT, path TEXT UNIQUE NOT NULL, name TEXT NOT NULL, size INTEGER NOT NULL, width INTEGER NOT NULL, height INTEGER NOT NULL, created INTEGER NOT NULL, deleted INTEGER NOT NULL DEFAULT 0, sha256 BLOB NOT NULL, source TEXT NOT NULL);
CREATE INDEX gallery ON images(deleted,created DESC,id DESC);
PRAGMA user_version=1;`

type Store struct {
	db   *sql.DB
	root *os.Root
	lock *os.File
}

func Open(dir string, initialize bool) (*Store, error) {
	if initialize {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(abs, "?#") {
		return nil, errors.New("unsupported data path")
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	s := &Store{root: root}
	ok := false
	defer func() {
		if !ok {
			s.Close()
		}
	}()
	s.lock, err = root.OpenFile(".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(s.lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return nil, errors.New("data directory locked; stop ImgRoost before maintenance")
	}
	const filename = "imgroost.db"
	if !initialize {
		if _, err = root.Stat(filename); err != nil {
			return nil, fmt.Errorf("run setup first: %w", err)
		}
	}
	for _, d := range []string{"images", "thumbs", "trash"} {
		if err = root.MkdirAll(d, 0700); err != nil {
			return nil, err
		}
	}
	s.db, err = sql.Open("sqlite", filepath.Join(abs, filename))
	if err != nil {
		return nil, err
	}
	s.db.SetMaxOpenConns(1)
	var v int
	if err = s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return nil, err
	}
	if v == 0 && initialize {
		if err = s.transaction(func(tx *sql.Tx) error { _, e := tx.Exec(schema); return e }); err != nil {
			return nil, err
		}
	} else if v != 1 {
		return nil, fmt.Errorf("unsupported database version %d", v)
	}
	if !initialize {
		var n int
		if err = s.db.QueryRow("SELECT count(*) FROM admin").Scan(&n); err != nil {
			return nil, err
		}
		if n != 1 {
			return nil, errors.New("no administrator; run setup")
		}
	}
	ok = true
	return s, nil
}
func (s *Store) Close() {
	if s.db != nil {
		s.db.Close()
	}
	if s.lock != nil {
		s.lock.Close()
	}
	s.root.Close()
}
func (s *Store) transaction(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func random(n int) string    { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }
func digest(v string) []byte { h := sha256.Sum256([]byte(v)); return h[:] }
func passwordHash(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
}

type Enrollment struct {
	Secret   string
	Recovery []string
}

func (s *Store) Setup(user, password string, reset bool) (Enrollment, error) {
	var result Enrollment
	if strings.TrimSpace(user) == "" || len(user) > 64 || len(password) < 12 || len(password) > 512 {
		return result, errors.New("use a nonempty username (max 64 bytes) and 12–512 byte password")
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "ImgRoost", AccountName: user})
	if err != nil {
		return result, err
	}
	result.Secret = key.Secret()
	salt := []byte(random(16))
	hash := passwordHash(password, salt)
	err = s.transaction(func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM admin").Scan(&n); err != nil {
			return err
		}
		if n > 0 && !reset {
			return errors.New("already initialized; use reset-admin to replace credentials")
		}
		if _, err := tx.Exec("DELETE FROM sessions; DELETE FROM tokens; DELETE FROM recovery; DELETE FROM admin;"); err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO admin(id,user,salt,password,secret) VALUES(1,?,?,?,?)", user, salt, hash, result.Secret); err != nil {
			return err
		}
		for range 8 {
			code := random(12)
			if _, err := tx.Exec("INSERT INTO recovery VALUES(?)", digest(code)); err != nil {
				return err
			}
			result.Recovery = append(result.Recovery, code)
		}
		return nil
	})
	return result, err
}

func now() int64 { return time.Now().Unix() }
