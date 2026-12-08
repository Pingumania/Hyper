// Package httpapi serves the internal JSON API under /api, used only by the SPA.
package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"

	"hyper/internal/auth"
)

type API struct {
	Sessions auth.Sessions
}

// Handler returns the /api routes wrapped in the JSON-only and ETag rules.
func (a API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", a.login)
	authed := http.NewServeMux()
	authed.HandleFunc("POST /api/logout", a.logout)
	authed.HandleFunc("GET /api/me", a.me)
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
}

func (a API) me(w http.ResponseWriter, r *http.Request) {
	u := auth.User(r.Context())
	writeJSON(w, Me{Username: u.Username, Role: u.Role})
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
