// Package app wires every Hyper route into one http.Handler.
package app

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"hyper/internal/auth"
	"hyper/internal/catalog"
	"hyper/internal/db"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
	"hyper/internal/provider/igdb"
	"hyper/internal/provider/tmdb"
	"hyper/internal/settings"
)

type Config struct {
	DB *sql.DB
	// Now is the only time source; every time decision goes through it.
	Now func() time.Time
	// Getenv reads the env overrides for instance settings.
	Getenv func(string) string
	// Providers replaces the real providers; tests pass fakes.
	Providers []provider.Provider
	// PublicURL is the external base URL, used for the OIDC redirect URI.
	PublicURL string
}

// New returns the whole app as one handler.
func New(cfg Config) http.Handler {
	q := db.New(cfg.DB)
	sessions := auth.Sessions{Q: q, Now: cfg.Now}
	store := settings.Store{DB: cfg.DB, Getenv: cfg.Getenv}
	providers := cfg.Providers
	if providers == nil {
		providers = []provider.Provider{
			&tmdb.Client{BaseURL: tmdb.BaseURL, Token: func(ctx context.Context) (string, error) { return store.Get(ctx, "tmdb_api_key") }},
			&igdb.Client{BaseURL: igdb.BaseURL, TokenURL: igdb.TokenURL, Credentials: igdbCredentials(store)},
		}
	}
	oidc := &auth.OIDC{Sessions: sessions, Settings: store, PublicURL: cfg.PublicURL}
	cat := &catalog.Catalog{DB: cfg.DB, Providers: providers, Now: cfg.Now}
	mux := http.NewServeMux()
	mux.Handle("/api/", httpapi.API{Sessions: sessions, Settings: store, OIDC: oidc, Catalog: cat, Q: q}.Handler())
	mux.HandleFunc("GET /{$}", placeholder)
	return mux
}

func igdbCredentials(store settings.Store) func(context.Context) (string, string, error) {
	return func(ctx context.Context) (string, string, error) {
		id, err := store.Get(ctx, "igdb_client_id")
		if err != nil {
			return "", "", err
		}
		secret, err := store.Get(ctx, "igdb_client_secret")
		return id, secret, err
	}
}

func placeholder(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte("<!doctype html><title>Hyper</title><p>Hyper is running.</p>\n"))
}
