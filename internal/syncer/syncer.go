// Package syncer is the in-process worker that keeps tracked Items fresh and cleans up expired state.
package syncer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"hyper/internal/calendar"
	"hyper/internal/catalog"
	"hyper/internal/db"
	"hyper/internal/images"
	"hyper/internal/provider"
	"hyper/internal/settings"

	"golang.org/x/sync/errgroup"
)

const (
	// Tick is how often Run looks for due work.
	Tick = time.Minute
	// Workers is how many Items sync at once.
	Workers = 4
	// DiscoverEvery is how long a stored Discover list stays fresh.
	DiscoverEvery = 6 * time.Hour
	// PreloadTimeout bounds one run's Discover cover downloads, so a slow image host cannot hold up syncing.
	PreloadTimeout = 2 * time.Minute
	// UnviewedFor is how long an untracked Item stays without a view before it is purged.
	UnviewedFor = 90 * 24 * time.Hour
)

var (
	discoverLists = []string{"upcoming", "popular", "trending"}
	mediaTypes    = []string{provider.Movie, provider.Series, provider.Game}
)

type Syncer struct {
	DB       *sql.DB
	Catalog  *catalog.Catalog
	Settings settings.Store
	Images   *images.Cache
	Now      func() time.Time
	// Wake starts a run before the next Tick.
	Wake <-chan struct{}
}

// Run calls RunOnce every Tick and on every Wake until ctx ends.
func (s *Syncer) Run(ctx context.Context) {
	t := time.NewTicker(Tick)
	defer t.Stop()
	for {
		if err := s.RunOnce(ctx); err != nil {
			slog.Error("sync", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-s.Wake:
		}
	}
}

// RunOnce does all work that is due now.
func (s *Syncer) RunOnce(ctx context.Context) error {
	now := s.Now()
	q := db.New(s.DB)
	if err := q.DeleteExpiredSessions(ctx, now.Unix()); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	capMB, err := s.Settings.Get(ctx, "image_cache_cap_mb")
	if err != nil {
		return err
	}
	mb, err := strconv.ParseInt(capMB, 10, 64)
	if err != nil {
		return fmt.Errorf("image_cache_cap_mb: %w", err)
	}
	if err := s.Images.Evict(ctx, mb<<20); err != nil {
		return fmt.Errorf("evict images: %w", err)
	}
	langs, err := s.Settings.Languages(ctx)
	if err != nil {
		return err
	}
	if err := q.DeleteTextsNotIn(ctx, langs); err != nil {
		return fmt.Errorf("drop unused languages: %w", err)
	}
	monthly, err := s.interval(ctx, "sync_monthly_interval")
	if err != nil {
		return err
	}
	items, err := q.ListSyncItems(ctx, sql.NullInt64{Int64: now.Unix(), Valid: true})
	if err != nil {
		return fmt.Errorf("list due items: %w", err)
	}
	// Provider adapters pace their own requests, so the pool only bounds concurrency.
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(Workers)
	for _, it := range items {
		g.Go(func() error {
			next := now
			var err error
			if !it.NextSyncAt.Valid {
				// A user's first-time fetch: schedule from that fetch instead of fetching again.
				if next, err = s.next(gctx, q, it.ID, time.Unix(it.SyncedAt.Int64, 0)); err != nil {
					return err
				}
			}
			if !next.After(now) {
				if err := s.refresh(gctx, q, it.ID, monthly); err != nil {
					return err
				}
				if next, err = s.next(gctx, q, it.ID, s.Now()); err != nil {
					return err
				}
			}
			if err := q.SetNextSync(gctx, db.SetNextSyncParams{NextSyncAt: sql.NullInt64{Int64: next.Unix(), Valid: true}, ID: it.ID}); err != nil {
				return fmt.Errorf("schedule item %d: %w", it.ID, err)
			}
			return nil
		})
	}
	requested, err := q.ListRefreshRequestedItems(ctx)
	if err != nil {
		return fmt.Errorf("list refresh requests: %w", err)
	}
	for _, id := range requested {
		g.Go(func() error {
			if err := s.refresh(gctx, q, id, monthly); err != nil {
				return err
			}
			if err := q.ClearRefreshRequested(gctx, id); err != nil {
				return fmt.Errorf("item %d refresh request: %w", id, err)
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return err
	}
	listed, err := s.discover(ctx, q, now)
	if err != nil {
		return err
	}
	if err := s.purge(ctx, q, now); err != nil {
		return err
	}
	s.preloadCovers(ctx, listed)
	return nil
}

// discover replaces each Discover list whose entries have expired and returns the Items of those lists; a list whose provider fails keeps its old entries and is retried next tick.
func (s *Syncer) discover(ctx context.Context, q *db.Queries, now time.Time) ([]int64, error) {
	var listed []int64
	for _, list := range discoverLists {
		for _, mediaType := range mediaTypes {
			fresh, err := q.CountFreshDiscoverEntries(ctx, db.CountFreshDiscoverEntriesParams{List: list, MediaType: mediaType, ExpiresAt: now.Unix()})
			if err != nil {
				return nil, fmt.Errorf("discover %s %s: %w", list, mediaType, err)
			}
			if fresh > 0 {
				continue
			}
			ids, ok, err := s.Catalog.List(ctx, list, mediaType)
			if err != nil {
				slog.Error("discover list", "list", list, "type", mediaType, "err", err)
				continue
			}
			if !ok {
				continue
			}
			if err := s.storeList(ctx, list, mediaType, ids, now.Add(DiscoverEvery)); err != nil {
				return nil, err
			}
			listed = append(listed, ids...)
		}
	}
	return listed, nil
}

// preloadCovers caches the Items' covers; one that fails is fetched when a user first sees it.
func (s *Syncer) preloadCovers(ctx context.Context, ids []int64) {
	ctx, cancel := context.WithTimeout(ctx, PreloadTimeout)
	defer cancel()
	slices.Sort(ids)
	var g errgroup.Group
	g.SetLimit(Workers)
	for _, id := range slices.Compact(ids) {
		g.Go(func() error {
			if ctx.Err() != nil {
				return nil
			}
			if err := s.Images.Preload(ctx, id); err != nil {
				slog.Warn("preload cover", "item", id, "err", err)
			}
			return nil
		})
	}
	g.Wait()
}

func (s *Syncer) storeList(ctx context.Context, list, mediaType string, ids []int64, expires time.Time) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("discover %s %s: %w", list, mediaType, err)
	}
	defer tx.Rollback()
	q := db.New(tx)
	if err := q.DeleteDiscoverList(ctx, db.DeleteDiscoverListParams{List: list, MediaType: mediaType}); err != nil {
		return fmt.Errorf("discover %s %s: %w", list, mediaType, err)
	}
	for i, id := range ids {
		if err := q.InsertDiscoverEntry(ctx, db.InsertDiscoverEntryParams{List: list, MediaType: mediaType, Position: int64(i), ItemID: id, ExpiresAt: expires.Unix()}); err != nil {
			return fmt.Errorf("discover %s %s: %w", list, mediaType, err)
		}
	}
	return tx.Commit()
}

// refresh syncs one Item and counts provider 404s towards Removed; other provider errors are only logged.
func (s *Syncer) refresh(ctx context.Context, q *db.Queries, id int64, monthly time.Duration) error {
	err := s.Catalog.Sync(ctx, id, monthly)
	switch {
	case err == nil:
		err = q.ClearMissing(ctx, id)
	case errors.Is(err, catalog.ErrGone):
		err = q.MarkMissing(ctx, db.MarkMissingParams{Now: s.Now().Unix(), ID: id})
	default:
		slog.Error("sync item", "item", id, "err", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("item %d missing state: %w", id, err)
	}
	return nil
}

// purge deletes Removed Items past the grace period, Removed Items nobody tracks, and untracked Items not viewed for UnviewedFor.
func (s *Syncer) purge(ctx context.Context, q *db.Queries, now time.Time) error {
	v, err := s.Settings.Get(ctx, "removed_grace_days")
	if err != nil {
		return err
	}
	days, err := strconv.Atoi(v)
	if err != nil {
		return fmt.Errorf("removed_grace_days: %w", err)
	}
	removed, err := q.ListPurgeableItems(ctx, now.AddDate(0, 0, -days).Unix())
	if err != nil {
		return fmt.Errorf("list purgeable items: %w", err)
	}
	if err := s.deleteItems(ctx, "removed", removed, q.DeleteRemovedItem); err != nil {
		return err
	}
	cutoff := now.Add(-UnviewedFor).Unix()
	unviewed, err := q.ListUnviewedItems(ctx, cutoff)
	if err != nil {
		return fmt.Errorf("list unviewed items: %w", err)
	}
	return s.deleteItems(ctx, "unviewed", unviewed, func(ctx context.Context, id int64) error {
		return q.DeleteUnviewedItem(ctx, db.DeleteUnviewedItemParams{ID: id, Cutoff: cutoff})
	})
}

// deleteItems deletes each Item with del, which rechecks why the Item may go, after deleting its cached images.
func (s *Syncer) deleteItems(ctx context.Context, why string, ids []int64, del func(context.Context, int64) error) error {
	for _, id := range ids {
		// Image rows cascade with the Item but their files do not, so images go first.
		if err := s.Images.DeleteItem(ctx, id); err != nil {
			return fmt.Errorf("item %d images: %w", id, err)
		}
		if err := del(ctx, id); err != nil {
			return fmt.Errorf("purge item %d: %w", id, err)
		}
		slog.Info("purged item", "item", id, "why", why)
	}
	return nil
}

// next returns when an Item synced at from should sync again, by its tier.
func (s *Syncer) next(ctx context.Context, q *db.Queries, id int64, from time.Time) (time.Time, error) {
	rels, err := q.ListReleases(ctx, id)
	if err != nil {
		return time.Time{}, fmt.Errorf("item %d releases: %w", id, err)
	}
	series, err := q.GetSeriesSync(ctx, id)
	if err != nil {
		return time.Time{}, fmt.Errorf("item %d: %w", id, err)
	}
	key := tier(rels, series.SeriesStatus, from)
	missing, err := q.GetMissingCount(ctx, id)
	if err != nil {
		return time.Time{}, fmt.Errorf("item %d: %w", id, err)
	}
	// A 404 is rechecked daily so Removed detection never waits for a slow tier.
	if missing > 0 {
		key = "sync_daily_interval"
	}
	d, err := s.interval(ctx, key)
	if err != nil {
		return time.Time{}, err
	}
	return from.Add(d), nil
}

func (s *Syncer) interval(ctx context.Context, key string) (time.Duration, error) {
	v, err := s.Settings.Get(ctx, key)
	if err != nil {
		return 0, err
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}

// tier picks the interval setting from the Releases, with today in now's zone (the instance time zone) since no user is involved.
func tier(rels []db.ListReleasesRow, seriesStatus string, now time.Time) string {
	today := now.Format(time.DateOnly)
	soon := now.AddDate(0, 0, 90).Format(time.DateOnly)
	released, pending := false, false
	for _, r := range rels {
		switch {
		case !r.Date.Valid || r.Date.String == "":
			pending = true
		case r.Precision != provider.Day:
			pending = pending || calendar.PeriodEnd(r.Date.String, r.Precision) >= today
		case r.Date.String < today:
			released = true
		case r.Date.String <= soon:
			return "sync_daily_interval"
		default:
			pending = true
		}
	}
	switch {
	case seriesStatus == provider.Returning:
		return "sync_daily_interval"
	case seriesStatus == provider.Ended:
		return "sync_monthly_interval"
	case released && !pending:
		return "sync_monthly_interval"
	}
	return "sync_weekly_interval"
}
