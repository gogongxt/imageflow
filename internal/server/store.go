package server

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/argon2"
	"golang.org/x/sys/unix"
	_ "modernc.org/sqlite"
)

const dbName = "imageflow.db"
const setupSchema = `CREATE TABLE setup_code(id INTEGER PRIMARY KEY CHECK(id=1), hash BLOB NOT NULL, expires INTEGER NOT NULL); PRAGMA user_version=2;`

const schema = `
CREATE TABLE admin(id INTEGER PRIMARY KEY CHECK(id=1), user TEXT NOT NULL, salt BLOB NOT NULL, password BLOB NOT NULL, secret TEXT NOT NULL, last_step INTEGER NOT NULL DEFAULT -1);
CREATE TABLE recovery(hash BLOB PRIMARY KEY);
CREATE TABLE sessions(id INTEGER PRIMARY KEY AUTOINCREMENT, hash BLOB NOT NULL UNIQUE, kind TEXT NOT NULL, agent TEXT NOT NULL, expires INTEGER NOT NULL, csrf TEXT NOT NULL);
CREATE TABLE images(id INTEGER PRIMARY KEY AUTOINCREMENT, path TEXT UNIQUE NOT NULL, name TEXT NOT NULL, size INTEGER NOT NULL, width INTEGER NOT NULL, height INTEGER NOT NULL, created INTEGER NOT NULL, deleted INTEGER NOT NULL DEFAULT 0, sha256 BLOB NOT NULL, source TEXT NOT NULL);
CREATE INDEX gallery ON images(deleted,created DESC,id DESC);
` + setupSchema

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
		return nil, errors.New("data directory locked; stop ImageFlow before maintenance")
	}
	if _, e := root.Stat(dbName); errors.Is(e, os.ErrNotExist) && initialize {
		others, e := fs.Glob(root.FS(), "*.db")
		if e != nil {
			return nil, e
		}
		if len(others) > 0 {
			return nil, errors.New("a different database exists; restore it as imageflow.db in a new directory instead of initializing")
		}
	}
	if !initialize {
		if _, err = root.Stat(dbName); err != nil {
			return nil, fmt.Errorf("run setup first: %w", err)
		}
	}
	for _, d := range []string{"images", "thumbs", "trash"} {
		if err = root.MkdirAll(d, 0700); err != nil {
			return nil, err
		}
	}
	s.db, err = sql.Open("sqlite", filepath.Join(abs, dbName))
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
	} else if v == 1 {
		if err = s.transaction(func(tx *sql.Tx) error {
			_, e := tx.Exec("DELETE FROM sessions; DROP TABLE IF EXISTS tokens; " + setupSchema)
			return e
		}); err != nil {
			return nil, err
		}
	} else if v != 2 {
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

func validUser(user string) bool {
	return user != "" && user == strings.TrimSpace(user) && len(user) <= 64 && strings.IndexFunc(user, unicode.IsControl) == -1
}
func validPassword(pass string) bool {
	return len(pass) >= 12 && len(pass) <= 512 && strings.TrimSpace(pass) != ""
}

func (s *Store) Setup(user, password string, reset bool) (Enrollment, error) {
	var result Enrollment
	if !validUser(user) || !validPassword(password) {
		return result, errors.New("use a nonempty username (max 64 bytes) and 12–512 byte password")
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "ImageFlow", AccountName: user})
	if err != nil {
		return result, err
	}
	result.Secret = key.Secret()
	err = s.transaction(func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM admin").Scan(&n); err != nil {
			return err
		}
		if n > 0 && !reset {
			return errors.New("already initialized; use reset-admin to replace credentials")
		}
		if _, err := tx.Exec("DELETE FROM sessions; DELETE FROM admin;"); err != nil {
			return err
		}
		if err := createAdmin(tx, user, password); err != nil {
			return err
		}
		var err error
		result.Recovery, err = setFactor(tx, result.Secret, -1)
		return err
	})
	return result, err
}

func createAdmin(tx *sql.Tx, user, password string) error {
	salt := []byte(random(16))
	if _, err := tx.Exec("INSERT INTO admin(id,user,salt,password,secret) VALUES(1,?,?,?,'')", user, salt, passwordHash(password, salt)); err != nil {
		return err
	}
	_, err := tx.Exec("DELETE FROM setup_code")
	return err
}
func setFactor(tx *sql.Tx, secret string, step int64) ([]string, error) {
	if _, err := tx.Exec("UPDATE admin SET secret=?,last_step=? WHERE id=1", secret, step); err != nil {
		return nil, err
	}
	return replaceRecovery(tx, secret != "")
}

// Rotating recovery codes must not reset the authenticator's replay counter.
func replaceRecovery(tx *sql.Tx, enabled bool) ([]string, error) {
	if _, err := tx.Exec("DELETE FROM recovery"); err != nil {
		return nil, err
	}
	codes := []string{}
	if enabled {
		for range 8 {
			code := random(12)
			if _, err := tx.Exec("INSERT INTO recovery VALUES(?)", digest(code)); err != nil {
				return nil, err
			}
			codes = append(codes, code)
		}
	}
	return codes, nil
}

// The setup command may run in a second process while the server owns the maintenance lock.
// A single conditional statement issues a challenge only while no account exists.
func NewSetupCode(dir string) (string, error) {
	name, err := filepath.Abs(filepath.Join(dir, dbName))
	if err != nil {
		return "", err
	}
	if _, err = os.Stat(name); err != nil {
		return "", fmt.Errorf("start the server first: %w", err)
	}
	db, err := sql.Open("sqlite", name)
	if err != nil {
		return "", err
	}
	defer db.Close()
	code := random(12)
	res, err := db.Exec(`INSERT OR REPLACE INTO setup_code(id,hash,expires) SELECT 1,?,? WHERE NOT EXISTS (SELECT 1 FROM admin)`, digest(code), now()+900)
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return "", errors.New("already initialized")
	}
	return code, nil
}
func now() int64 { return time.Now().Unix() }
