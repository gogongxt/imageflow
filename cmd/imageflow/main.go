package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/gogongxt/imageflow/internal/server"
	"golang.org/x/term"
)

var version = "dev"

const usage = `ImageFlow — personal image hosting

  setup-code                                print a 15-minute browser setup code
  setup [--user admin] [--password-stdin]   enroll TOTP and print recovery codes
  reset-admin --confirm [setup flags]       replace credentials and revoke ALL sessions/devices
  serve                                     run the HTTP server
  import --source DIR [--dry-run]
  reindex [--dry-run]                       index missing images and rebuild thumbnails
  doctor                                    verify database and indexed originals
  backup                                    stream offline tar.gz to stdout (contains secrets)
  healthcheck | version

See https://github.com/gogongxt/imageflow for configuration.`

func env(name, fallback string) string {
	if v := os.Getenv("IMAGEFLOW_" + name); v != "" {
		return v
	}
	return fallback
}
func main() {
	syscall.Umask(0077)
	if e := run(os.Args[1:]); e != nil {
		slog.Error("imageflow", "error", e)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		args = []string{"serve"}
	}
	cmd := args[0]
	args = args[1:]
	port := env("PORT", "8080")
	switch cmd {
	case "help", "--help", "-h":
		fmt.Println(usage)
		return nil
	case "version", "--version":
		fmt.Println(version)
		return nil
	case "healthcheck":
		client := http.Client{Timeout: 3 * time.Second}
		r, err := client.Get("http://127.0.0.1:" + port + "/healthz")
		if err != nil {
			return err
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			return errors.New(r.Status)
		}
		return nil
	case "setup-code":
		if len(args) != 0 {
			return errors.New(usage)
		}
		code, err := server.NewSetupCode(env("DATA_DIR", "./data"))
		if err != nil {
			return err
		}
		fmt.Println(code)
		return nil
	case "setup", "reset-admin", "reindex", "import":
	case "doctor", "serve", "backup":
		if len(args) > 0 {
			return errors.New(usage)
		}
	default:
		return errors.New(usage)
	}
	dir := env("DATA_DIR", "./data")
	s, err := server.Open(dir, cmd == "setup" || cmd == "serve")
	if err != nil {
		return err
	}
	defer s.Close()
	switch cmd {
	case "setup", "reset-admin":
		return setup(s, cmd, args)
	case "doctor":
		return s.Doctor(os.Stdout)
	case "backup":
		if term.IsTerminal(int(os.Stdout.Fd())) {
			return errors.New("redirect backup to a protected file")
		}
		return s.Backup(os.Stdout)
	case "import", "reindex":
		f := flag.NewFlagSet(cmd, flag.ContinueOnError)
		dry := f.Bool("dry-run", false, "validate without importing")
		var source string
		if cmd == "import" {
			f.StringVar(&source, "source", "", "read-only image directory")
		}
		if err = f.Parse(args); err != nil {
			return err
		}
		if f.NArg() > 0 || cmd == "import" && source == "" {
			return errors.New(usage)
		}
		return s.Import(source, *dry, os.Stdout)
	}
	quota, err := strconv.ParseInt(env("QUOTA_BYTES", "0"), 10, 64)
	if err != nil || quota < 0 {
		return errors.New("invalid IMAGEFLOW_QUOTA_BYTES")
	}
	cfg := server.Config{AdminURL: env("ADMIN_URL", "http://127.0.0.1:"+port), PublicURL: env("PUBLIC_URL", ""), TrustedProxies: env("TRUSTED_PROXIES", ""), ImagePath: env("IMAGE_PATH", "/i/"), Quota: quota, Version: version}
	h, err := s.Handler(cfg)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: env("BIND", "127.0.0.1") + ":" + port, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 100 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	slog.Info("ImageFlow", "version", version, "listen", srv.Addr)
	select {
	case e := <-done:
		return e
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
func setup(s *server.Store, cmd string, args []string) error {
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	user := f.String("user", "admin", "administrator username")
	stdin := f.Bool("password-stdin", false, "read password from stdin")
	confirm := f.Bool("confirm", false, "confirm reset-admin")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || cmd == "reset-admin" && !*confirm {
		return errors.New(usage)
	}
	var password string
	if *stdin {
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return errors.New("missing password on stdin")
		}
		password = scanner.Text()
	} else {
		for i, prompt := range []string{"New password (12+ bytes): ", "Confirm password: "} {
			fmt.Fprint(os.Stderr, prompt)
			b, e := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Fprintln(os.Stderr)
			if e != nil {
				return e
			}
			if i == 1 && password != string(b) {
				return errors.New("passwords do not match")
			}
			password = string(b)
		}
	}
	result, e := s.Setup(*user, password, cmd == "reset-admin")
	if e != nil {
		return e
	}
	fmt.Printf("Account: %s\nTOTP secret (SHA1, 6 digits, 30s): %s\nOne-time recovery codes (store offline):\n%s\n", *user, result.Secret, strings.Join(result.Recovery, "\n"))
	return nil
}
