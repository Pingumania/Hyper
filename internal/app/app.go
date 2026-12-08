// Package app wires every Hyper route into one http.Handler.
package app

import (
	"database/sql"
	"net/http"
	"time"

	"hyper/internal/auth"
	"hyper/internal/db"
	"hyper/internal/httpapi"
	"hyper/internal/settings"
)

type Config struct {
	DB *sql.DB
	// Now is the only time source; every time decision goes through it.
	Now func() time.Time
	// Getenv reads the env overrides for instance settings.
	Getenv func(string) string
	// PublicURL is the external base URL, used for the OIDC redirect URI.
	PublicURL string
}

// New returns the whole app as one handler.
func New(cfg Config) http.Handler {
	q := db.New(cfg.DB)
	sessions := auth.Sessions{Q: q, Now: cfg.Now}
	store := settings.Store{DB: cfg.DB, Getenv: cfg.Getenv}
	oidc := &auth.OIDC{Sessions: sessions, Settings: store, PublicURL: cfg.PublicURL}
	mux := http.NewServeMux()
	mux.Handle("/api/", httpapi.API{Sessions: sessions, Settings: store, OIDC: oidc}.Handler())
	mux.HandleFunc("GET /{$}", placeholder)
	return mux
}

func placeholder(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte("<!doctype html><title>Hyper</title><p>Hyper is running.</p>\n"))
}
