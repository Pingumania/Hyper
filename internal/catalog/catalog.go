// Package catalog stores Items and their Releases and does the first-time provider lookups that cannot wait for the sync worker.
package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"golang.org/x/sync/singleflight"

	"hyper/internal/db"
	"hyper/internal/provider"
	"hyper/internal/settings"
)

// Timeout bounds a first-time lookup, since a user is waiting on it.
const Timeout = 10 * time.Second

var (
	ErrNotFound = errors.New("item not found")
	// ErrGone means the provider answered that it does not have the Item; it is also an ErrNotFound.
	ErrGone = fmt.Errorf("%w at provider", ErrNotFound)
	// ErrProvider means a provider call failed; the caller sees a gateway error.
	ErrProvider = errors.New("provider unavailable")
)

type Catalog struct {
	DB        *sql.DB
	Providers []provider.Provider
	Now       func() time.Time
	// Settings says which Languages are in use; full fetches cover all of them.
	Settings settings.Store
	group    singleflight.Group
}

func (c *Catalog) provider(name string) provider.Provider {
	for _, p := range c.Providers {
		if p.Name() == name {
			return p
		}
	}
	return nil
}

// GameRegion is the game release region for a Region from the first provider that maps it.
func (c *Catalog) GameRegion(country string) string {
	for _, p := range c.Providers {
		if g, ok := p.(provider.GameRegioner); ok {
			if r := g.GameRegion(country); r != "" {
				return r
			}
		}
	}
	return ""
}

// lookup runs fn once per key across concurrent callers, detached from any single caller's cancellation.
func (c *Catalog) lookup(ctx context.Context, key string, fn func(context.Context) (any, error)) (any, error) {
	ch := c.group.DoChan(key, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), Timeout)
		defer cancel()
		return fn(ctx)
	})
	select {
	case r := <-ch:
		return r.Val, r.Err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Search asks every provider and stores the results as shallow Items; it returns their IDs in provider order.
func (c *Catalog) Search(ctx context.Context, query, lang string) ([]int64, error) {
	v, err := c.lookup(ctx, "search\x00"+lang+"\x00"+query, func(ctx context.Context) (any, error) {
		var ids []int64
		failed := 0
		for _, p := range c.Providers {
			items, err := p.Search(ctx, query, lang)
			if err != nil {
				slog.Error("provider search", "provider", p.Name(), "err", err)
				failed++
				continue
			}
			for _, it := range items {
				id, err := c.storeShallow(ctx, p.Name(), it, lang)
				if err != nil {
					return nil, err
				}
				ids = append(ids, id)
			}
		}
		if failed > 0 && failed == len(c.Providers) {
			return nil, ErrProvider
		}
		return ids, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]int64), nil
}

func (c *Catalog) storeShallow(ctx context.Context, providerName string, it provider.Item, lang string) (int64, error) {
	tx, err := c.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store shallow item: %w", err)
	}
	defer tx.Rollback()
	id, err := upsertShallow(ctx, db.New(tx), providerName, it, lang, c.Now().Unix())
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// upsertShallow stores a shallow Item as viewed at now, so it is not purged as unviewed right away.
func upsertShallow(ctx context.Context, q *db.Queries, providerName string, it provider.Item, lang string, now int64) (int64, error) {
	id, err := q.UpsertShallowItem(ctx, db.UpsertShallowItemParams{
		Provider: providerName, ProviderID: it.ProviderID, MediaType: it.MediaType,
		OriginalName: it.OriginalName, OriginalLang: it.OriginalLang, Cover: it.Cover,
		ShallowDate: nullString(it.Date), ShallowPrecision: it.Precision,
	})
	if err != nil {
		return 0, fmt.Errorf("store shallow item: %w", err)
	}
	if err := q.UpsertItemName(ctx, db.UpsertItemNameParams{ItemID: id, Lang: lang, Name: it.Name, Summary: it.Summary}); err != nil {
		return 0, fmt.Errorf("store shallow item name: %w", err)
	}
	// None means unknown here, so the stored ones stay.
	if len(it.Genres) > 0 {
		if err := storeGenres(ctx, q, id, lang, it.Genres); err != nil {
			return 0, fmt.Errorf("store shallow item genres: %w", err)
		}
	}
	if err := q.SetItemPopularity(ctx, db.SetItemPopularityParams{Popularity: it.Popularity, ID: id}); err != nil {
		return 0, fmt.Errorf("store shallow item popularity: %w", err)
	}
	if err := q.SetItemViewed(ctx, db.SetItemViewedParams{Now: now, ID: id}); err != nil {
		return 0, fmt.Errorf("store shallow item view: %w", err)
	}
	if err := storePlatforms(ctx, q, providerName, id, it); err != nil {
		return 0, fmt.Errorf("store shallow item platforms: %w", err)
	}
	return id, nil
}

// storeGenres replaces an Item's genres in one Language, whose text must be stored already.
func storeGenres(ctx context.Context, q *db.Queries, id int64, lang string, genres []string) error {
	if err := q.DeleteItemGenres(ctx, db.DeleteItemGenresParams{ItemID: id, Lang: lang}); err != nil {
		return err
	}
	for i, name := range genres {
		if err := q.AddItemGenre(ctx, db.AddItemGenreParams{ItemID: id, Lang: lang, Name: name, Position: int64(i)}); err != nil {
			return err
		}
	}
	return nil
}

// storePlatforms adds the platforms of a game and of its Releases to those stored for it.
func storePlatforms(ctx context.Context, q *db.Queries, providerName string, id int64, it provider.Item) error {
	platforms := slices.Clone(it.Platforms)
	for _, r := range it.Releases {
		if r.Platform != "" {
			platforms = append(platforms, provider.Platform{ID: r.Platform, Name: r.PlatformName})
		}
	}
	for _, p := range platforms {
		if p.Name != "" {
			if err := q.UpsertPlatform(ctx, db.UpsertPlatformParams{Provider: providerName, ID: p.ID, Name: p.Name}); err != nil {
				return err
			}
		}
		if err := q.AddItemPlatform(ctx, db.AddItemPlatformParams{ItemID: id, Platform: p.ID}); err != nil {
			return err
		}
	}
	return nil
}

// List stores the first supporting provider's Discover list as shallow Items in every Language in use; ok is false when no provider serves the media type.
func (c *Catalog) List(ctx context.Context, list, mediaType string) (ids []int64, ok bool, err error) {
	langs, err := c.Settings.Languages(ctx)
	if err != nil {
		return nil, false, err
	}
	for _, p := range c.Providers {
		for i, lang := range langs {
			items, err := p.List(ctx, list, mediaType, lang)
			if errors.Is(err, errors.ErrUnsupported) {
				break
			}
			if err != nil {
				return nil, true, fmt.Errorf("%s list %s %s: %w", p.Name(), list, mediaType, err)
			}
			for _, it := range items {
				id, err := c.storeShallow(ctx, p.Name(), it, lang)
				if err != nil {
					return nil, true, err
				}
				if i == 0 {
					ids = append(ids, id)
				}
			}
			ok = true
		}
		if ok {
			return ids, true, nil
		}
	}
	return nil, false, nil
}

// EnsureFull fetches a shallow Item in full; full Items are left to the sync worker.
func (c *Catalog) EnsureFull(ctx context.Context, id int64) error {
	ref, err := db.New(c.DB).GetItemRef(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("get item %d: %w", id, err)
	}
	if ref.Depth == "full" {
		return nil
	}
	return c.fetch(ctx, ref, nil)
}

// Refresh fetches an Item in full again, recording Date changes.
func (c *Catalog) Refresh(ctx context.Context, id int64) error {
	ref, err := db.New(c.DB).GetItemRef(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("get item %d: %w", id, err)
	}
	return c.fetch(ctx, ref, nil)
}

// Sync is Refresh for the sync worker: a series skips its finished seasons unless all seasons were last fetched fullEvery ago or longer.
func (c *Catalog) Sync(ctx context.Context, id int64, fullEvery time.Duration) error {
	q := db.New(c.DB)
	ref, err := q.GetItemRef(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("get item %d: %w", id, err)
	}
	s, err := q.GetSeriesSync(ctx, id)
	if err != nil {
		return fmt.Errorf("get item %d: %w", id, err)
	}
	var skip []int64
	now := c.Now()
	if s.SeasonsSyncedAt.Valid && now.Sub(time.Unix(s.SeasonsSyncedAt.Int64, 0)) < fullEvery {
		if skip, err = q.ListFinishedSeasons(ctx, db.ListFinishedSeasonsParams{ItemID: id, Today: now.Format(time.DateOnly)}); err != nil {
			return fmt.Errorf("item %d finished seasons: %w", id, err)
		}
	}
	return c.fetch(ctx, ref, skip)
}

// fetch gets the Item once per Language in use, without the seasons in skip when its provider can leave seasons out; Language-neutral data comes from the first, the instance Language.
func (c *Catalog) fetch(ctx context.Context, ref db.GetItemRefRow, skip []int64) error {
	id := ref.ID
	_, err := c.lookup(ctx, fmt.Sprint("fetch\x00", id, "\x00", skip), func(ctx context.Context) (any, error) {
		p := c.provider(ref.Provider)
		if p == nil {
			return nil, fmt.Errorf("item %d: provider %q not registered: %w", id, ref.Provider, ErrProvider)
		}
		langs, err := c.Settings.Languages(ctx)
		if err != nil {
			return nil, err
		}
		sf, ok := p.(provider.SeriesFetcher)
		if !ok || len(skip) == 0 {
			skip = nil
		}
		seasons := make([]int, len(skip))
		for i, n := range skip {
			seasons[i] = int(n)
		}
		if t, ok := p.(provider.Translator); ok && !t.Translates() {
			langs = langs[:1]
		}
		texts := map[string]provider.Item{}
		for _, lang := range langs {
			var it provider.Item
			if skip != nil {
				it, err = sf.FetchSeries(ctx, ref.ProviderID, lang, seasons)
			} else {
				it, err = p.Fetch(ctx, ref.ProviderID, lang)
			}
			if errors.Is(err, provider.ErrNotFound) {
				return nil, ErrGone
			}
			if err != nil {
				slog.Error("provider fetch", "provider", ref.Provider, "item", id, "lang", lang, "err", err)
				return nil, ErrProvider
			}
			texts[lang] = it
		}
		return nil, c.storeFull(ctx, ref.Provider, id, langs, texts, skip)
	})
	return err
}

// storeFull stores an Item fetched in each of langs: the first Language supplies the Language-neutral data, texts the text per Language; skip lists the seasons it was fetched without, whose stored episodes stay as they are.
func (c *Catalog) storeFull(ctx context.Context, providerName string, id int64, langs []string, texts map[string]provider.Item, skip []int64) error {
	it := texts[langs[0]]
	details, err := json.Marshal(it.Details)
	if err != nil {
		return fmt.Errorf("item %d details: %w", id, err)
	}
	tx, err := c.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store item %d: %w", id, err)
	}
	defer tx.Rollback()
	q := db.New(tx)
	if err := q.UpdateFullItem(ctx, db.UpdateFullItemParams{
		ID: id, OriginalName: it.OriginalName, OriginalLang: it.OriginalLang, Cover: it.Cover,
		ShallowDate: nullString(it.Date), ShallowPrecision: it.Precision,
		SyncedAt: sql.NullInt64{Int64: c.Now().Unix(), Valid: true}, Details: string(details),
	}); err != nil {
		return fmt.Errorf("store item %d: %w", id, err)
	}
	for lang, t := range texts {
		keywords, err := jsonList(t.Keywords)
		if err != nil {
			return fmt.Errorf("item %d keywords: %w", id, err)
		}
		if err := q.UpsertItemText(ctx, db.UpsertItemTextParams{
			ItemID: id, Lang: lang, Name: t.Name, Summary: t.Summary, Tagline: t.Tagline, Keywords: keywords,
		}); err != nil {
			return fmt.Errorf("store item %d text: %w", id, err)
		}
		if err := storeGenres(ctx, q, id, lang, t.Genres); err != nil {
			return fmt.Errorf("store item %d genres: %w", id, err)
		}
	}
	if err := q.SetItemPopularity(ctx, db.SetItemPopularityParams{Popularity: it.Popularity, ID: id}); err != nil {
		return fmt.Errorf("store item %d popularity: %w", id, err)
	}
	if err := storeRelated(ctx, q, providerName, id, langs, texts, c.Now().Unix()); err != nil {
		return fmt.Errorf("store item %d related: %w", id, err)
	}
	if err := q.DeleteItemPlatforms(ctx, id); err != nil {
		return fmt.Errorf("item %d platforms: %w", id, err)
	}
	if err := storePlatforms(ctx, q, providerName, id, it); err != nil {
		return fmt.Errorf("item %d platforms: %w", id, err)
	}
	if err := storeReleases(ctx, q, id, it.Releases, skip, c.Now().Unix()); err != nil {
		return fmt.Errorf("store item %d releases: %w", id, err)
	}
	if it.MediaType == provider.Series {
		if err := q.SetSeriesStatus(ctx, db.SetSeriesStatusParams{SeriesStatus: nullString(it.SeriesStatus), ID: id}); err != nil {
			return fmt.Errorf("store item %d status: %w", id, err)
		}
		if err := q.SetAirTime(ctx, db.SetAirTimeParams{AirZone: it.AirZone, AirClock: it.AirClock, ID: id}); err != nil {
			return fmt.Errorf("store item %d air time: %w", id, err)
		}
		if skip == nil {
			if err := q.SetSeasonsSyncedAt(ctx, db.SetSeasonsSyncedAtParams{SeasonsSyncedAt: sql.NullInt64{Int64: c.Now().Unix(), Valid: true}, ID: id}); err != nil {
				return fmt.Errorf("store item %d: %w", id, err)
			}
		}
	}
	return tx.Commit()
}

// storeRelated replaces the Item's relations with the first Language's Related, storing each related Item shallow with its name in every Language.
func storeRelated(ctx context.Context, q *db.Queries, providerName string, id int64, langs []string, texts map[string]provider.Item, now int64) error {
	if err := q.DeleteItemRelations(ctx, id); err != nil {
		return err
	}
	for _, lang := range langs {
		for pos, r := range texts[lang].Related {
			relatedID, err := upsertShallow(ctx, q, providerName, r.Item, lang, now)
			if err != nil {
				return err
			}
			if lang != langs[0] {
				continue
			}
			if err := q.InsertItemRelation(ctx, db.InsertItemRelationParams{ItemID: id, Position: int64(pos), Relation: r.Relation, RelatedID: relatedID}); err != nil {
				return err
			}
		}
	}
	return nil
}

type releaseKey struct {
	country, releaseType, platform, region string
	season, episode                        int64
}

// storeReleases records a changed or dropped Release as a Date change, a new one not; episodes of the unfetched seasons in skip stay untouched.
func storeReleases(ctx context.Context, q *db.Queries, itemID int64, rels []provider.Release, skip []int64, now int64) error {
	old, err := q.ListReleaseRows(ctx, itemID)
	if err != nil {
		return err
	}
	stored := map[releaseKey]db.ListReleaseRowsRow{}
	for _, r := range old {
		if r.Episode.Valid && slices.Contains(skip, r.Season.Int64) {
			continue
		}
		stored[releaseKey{r.Country.String, r.ReleaseType.String, r.Platform.String, r.Region.String, r.Season.Int64, r.Episode.Int64}] = r
	}
	change := func(r db.ListReleaseRowsRow, date sql.NullString, precision sql.NullString) error {
		return q.InsertDateChange(ctx, db.InsertDateChangeParams{
			ItemID: itemID, Country: r.Country, ReleaseType: r.ReleaseType, Platform: r.Platform, Region: r.Region, Season: r.Season, Episode: r.Episode,
			OldDate: r.Date, OldPrecision: r.Precision, NewDate: date, NewPrecision: precision, ChangedAt: now,
		})
	}
	for _, r := range rels {
		k := releaseKey{r.Country, r.ReleaseType, r.Platform, r.Region, int64(r.Season), int64(r.Episode)}
		s, ok := stored[k]
		delete(stored, k)
		date := nullString(r.Date)
		if !ok && r.Episode != 0 {
			if err := q.InsertEpisodeRelease(ctx, db.InsertEpisodeReleaseParams{
				ItemID: itemID, Season: sql.NullInt64{Int64: int64(r.Season), Valid: true}, Episode: sql.NullInt64{Int64: int64(r.Episode), Valid: true}, Name: r.Name, Date: date, Precision: r.Precision,
			}); err != nil {
				return err
			}
			continue
		}
		if !ok && r.Platform != "" {
			if err := q.InsertGameRelease(ctx, db.InsertGameReleaseParams{
				ItemID: itemID, Platform: nullString(r.Platform), Region: nullString(r.Region), Date: date, Precision: r.Precision,
			}); err != nil {
				return err
			}
			continue
		}
		if !ok {
			if err := q.InsertRelease(ctx, db.InsertReleaseParams{
				ItemID: itemID, Country: nullString(r.Country), ReleaseType: nullString(r.ReleaseType), Date: date, Precision: r.Precision,
			}); err != nil {
				return err
			}
			continue
		}
		if s.Name != r.Name {
			if err := q.SetReleaseName(ctx, db.SetReleaseNameParams{Name: r.Name, ID: s.ID}); err != nil {
				return err
			}
		}
		if s.Date == date && s.Precision == r.Precision {
			continue
		}
		if err := q.UpdateReleaseDate(ctx, db.UpdateReleaseDateParams{Date: date, Precision: r.Precision, ID: s.ID}); err != nil {
			return err
		}
		if err := change(s, date, nullString(r.Precision)); err != nil {
			return err
		}
	}
	for _, s := range stored {
		if err := q.DeleteRelease(ctx, s.ID); err != nil {
			return err
		}
		if err := change(s, sql.NullString{}, sql.NullString{}); err != nil {
			return err
		}
	}
	return nil
}

// jsonList encodes a nil list as [], the stored form of no entries.
func jsonList(l []string) (string, error) {
	b, err := json.Marshal(append([]string{}, l...))
	return string(b), err
}

func nullString(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }
