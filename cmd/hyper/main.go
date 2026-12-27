// Command hyper runs the Hyper server.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"hyper/internal/app"
	"hyper/internal/auth"
	"hyper/internal/db"
)

// config holds the env-only bootstrap settings; every other setting lives in SQLite.
type config struct {
	ListenAddr    string
	DataDir       string
	PublicURL     string
	AdminUsername string
	AdminPassword string
}

func loadConfig(getenv func(string) string) (config, error) {
	c := config{
		ListenAddr:    getenv("HYPER_LISTEN_ADDR"),
		DataDir:       getenv("HYPER_DATA_DIR"),
		PublicURL:     getenv("HYPER_PUBLIC_URL"),
		AdminUsername: getenv("HYPER_ADMIN_USERNAME"),
		AdminPassword: getenv("HYPER_ADMIN_PASSWORD"),
	}
	if c.ListenAddr == "" {
		c.ListenAddr = ":8080"
	}
	if c.DataDir == "" {
		c.DataDir = "/data"
	}
	// Feed URLs, the OIDC redirect URI and one-time login links are built from it.
	if u, err := url.Parse(c.PublicURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return c, fmt.Errorf("HYPER_PUBLIC_URL must be an absolute http(s) URL, got %q", c.PublicURL)
	}
	if (c.AdminUsername == "") != (c.AdminPassword == "") {
		return c, errors.New("set both HYPER_ADMIN_USERNAME and HYPER_ADMIN_PASSWORD, or neither")
	}
	return c, nil
}

func openDB(ctx context.Context, cfg config) (*sql.DB, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return nil, fmt.Errorf("data dir: %w", err)
	}
	sqlDB, err := db.Open(filepath.Join(cfg.DataDir, "hyper.db"))
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, sqlDB, db.Migrations, filepath.Join(cfg.DataDir, "backups"), time.Now()); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return sqlDB, nil
}

// createFirstAdmin creates the env admin unless an enabled admin exists, so a username or password changed in the UI survives a restart.
func createFirstAdmin(ctx context.Context, q *db.Queries, username, password string) error {
	_, err := q.GetFirstAdmin(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.EnsureLocalUser(ctx, q, username, password, "admin")
	}
	if err != nil {
		return fmt.Errorf("get first admin: %w", err)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("hyper", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := strings.Join(os.Args[1:], " ")
	if cmd != "" && cmd != "admin reset-oidc" {
		return errors.New("usage: hyper [admin reset-oidc]")
	}
	sqlDB, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	if cmd == "admin reset-oidc" {
		return resetOIDC(ctx, sqlDB, os.Getenv, cfg.PublicURL, time.Now, os.Stdout)
	}
	if cfg.AdminUsername != "" {
		if err := createFirstAdmin(ctx, db.New(sqlDB), cfg.AdminUsername, cfg.AdminPassword); err != nil {
			return err
		}
	}

	appCfg := app.Config{DB: sqlDB, Now: time.Now, Getenv: os.Getenv, PublicURL: cfg.PublicURL, DataDir: cfg.DataDir, Wake: make(chan struct{}, 1)}
	go app.NewWorker(appCfg).Run(ctx)
	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           app.New(appCfg),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("hyper listening", "addr", cfg.ListenAddr, "data_dir", cfg.DataDir, "public_url", cfg.PublicURL)

	select {
	case err := <-errc:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
