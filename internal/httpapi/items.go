package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"

	"hyper/internal/auth"
	"hyper/internal/catalog"
	"hyper/internal/db"
)

// ItemSummary is one Item in search results and the Library.
type ItemSummary struct {
	ID                      int64  `json:"id"`
	MediaType               string `json:"mediaType"`
	Name                    string `json:"name"`
	Cover                   string `json:"cover"`
	PrimaryReleaseDate      string `json:"primaryReleaseDate"`
	PrimaryReleasePrecision string `json:"primaryReleasePrecision"`
	Tracked                 bool   `json:"tracked"`
}

type Release struct {
	Country     string       `json:"country"`
	ReleaseType string       `json:"releaseType"`
	Date        string       `json:"date"`
	Precision   string       `json:"precision"`
	History     []DateChange `json:"history"`
}

// DateChange is one recorded Date change. NewPrecision is empty when the provider dropped the Release.
type DateChange struct {
	OldDate      string `json:"oldDate"`
	OldPrecision string `json:"oldPrecision"`
	NewDate      string `json:"newDate"`
	NewPrecision string `json:"newPrecision"`
	ChangedAt    int64  `json:"changedAt"`
}

// ItemDetail is GET /api/items/{id}.
type ItemDetail struct {
	ItemSummary
	Summary  string          `json:"summary"`
	Tagline  string          `json:"tagline"`
	Details  json.RawMessage `json:"details"`
	Releases []Release       `json:"releases"`
}

// view is what every Item query needs from the request: who asks, their Region and their Language.
type view struct {
	userID       int64
	region, lang string
}

func (a API) view(ctx context.Context) (view, error) {
	u := auth.User(ctx)
	region, err := a.region(ctx, u)
	if err != nil {
		return view{}, err
	}
	lang, err := a.Settings.Get(ctx, "default_language")
	return view{u.ID, region, lang}, err
}

func (a API) region(ctx context.Context, u db.User) (string, error) {
	if u.Region.Valid {
		return u.Region.String, nil
	}
	return a.Settings.Get(ctx, "default_region")
}

func itemID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "item not found", http.StatusNotFound)
	}
	return id, err == nil
}

func catalogError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		http.Error(w, "item not found", http.StatusNotFound)
	case errors.Is(err, catalog.ErrProvider), errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "provider unavailable", http.StatusBadGateway)
	default:
		internalError(w, err)
	}
}

func (a API) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		http.Error(w, "q is required", http.StatusBadRequest)
		return
	}
	v, err := a.view(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	ids, err := a.Catalog.Search(r.Context(), q, v.lang)
	if err != nil {
		catalogError(w, err)
		return
	}
	rows, err := a.Q.ListItemSummaries(r.Context(), db.ListItemSummariesParams{UserID: v.userID, Region: v.region, Lang: v.lang, Ids: ids})
	if err != nil {
		internalError(w, err)
		return
	}
	byID := map[int64]ItemSummary{}
	for _, row := range rows {
		byID[row.ID] = ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked != 0}
	}
	out := make([]ItemSummary, 0, len(ids))
	for _, id := range ids {
		out = append(out, byID[id])
	}
	writeJSON(w, out)
}

func (a API) item(w http.ResponseWriter, r *http.Request) {
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	v, err := a.view(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	if err := a.Catalog.EnsureFull(r.Context(), id, v.lang); err != nil {
		catalogError(w, err)
		return
	}
	row, err := a.Q.GetItem(r.Context(), db.GetItemParams{UserID: v.userID, Region: v.region, Lang: v.lang, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	rels, err := a.Q.ListReleases(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	d := ItemDetail{
		ItemSummary: ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked != 0},
		Summary:     row.Summary, Tagline: row.Tagline, Details: json.RawMessage(row.Details), Releases: []Release{},
	}
	changes, err := a.Q.ListItemDateChanges(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	type key struct{ country, releaseType string }
	history := map[key][]DateChange{}
	for _, c := range changes {
		k := key{c.Country.String, c.ReleaseType.String}
		history[k] = append(history[k], DateChange{c.OldDate.String, c.OldPrecision, c.NewDate.String, c.NewPrecision.String, c.ChangedAt})
	}
	for _, rel := range rels {
		h := history[key{rel.Country.String, rel.ReleaseType.String}]
		if h == nil {
			h = []DateChange{}
		}
		d.Releases = append(d.Releases, Release{rel.Country.String, rel.ReleaseType.String, rel.Date.String, rel.Precision, h})
	}
	writeJSON(w, d)
}

func (a API) library(w http.ResponseWriter, r *http.Request) {
	v, err := a.view(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	rows, err := a.Q.ListLibrary(r.Context(), db.ListLibraryParams{UserID: v.userID, Region: v.region, Lang: v.lang})
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]ItemSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, true})
	}
	writeJSON(w, out)
}

func (a API) track(w http.ResponseWriter, r *http.Request) {
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	lang, err := a.Settings.Get(r.Context(), "default_language")
	if err != nil {
		internalError(w, err)
		return
	}
	if err := a.Catalog.EnsureFull(r.Context(), id, lang); err != nil {
		catalogError(w, err)
		return
	}
	if err := a.Q.TrackItem(r.Context(), db.TrackItemParams{UserID: auth.User(r.Context()).ID, ItemID: id, AddedAt: a.Catalog.Now().Unix()}); err != nil {
		internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a API) untrack(w http.ResponseWriter, r *http.Request) {
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	if err := a.Q.UntrackItem(r.Context(), db.UntrackItemParams{UserID: auth.User(r.Context()).ID, ItemID: id}); err != nil {
		internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var regionPattern = regexp.MustCompile(`^[A-Z]{2}$`)

type mePatch struct {
	Region *string `json:"region"`
}

// patchMe changes the user's own preferences; omitted fields stay unchanged.
func (a API) patchMe(w http.ResponseWriter, r *http.Request) {
	var p mePatch
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	u := auth.User(r.Context())
	if p.Region != nil {
		if !regionPattern.MatchString(*p.Region) {
			http.Error(w, "region must be a two-letter country code like US", http.StatusBadRequest)
			return
		}
		if err := a.Q.SetUserRegion(r.Context(), db.SetUserRegionParams{Region: sql.NullString{String: *p.Region, Valid: true}, ID: u.ID}); err != nil {
			internalError(w, err)
			return
		}
		u.Region = sql.NullString{String: *p.Region, Valid: true}
	}
	a.writeMe(w, r.Context(), u)
}
