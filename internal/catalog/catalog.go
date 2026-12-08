// Package catalog stores Items and their Releases and does the first-time provider lookups that cannot wait for the sync worker.
package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"golang.org/x/sync/singleflight"

	"hyper/internal/db"
	"hyper/internal/provider"
)

// Timeout bounds a first-time lookup, since a user is waiting on it.
const Timeout = 10 * time.Second

var (
	ErrNotFound = errors.New("item not found")
	// ErrProvider means a provider call failed; the caller sees a gateway error.
	ErrProvider = errors.New("provider unavailable")
)

type Catalog struct {
	DB        *sql.DB
	Providers []provider.Provider
	Now       func() time.Time
	group     singleflight.Group
}

func (c *Catalog) provider(name string) provider.Provider {
	for _, p := range c.Providers {
		if p.Name() == name {
			return p
		}
	}
	return nil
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
	q := db.New(tx)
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
	return id, tx.Commit()
}

// EnsureFull fetches a shallow Item in full; full Items are left to the sync worker.
func (c *Catalog) EnsureFull(ctx context.Context, id int64, lang string) error {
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
	_, err = c.lookup(ctx, "fetch\x00"+strconv.FormatInt(id, 10)+"\x00"+lang, func(ctx context.Context) (any, error) {
		p := c.provider(ref.Provider)
		if p == nil {
			return nil, fmt.Errorf("item %d: provider %q not registered: %w", id, ref.Provider, ErrProvider)
		}
		it, err := p.Fetch(ctx, ref.ProviderID, lang)
		if errors.Is(err, provider.ErrNotFound) {
			return nil, ErrNotFound
		}
		if err != nil {
			slog.Error("provider fetch", "provider", ref.Provider, "item", id, "err", err)
			return nil, ErrProvider
		}
		return nil, c.storeFull(ctx, id, it, lang)
	})
	return err
}

func (c *Catalog) storeFull(ctx context.Context, id int64, it provider.Item, lang string) error {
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
		SyncedAt: sql.NullInt64{Int64: c.Now().Unix(), Valid: true},
	}); err != nil {
		return fmt.Errorf("store item %d: %w", id, err)
	}
	if err := q.UpsertItemText(ctx, db.UpsertItemTextParams{ItemID: id, Lang: lang, Name: it.Name, Summary: it.Summary, Tagline: it.Tagline}); err != nil {
		return fmt.Errorf("store item %d text: %w", id, err)
	}
	if err := q.UpsertItemDetails(ctx, db.UpsertItemDetailsParams{ItemID: id, Lang: lang, Json: string(details)}); err != nil {
		return fmt.Errorf("store item %d details: %w", id, err)
	}
	if err := q.DeleteReleases(ctx, id); err != nil {
		return fmt.Errorf("store item %d releases: %w", id, err)
	}
	for _, r := range it.Releases {
		if r.Platform != "" {
			if err := q.InsertGameRelease(ctx, db.InsertGameReleaseParams{
				ItemID: id, Platform: nullString(r.Platform), Region: nullString(r.Region), Date: nullString(r.Date), Precision: r.Precision,
			}); err != nil {
				return fmt.Errorf("store item %d release: %w", id, err)
			}
			continue
		}
		if err := q.InsertRelease(ctx, db.InsertReleaseParams{
			ItemID: id, Country: nullString(r.Country), ReleaseType: nullString(r.ReleaseType),
			Date: nullString(r.Date), Precision: r.Precision,
		}); err != nil {
			return fmt.Errorf("store item %d release: %w", id, err)
		}
	}
	return tx.Commit()
}

func nullString(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }
