// Package syncer is the in-process worker that keeps tracked Items fresh and cleans up expired state.
package syncer

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"hyper/internal/catalog"
	"hyper/internal/db"
	"hyper/internal/provider"
	"hyper/internal/settings"
)

// Tick is how often Run looks for due work.
const Tick = time.Minute

type Syncer struct {
	DB       *sql.DB
	Catalog  *catalog.Catalog
	Settings settings.Store
	Now      func() time.Time
}

// Run calls RunOnce every Tick until ctx ends.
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
	lang, err := s.Settings.Get(ctx, "default_language")
	if err != nil {
		return err
	}
	monthly, err := s.interval(ctx, "sync_monthly_interval")
	if err != nil {
		return err
	}
	items, err := q.ListSyncItems(ctx, sql.NullInt64{Int64: now.Unix(), Valid: true})
	if err != nil {
		return fmt.Errorf("list due items: %w", err)
	}
	// shortcut: one Item at a time with no rate limiter, add a pool and per-provider limiter when Libraries outgrow a tick.
	for _, it := range items {
		next := now
		if !it.NextSyncAt.Valid {
			// A user's first-time fetch: schedule from that fetch instead of fetching again.
			if next, err = s.next(ctx, q, it.ID, time.Unix(it.SyncedAt.Int64, 0)); err != nil {
				return err
			}
		}
		if !next.After(now) {
			if err := s.Catalog.Sync(ctx, it.ID, lang, monthly); err != nil {
				slog.Error("sync item", "item", it.ID, "err", err)
			}
			if next, err = s.next(ctx, q, it.ID, s.Now()); err != nil {
				return err
			}
		}
		if err := q.SetNextSync(ctx, db.SetNextSyncParams{NextSyncAt: sql.NullInt64{Int64: next.Unix(), Valid: true}, ID: it.ID}); err != nil {
			return fmt.Errorf("schedule item %d: %w", it.ID, err)
		}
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
	d, err := s.interval(ctx, tier(rels, series.SeriesStatus, from))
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

// tier returns the interval setting for an Item: daily with a day-precision Release within 90 days or as a returning series,
// monthly once Released or as an ended series, else weekly.
func tier(rels []db.ListReleasesRow, seriesStatus string, now time.Time) string {
	today := now.UTC().Format(time.DateOnly)
	soon := now.UTC().AddDate(0, 0, 90).Format(time.DateOnly)
	released := false
	for _, r := range rels {
		if !r.Date.Valid || r.Precision != provider.Day {
			continue
		}
		if r.Date.String >= today && r.Date.String <= soon {
			return "sync_daily_interval"
		}
		released = released || r.Date.String < today
	}
	switch {
	case seriesStatus == provider.Returning:
		return "sync_daily_interval"
	case seriesStatus == provider.Ended:
		return "sync_monthly_interval"
	case released:
		return "sync_monthly_interval"
	}
	return "sync_weekly_interval"
}
