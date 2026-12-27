package httpapi

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"net/http"

	"hyper/internal/auth"
	"hyper/internal/db"
	"hyper/internal/httperr"
)

// setPassword takes {"current": "...", "new": "..."}; current may be left out when Me.NeedsPassword is false.
func (a API) setPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil {
		http.Error(w, `body must be {"current"?: string, "new": string}`, http.StatusBadRequest)
		return
	}
	switch err := a.Sessions.SetPassword(r, req.Current, req.New); {
	case errors.Is(err, auth.ErrWrongPassword):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, auth.ErrShortPassword):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case err != nil:
		httperr.Internal(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

const (
	maxPictureBytes = 1 << 20
	maxPictureSide  = 1024
)

// setPicture takes {"jpeg": "<base64>"}: a square JPEG of at most 1024 px, which the web app cuts from the user's file.
func (a API) setPicture(w http.ResponseWriter, r *http.Request) {
	var req struct {
		JPEG []byte `json:"jpeg"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPictureBytes)).Decode(&req); err != nil {
		http.Error(w, `body must be {"jpeg": base64} of at most 1 MB`, http.StatusBadRequest)
		return
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(req.JPEG))
	if err != nil || c.Width != c.Height || c.Width > maxPictureSide {
		http.Error(w, "picture must be a square JPEG of at most 1024 px", http.StatusBadRequest)
		return
	}
	if _, err := jpeg.Decode(bytes.NewReader(req.JPEG)); err != nil {
		http.Error(w, "picture is a broken JPEG", http.StatusBadRequest)
		return
	}
	u := auth.User(r.Context())
	if err := a.Q.SetUserPicture(r.Context(), db.SetUserPictureParams{UserID: u.ID, Version: rand.Text(), Jpeg: req.JPEG}); err != nil {
		httperr.Internal(w, r, fmt.Errorf("set picture of user %d: %w", u.ID, err))
		return
	}
	a.writeMe(w, r, u)
}

func (a API) picture(w http.ResponseWriter, r *http.Request) {
	u := auth.User(r.Context())
	data, err := a.Q.GetUserPicture(r.Context(), u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("get picture of user %d: %w", u.ID, err))
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(data)
}

func (a API) deletePicture(w http.ResponseWriter, r *http.Request) {
	u := auth.User(r.Context())
	if err := a.Q.DeleteUserPicture(r.Context(), u.ID); err != nil {
		httperr.Internal(w, r, fmt.Errorf("delete picture of user %d: %w", u.ID, err))
		return
	}
	a.writeMe(w, r, u)
}
