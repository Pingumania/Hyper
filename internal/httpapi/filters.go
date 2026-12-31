package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"hyper/internal/calendar"
	"hyper/internal/db"
	"hyper/internal/httperr"
)

// Filters are the platform and genre names a list can be narrowed to, most used first.
type Filters struct {
	Platforms []string `json:"platforms"`
	Genres    []string `json:"genres"`
}

// names returns every value of a repeatable query parameter as the JSON array the list queries take, empty when there is none.
func names(r *http.Request, param string) string {
	values := r.URL.Query()[param]
	if len(values) == 0 {
		return ""
	}
	b, _ := json.Marshal(values) // strings always encode
	return string(b)
}

// filters serves what the Items of scope=library|discover, optionally of one type=movie|series|game, can be filtered by.
func (a API) filters(w http.ResponseWriter, r *http.Request) {
	scope, mediaType := r.URL.Query().Get("scope"), r.URL.Query().Get("type")
	if scope != "library" && scope != "discover" {
		http.Error(w, "scope must be library or discover", http.StatusBadRequest)
		return
	}
	if !calendar.ValidMediaType(mediaType) {
		http.Error(w, "type must be movie, series or game", http.StatusBadRequest)
		return
	}
	v, err := a.view(r.Context())
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	var library int64
	if scope == "library" {
		library = 1
	}
	platforms, err := a.Q.ListFilterPlatforms(r.Context(), db.ListFilterPlatformsParams{Library: library, UserID: v.userID, MediaType: mediaType})
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("list filter platforms: %w", err))
		return
	}
	genres, err := a.Q.ListFilterGenres(r.Context(), db.ListFilterGenresParams{Library: library, UserID: v.userID, MediaType: mediaType, Lang: v.lang, InstanceLang: v.instanceLang})
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("list filter genres: %w", err))
		return
	}
	writeJSON(w, Filters{append([]string{}, platforms...), append([]string{}, genres...)})
}
