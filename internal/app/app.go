// Package app wires every Hyper route into one http.Handler.
package app

import (
	"context"
	"database/sql"
	"net/http"
	"path/filepath"
	"time"

	"hyper/internal/auth"
	"hyper/internal/calendar"
	"hyper/internal/catalog"
	"hyper/internal/db"
	"hyper/internal/feed"
	"hyper/internal/httpapi"
	"hyper/internal/images"
	"hyper/internal/provider"
	"hyper/internal/provider/igdb"
	"hyper/internal/provider/tmdb"
	"hyper/internal/settings"
	"hyper/internal/syncer"
)

type Config struct {
	DB *sql.DB
	// Now is the only time source; every time decision goes through it. The zone of its times is the instance time zone (time.Now gives TZ).
	Now func() time.Time
	// Getenv reads the env overrides for instance settings.
	Getenv func(string) string
	// Providers replaces the real providers; tests pass fakes.
	Providers []provider.Provider
	// PublicURL is the external base URL, used for the OIDC redirect URI and Feed URLs.
	PublicURL string
	// DataDir is the data directory; cached images live in its images subdirectory.
	DataDir string
}

func (cfg Config) images() *images.Cache {
	return &images.Cache{DB: cfg.DB, Dir: filepath.Join(cfg.DataDir, "images"), Now: cfg.Now}
}

func (cfg Config) catalog() (*catalog.Catalog, settings.Store) {
	store := settings.Store{DB: cfg.DB, Getenv: cfg.Getenv}
	providers := cfg.Providers
	if providers == nil {
		providers = []provider.Provider{
			&tmdb.Client{BaseURL: tmdb.BaseURL, Token: func(ctx context.Context) (string, error) { return store.Get(ctx, "tmdb_api_key") }},
			&igdb.Client{BaseURL: igdb.BaseURL, TokenURL: igdb.TokenURL, Credentials: igdbCredentials(store), Now: cfg.Now},
		}
	}
	return &catalog.Catalog{DB: cfg.DB, Providers: providers, Now: cfg.Now, Settings: store}, store
}

// NewWorker returns the sync worker for the same database and providers as New.
func NewWorker(cfg Config) *syncer.Syncer {
	cat, store := cfg.catalog()
	return &syncer.Syncer{DB: cfg.DB, Catalog: cat, Settings: store, Images: cfg.images(), Now: cfg.Now}
}

// New returns the whole app as one handler.
func New(cfg Config) http.Handler {
	q := db.New(cfg.DB)
	sessions := auth.Sessions{Q: q, Now: cfg.Now}
	cat, store := cfg.catalog()
	oidc := &auth.OIDC{Sessions: sessions, Settings: store, PublicURL: cfg.PublicURL}
	cal := calendar.Calendar{Q: q, Settings: store, Now: cfg.Now}
	imgs := cfg.images()
	mux := http.NewServeMux()
	mux.Handle("/api/", httpapi.API{Sessions: sessions, Settings: store, OIDC: oidc, Catalog: cat, Q: q, Calendar: cal, Images: imgs, PublicURL: cfg.PublicURL}.Handler())
	mux.Handle("GET /feed/{token}", feed.Feed{Q: q, Calendar: cal})
	mux.Handle("GET /images/{item}/{key}", sessions.Require(imgs))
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
