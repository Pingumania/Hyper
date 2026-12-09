package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"hyper/internal/auth"
	"hyper/internal/calendar"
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
	// CoverBlurhash is empty until the cover is first loaded.
	CoverBlurhash string `json:"coverBlurhash"`
}

// withImage swaps the provider cover URL for its image route URL and adds its BlurHash.
func (a API) withImage(ctx context.Context, s ItemSummary) ItemSummary {
	s.Cover, s.CoverBlurhash = a.Images.Ref(ctx, s.ID, s.Cover)
	return s
}

// Image is an image route URL and its BlurHash, which is empty until the image is first loaded.
type Image struct {
	URL      string `json:"url"`
	Blurhash string `json:"blurhash"`
}

// Video is provider.Video with its thumbnail served through the image route; URL stays the video's own link.
type Video struct {
	provider.Video
	Thumbnail Image `json:"thumbnail,omitzero"`
}

// Details is provider.Details with every image served through the image route.
type Details struct {
	provider.Details
	Videos      []Video `json:"videos,omitempty"`
	Screenshots []Image `json:"screenshots,omitempty"`
	Artwork     []Image `json:"artwork,omitempty"`
}

func (a API) details(ctx context.Context, itemID int64, stored string) (*Details, error) {
	if nonEmpty(stored) == nil {
		return nil, nil
	}
	d := Details{}
	if err := json.Unmarshal([]byte(stored), &d.Details); err != nil {
		return nil, fmt.Errorf("decode details: %w", err)
	}
	image := func(src string) Image {
		url, hash := a.Images.Ref(ctx, itemID, src)
		return Image{url, hash}
	}
	for _, v := range d.Details.Videos {
		out := Video{Video: v}
		if v.Thumbnail != "" {
			out.Thumbnail = image(v.Thumbnail)
		}
		d.Videos = append(d.Videos, out)
	}
	for _, s := range d.Details.Screenshots {
		d.Screenshots = append(d.Screenshots, image(s))
	}
	for _, s := range d.Details.Artwork {
		d.Artwork = append(d.Artwork, image(s))
	}
	return &d, nil
}

// Release is keyed by country and Release type for movies, by platform and IGDB region for games, by season and episode for series.
type Release struct {
	Country     string `json:"country,omitempty"`
	ReleaseType string `json:"releaseType,omitempty"`
	Platform    string `json:"platform,omitempty"`
	Region      string `json:"region,omitempty"`
	Season      *int   `json:"season,omitempty"`
	Episode     *int   `json:"episode,omitempty"`
	Date        string `json:"date"`
	Precision   string `json:"precision"`
	// LocalDay is an episode's Local day; Date stays the provider's day.
	LocalDay string       `json:"localDay,omitempty"`
	History  []DateChange `json:"history"`
}

// DateChange is one recorded Date change. NewPrecision is empty when the provider dropped the Release.
type DateChange struct {
	OldDate      string `json:"oldDate"`
	OldPrecision string `json:"oldPrecision"`
	NewDate      string `json:"newDate"`
	NewPrecision string `json:"newPrecision"`
	ChangedAt    int64  `json:"changedAt"`
}

// ItemDetail is GET /api/items/{id}; empty fields are omitted.
type ItemDetail struct {
	ItemSummary
	// OriginalName is set only when it differs from Name.
	OriginalName string          `json:"originalName,omitempty"`
	Summary      string          `json:"summary,omitempty"`
	Tagline      string          `json:"tagline,omitempty"`
	Genres       json.RawMessage `json:"genres,omitempty"`
	Keywords     json.RawMessage `json:"keywords,omitempty"`
	Details      *Details        `json:"details,omitempty"`
	Releases     []Release       `json:"releases"`
	Related      []RelatedItem   `json:"related,omitempty"`
	// Source is the provider the data comes from; RefreshedAt is its last fetch in unix seconds.
	Source      string `json:"source"`
	RefreshedAt int64  `json:"refreshedAt,omitempty"`
	// RemovedAt is when the Item became Removed (unix seconds), 0 while the provider still has it.
	RemovedAt int64 `json:"removedAt,omitempty"`
	// SeriesStatus is returning or ended for a series, empty when unknown.
	SeriesStatus string `json:"seriesStatus,omitempty"`
	// NextEpisode is a series' first episode airing today or later.
	NextEpisode *Release `json:"nextEpisode,omitempty"`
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

// searchLimit caps local results; provider results follow them when searching everywhere.
const searchLimit = 20

// ftsQuery turns typed text into an FTS5 query where every word is a quoted prefix, so punctuation is never FTS syntax.
func ftsQuery(q string) string {
	var terms []string
	for _, w := range strings.Fields(q) {
		terms = append(terms, `"`+strings.ReplaceAll(w, `"`, `""`)+`"*`)
	}
	return strings.Join(terms, " ")
}

// search takes q, scope (everywhere, library or collection with collection={id}), type and local=1; local results come first and only everywhere without local=1 asks providers.
func (a API) search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	q := strings.TrimSpace(query.Get("q"))
	if q == "" {
		http.Error(w, "q is required", http.StatusBadRequest)
		return
	}
	mediaType := query.Get("type")
	if !calendar.ValidMediaType(mediaType) {
		http.Error(w, "type must be movie, series or game", http.StatusBadRequest)
		return
	}
	p := db.SearchItemsParams{Term: q, Fts: ftsQuery(q), MediaType: mediaType, Lim: searchLimit}
	switch query.Get("scope") {
	case "", "everywhere":
	case "library":
		p.Library = 1
	case "collection":
		cid, err := strconv.ParseInt(query.Get("collection"), 10, 64)
		if err != nil || cid <= 0 {
			http.Error(w, "collection must be a Collection id", http.StatusBadRequest)
			return
		}
		p.Library, p.CollectionID = 1, cid
	default:
		http.Error(w, "scope must be everywhere, library or collection", http.StatusBadRequest)
		return
	}
	v, err := a.view(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	p.UserID, p.Region, p.Lang, p.InstanceLang = v.userID, v.region, v.lang, v.instanceLang
	rows, err := a.Q.SearchItems(r.Context(), p)
	if err != nil {
		internalError(w, err)
		return
	}
	out := make([]ItemSummary, 0, len(rows))
	seen := map[int64]bool{}
	for _, row := range rows {
		out = append(out, a.withImage(r.Context(), ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked, ""}))
		seen[row.ID] = true
	}
	if p.Library == 1 || query.Get("local") == "1" {
		writeJSON(w, out)
		return
	}
	ids, err := a.Catalog.Search(r.Context(), q, v.lang)
	if err != nil {
		catalogError(w, err)
		return
	}
	summaries, err := a.Q.ListItemSummaries(r.Context(), db.ListItemSummariesParams{UserID: v.userID, Region: v.region, Lang: v.lang, InstanceLang: v.instanceLang, Ids: ids})
	if err != nil {
		internalError(w, err)
		return
	}
	byID := map[int64]ItemSummary{}
	for _, row := range summaries {
		byID[row.ID] = a.withImage(r.Context(), ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked != 0, ""})
	}
	for _, id := range ids {
		if s := byID[id]; !seen[id] && (mediaType == "" || s.MediaType == mediaType) {
			out = append(out, s)
			seen[id] = true
		}
	}
	writeJSON(w, out)
}

// StaleAfter is the age at which opening an untracked Item asks the worker to refresh it; the page itself never waits for a provider.
const StaleAfter = 24 * time.Hour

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
	now := a.Catalog.Now()
	if err := a.Q.ViewItem(r.Context(), db.ViewItemParams{Now: now.Unix(), StaleBefore: now.Add(-StaleAfter).Unix(), ID: id}); err != nil {
		internalError(w, err)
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
		ItemSummary: a.withImage(r.Context(), ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked != 0, ""}),
		Summary:     row.Summary, Tagline: row.Tagline,
		Genres: nonEmpty(row.Genres), Keywords: nonEmpty(row.Keywords), Releases: []Release{},
	}
	if row.OriginalName != row.Name {
		d.OriginalName = row.OriginalName
	}
	if d.Details, err = a.details(r.Context(), id, row.Details); err != nil {
		internalError(w, err)
		return
	}
	src, err := a.Q.GetItemSource(r.Context(), id)
	if err != nil {
		internalError(w, err)
		return
	}
	d.Source, d.RefreshedAt = src.Provider, src.SyncedAt.Int64
	if d.Related, err = a.related(r.Context(), v, id); err != nil {
		internalError(w, err)
		return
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
	type key struct {
		country, releaseType, platform, region string
		season, episode                        int
	}
	history := map[key][]DateChange{}
	for _, c := range changes {
		k := key{c.Country.String, c.ReleaseType.String, c.Platform.String, c.Region.String, int(c.Season.Int64), int(c.Episode.Int64)}
		history[k] = append(history[k], DateChange{c.OldDate.String, c.OldPrecision, c.NewDate.String, c.NewPrecision.String, c.ChangedAt})
	}
	withHistory := func(rel Release) Release {
		k := key{rel.Country, rel.ReleaseType, rel.Platform, rel.Region, 0, 0}
		if rel.Episode != nil {
			k.season, k.episode = *rel.Season, *rel.Episode
		}
		rel.History = history[k]
		if rel.History == nil {
			rel.History = []DateChange{}
		}
		return rel
	}
	if row.MediaType == provider.Series {
		s, err := a.Q.GetSeriesSync(r.Context(), id)
		if err != nil {
			internalError(w, err)
			return
		}
		d.SeriesStatus = s.SeriesStatus
		rels, err := a.Q.ListEpisodeReleases(r.Context(), id)
		if err != nil {
			internalError(w, err)
			return
		}
		air, err := a.Q.GetAirTime(r.Context(), id)
		if err != nil {
			internalError(w, err)
			return
		}
		u := auth.User(r.Context())
		loc := a.Calendar.Location(u)
		today := a.Calendar.Today(u)
		for _, rel := range rels {
			season, episode := int(rel.Season), int(rel.Episode)
			d.Releases = append(d.Releases, withHistory(Release{Season: &season, Episode: &episode, Date: rel.Date.String, Precision: rel.Precision,
				LocalDay: calendar.LocalDay(rel.Date.String, rel.Precision, air.AirZone, air.AirClock, loc)}))
		}
		for i := range d.Releases {
			if e := &d.Releases[i]; e.LocalDay >= today && (d.NextEpisode == nil || e.LocalDay < d.NextEpisode.LocalDay) {
				d.NextEpisode = e
			}
		}
		writeJSON(w, d)
		return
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

// RelatedItem is a related Item, such as a sequel, DLC or similar Item; Relation is one of the provider package's relation constants.
type RelatedItem struct {
	ItemSummary
	Relation string `json:"relation"`
}

func (a API) related(ctx context.Context, v view, id int64) ([]RelatedItem, error) {
	rels, err := a.Q.ListItemRelations(ctx, id)
	if err != nil || len(rels) == 0 {
		return nil, err
	}
	ids := make([]int64, len(rels))
	for i, rel := range rels {
		ids[i] = rel.RelatedID
	}
	rows, err := a.Q.ListItemSummaries(ctx, db.ListItemSummariesParams{UserID: v.userID, Region: v.region, Lang: v.lang, InstanceLang: v.instanceLang, Ids: ids})
	if err != nil {
		return nil, err
	}
	byID := map[int64]ItemSummary{}
	for _, row := range rows {
		byID[row.ID] = a.withImage(ctx, ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked != 0, ""})
	}
	out := make([]RelatedItem, len(rels))
	for i, rel := range rels {
		out[i] = RelatedItem{byID[rel.RelatedID], rel.Relation}
	}
	return out, nil
}

// nonEmpty drops a stored JSON value that holds nothing, so the field is omitted.
func nonEmpty(s string) json.RawMessage {
	if s == "" || s == "[]" || s == "{}" {
		return nil
	}
	return json.RawMessage(s)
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
	TimeZone *string `json:"timeZone"`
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
	if p.TimeZone != nil {
		// LoadLocation also accepts "" and "Local", which are not IANA names.
		if _, err := time.LoadLocation(*p.TimeZone); err != nil || *p.TimeZone == "" || *p.TimeZone == "Local" {
			http.Error(w, "timeZone must be an IANA time zone like Europe/Berlin", http.StatusBadRequest)
			return
		}
		if err := a.Q.SetUserTimeZone(r.Context(), db.SetUserTimeZoneParams{TimeZone: sql.NullString{String: *p.TimeZone, Valid: true}, ID: u.ID}); err != nil {
			internalError(w, err)
			return
		}
		u.TimeZone = sql.NullString{String: *p.TimeZone, Valid: true}
	}
	a.writeMe(w, r.Context(), u)
}
