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
	"hyper/internal/provider"
	"hyper/internal/provider/igdb"
	"hyper/internal/settings"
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

// Release is keyed by country and Release type for movies, by platform and IGDB region for games.
type Release struct {
	Country     string       `json:"country,omitempty"`
	ReleaseType string       `json:"releaseType,omitempty"`
	Platform    string       `json:"platform,omitempty"`
	Region      string       `json:"region,omitempty"`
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
	Genres   json.RawMessage `json:"genres"`
	Keywords json.RawMessage `json:"keywords"`
	Details  json.RawMessage `json:"details"`
	Releases []Release       `json:"releases"`
	// RemovedAt is when the Item became Removed (unix seconds), 0 while the provider still has it.
	RemovedAt int64 `json:"removedAt,omitempty"`
}

// view is what every Item query needs from the request: who asks, their Region, their Language and the instance Language that missing text falls back to.
type view struct {
	userID                     int64
	region, lang, instanceLang string
}

func (a API) view(ctx context.Context) (view, error) {
	u := auth.User(ctx)
	region, err := a.region(ctx, u)
	if err != nil {
		return view{}, err
	}
	lang, instance, err := a.Settings.Language(ctx, u)
	return view{u.ID, region, lang, instance}, err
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
	rows, err := a.Q.ListItemSummaries(r.Context(), db.ListItemSummariesParams{UserID: v.userID, Region: v.region, Lang: v.lang, InstanceLang: v.instanceLang, Ids: ids})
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
	if err := a.Catalog.EnsureFull(r.Context(), id); err != nil {
		catalogError(w, err)
		return
	}
	row, err := a.Q.GetItem(r.Context(), db.GetItemParams{UserID: v.userID, Region: v.region, Lang: v.lang, InstanceLang: v.instanceLang, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	d := ItemDetail{
		ItemSummary: ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked != 0},
		Summary:     row.Summary, Tagline: row.Tagline, Genres: json.RawMessage(row.Genres), Keywords: json.RawMessage(row.Keywords),
		Details: json.RawMessage(row.Details), Releases: []Release{},
	}
	removedAt, err := a.Q.GetItemRemovedAt(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	d.RemovedAt = removedAt.Int64
	changes, err := a.Q.ListItemDateChanges(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	type key struct{ country, releaseType, platform, region string }
	history := map[key][]DateChange{}
	for _, c := range changes {
		k := key{c.Country.String, c.ReleaseType.String, c.Platform.String, c.Region.String}
		history[k] = append(history[k], DateChange{c.OldDate.String, c.OldPrecision, c.NewDate.String, c.NewPrecision.String, c.ChangedAt})
	}
	withHistory := func(rel Release) Release {
		rel.History = history[key{rel.Country, rel.ReleaseType, rel.Platform, rel.Region}]
		if rel.History == nil {
			rel.History = []DateChange{}
		}
		return rel
	}
	if row.MediaType == provider.Game {
		rels, err := a.Q.ListGameReleases(r.Context(), db.ListGameReleasesParams{Region: igdb.Region(v.region), ItemID: id})
		if err != nil {
			internalError(w, err)
			return
		}
		for _, rel := range rels {
			d.Releases = append(d.Releases, withHistory(Release{Platform: rel.Platform, Region: rel.Region, Date: rel.Date.String, Precision: rel.Precision}))
		}
		writeJSON(w, d)
		return
	}
	rels, err := a.Q.ListReleases(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	for _, rel := range rels {
		d.Releases = append(d.Releases, withHistory(Release{Country: rel.Country.String, ReleaseType: rel.ReleaseType.String, Date: rel.Date.String, Precision: rel.Precision}))
	}
	writeJSON(w, d)
}

func (a API) track(w http.ResponseWriter, r *http.Request) {
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	if err := a.trackItem(r.Context(), id); err != nil {
		catalogError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// trackItem fetches the Item in full if needed and adds it to the user's Library.
func (a API) trackItem(ctx context.Context, id int64) error {
	if err := a.Catalog.EnsureFull(ctx, id); err != nil {
		return err
	}
	return a.Q.TrackItem(ctx, db.TrackItemParams{UserID: auth.User(ctx).ID, ItemID: id, AddedAt: a.Catalog.Now().Unix()})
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
	Region   *string `json:"region"`
	Language *string `json:"language"`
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
	if p.Language != nil {
		if err := settings.ValidLanguage(*p.Language); err != nil {
			http.Error(w, "language "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := a.Q.SetUserLanguage(r.Context(), db.SetUserLanguageParams{Lang: sql.NullString{String: *p.Language, Valid: true}, ID: u.ID}); err != nil {
			internalError(w, err)
			return
		}
		u.Lang = sql.NullString{String: *p.Language, Valid: true}
	}
	a.writeMe(w, r.Context(), u)
}
