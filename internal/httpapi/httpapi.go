// Package httpapi serves the internal JSON API under /api, used only by the SPA.
package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strings"

	"hyper/internal/auth"
	"hyper/internal/calendar"
	"hyper/internal/catalog"
	"hyper/internal/db"
	"hyper/internal/images"
	"hyper/internal/settings"
)

type API struct {
	Sessions auth.Sessions
	Settings settings.Store
	Catalog  *catalog.Catalog
	Q        *db.Queries
	OIDC     *auth.OIDC
	Calendar calendar.Calendar
	Images   *images.Cache
	// PublicURL is the external base URL that Feed URLs start with.
	PublicURL string
}

// Handler returns the /api routes wrapped in the JSON-only and ETag rules.
func (a API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("GET /api/auth/oidc/login", a.OIDC.Login)
	mux.HandleFunc("GET /api/auth/oidc/callback", a.OIDC.Callback)
	mux.HandleFunc("GET /api/auth/link", a.Sessions.UseLoginLink)
	authed := http.NewServeMux()
	authed.HandleFunc("POST /api/logout", a.logout)
	authed.HandleFunc("GET /api/me", a.me)
	authed.HandleFunc("PATCH /api/me", a.patchMe)
	authed.HandleFunc("GET /api/search", a.search)
	authed.HandleFunc("GET /api/items/{id}", a.item)
	authed.HandleFunc("GET /api/discover", a.discover)
	authed.HandleFunc("GET /api/library", a.library)
	authed.HandleFunc("PUT /api/library/{id}", a.track)
	authed.HandleFunc("DELETE /api/library/{id}", a.untrack)
	authed.HandleFunc("GET /api/collections", a.listCollections)
	authed.HandleFunc("POST /api/collections", a.createCollection)
	authed.HandleFunc("PATCH /api/collections/{cid}", a.renameCollection)
	authed.HandleFunc("DELETE /api/collections/{cid}", a.deleteCollection)
	authed.HandleFunc("GET /api/collections/{cid}/items", a.collectionItems)
	authed.HandleFunc("PUT /api/collections/{cid}/items/{id}", a.addToCollection)
	authed.HandleFunc("DELETE /api/collections/{cid}/items/{id}", a.removeFromCollection)
	authed.HandleFunc("GET /api/calendar/month", a.calendarMonth)
	authed.HandleFunc("GET /api/calendar/year", a.calendarYear)
	authed.HandleFunc("GET /api/calendar/agenda", a.calendarAgenda)
	authed.HandleFunc("POST /api/feed", a.newFeed)
	authed.HandleFunc("GET /api/items/{id}/calendar.ics", a.itemCalendar)
	authed.HandleFunc("GET /api/changes", a.changes)
	authed.Handle("POST /api/items/{id}/refresh", requireAdmin(http.HandlerFunc(a.refresh)))
	authed.Handle("GET /api/users", requireAdmin(http.HandlerFunc(a.listUsers)))
	authed.Handle("PATCH /api/users/{uid}", requireAdmin(http.HandlerFunc(a.patchUser)))
	authed.Handle("DELETE /api/users/{uid}", requireAdmin(http.HandlerFunc(a.deleteUser)))
	authed.Handle("GET /api/settings", requireAdmin(http.HandlerFunc(a.getSettings)))
	authed.Handle("PATCH /api/settings", requireAdmin(http.HandlerFunc(a.patchSettings)))
	authed.Handle("POST /api/settings/oidc", requireAdmin(http.HandlerFunc(a.testOIDC)))
	mux.Handle("/api/", a.Sessions.Require(authed))
	return requireJSON(etag(mux))
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a API) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	c, err := a.Sessions.Login(r.Context(), req.Username, req.Password)
	if errors.Is(err, auth.ErrInvalidLogin) {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if errors.Is(err, auth.ErrDisabled) {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	http.SetCookie(w, c)
	w.WriteHeader(http.StatusNoContent)
}

func (a API) logout(w http.ResponseWriter, r *http.Request) {
	c, err := a.Sessions.Logout(r)
	if err != nil {
		internalError(w, err)
		return
	}
	http.SetCookie(w, c)
	w.WriteHeader(http.StatusNoContent)
}

// Me is the logged-in user, as returned by GET /api/me.
type Me struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	Region   string `json:"region"`
	Language string `json:"language"`
	// TimeZone is an IANA name like Europe/Berlin, empty until set; empty means the instance time zone.
	TimeZone string `json:"timeZone"`
	// HasFeed is true once the user created a Feed URL.
	HasFeed bool `json:"hasFeed"`
}

func (a API) me(w http.ResponseWriter, r *http.Request) {
	a.writeMe(w, r.Context(), auth.User(r.Context()))
}

func (a API) writeMe(w http.ResponseWriter, ctx context.Context, u db.User) {
	region, err := a.region(ctx, u)
	if err != nil {
		internalError(w, err)
		return
	}
	lang, _, err := a.Settings.Language(ctx, u)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, Me{Username: u.Username, Role: u.Role, Region: region, Language: lang, TimeZone: u.TimeZone.String, HasFeed: u.FeedTokenHash != nil})
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.User(r.Context()).Role != "admin" {
			http.Error(w, "admin only", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a API) getSettings(w http.ResponseWriter, r *http.Request) {
	list, err := a.Settings.List(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, list)
}

// patchSettings takes {"key": "value"}; null resets a setting to its default. Omitted keys, secrets included, stay unchanged.
func (a API) patchSettings(w http.ResponseWriter, r *http.Request) {
	var changes map[string]*string
	if err := json.NewDecoder(r.Body).Decode(&changes); err != nil {
		http.Error(w, "body must be an object of string or null values", http.StatusBadRequest)
		return
	}
	for key := range changes {
		if strings.HasPrefix(key, "oidc_") {
			http.Error(w, key+": OIDC settings are saved through POST /api/settings/oidc after a test login", http.StatusBadRequest)
			return
		}
	}
	if settingsError(w, a.Settings.Update(r.Context(), changes)) {
		return
	}
	a.getSettings(w, r)
}

// settingsError writes the response for a failed settings change and reports whether err was non-nil.
func settingsError(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, settings.ErrLocked):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, settings.ErrUnknown), errors.Is(err, settings.ErrInvalid), errors.Is(err, auth.ErrDiscovery):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		internalError(w, err)
	}
	return true
}

// OIDCTest is the response of POST /api/settings/oidc: the browser opens URL to run the test login.
type OIDCTest struct {
	URL string `json:"url"`
}

// testOIDC takes OIDC changes in the PATCH /api/settings format; they are saved once the test login succeeds.
func (a API) testOIDC(w http.ResponseWriter, r *http.Request) {
	var changes map[string]*string
	if err := json.NewDecoder(r.Body).Decode(&changes); err != nil {
		http.Error(w, "body must be an object of string or null values", http.StatusBadRequest)
		return
	}
	url, cookie, err := a.OIDC.TestLogin(r.Context(), changes)
	if settingsError(w, err) {
		return
	}
	http.SetCookie(w, cookie)
	writeJSON(w, OIDCTest{URL: url})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write JSON response", "err", err)
	}
}

func internalError(w http.ResponseWriter, err error) {
	slog.Error("api", "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

// requireJSON rejects mutating requests whose body is not declared as JSON; with SameSite=Lax this also blocks cross-site form posts.
func requireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mt != "application/json" {
				http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type bufferedWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (b *bufferedWriter) WriteHeader(status int)      { b.status = status }
func (b *bufferedWriter) Write(p []byte) (int, error) { return b.body.Write(p) }

// etag answers successful GETs with a content-hash ETag and 304 when If-None-Match matches.
func etag(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		b := &bufferedWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(b, r)
		if b.status == http.StatusOK {
			sum := sha256.Sum256(b.body.Bytes())
			tag := `"` + base64.RawURLEncoding.EncodeToString(sum[:16]) + `"`
			w.Header().Set("ETag", tag)
			w.Header().Set("Cache-Control", "no-cache")
			if r.Header.Get("If-None-Match") == tag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		w.WriteHeader(b.status)
		w.Write(b.body.Bytes())
	})
}
