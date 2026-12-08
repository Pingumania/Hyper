-- +goose Up
-- viewed_at is when the Item was last opened or listed (search, Discover); untracked Items are purged 90 days after it.
ALTER TABLE items ADD COLUMN viewed_at INTEGER;
-- refresh_requested marks an untracked Item opened while stale; the worker refreshes it.
ALTER TABLE items ADD COLUMN refresh_requested INTEGER NOT NULL DEFAULT 0;
UPDATE items SET viewed_at = CAST(strftime('%s', 'now') AS INTEGER);

CREATE TABLE discover_entries (
    list       TEXT NOT NULL CHECK (list IN ('upcoming', 'popular', 'trending')),
    media_type TEXT NOT NULL CHECK (media_type IN ('movie', 'series', 'game')),
    position   INTEGER NOT NULL,
    item_id    INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL,
    PRIMARY KEY (list, media_type, position)
) STRICT;
CREATE INDEX discover_entries_item ON discover_entries (item_id);

-- +goose Down
DROP TABLE discover_entries;
ALTER TABLE items DROP COLUMN refresh_requested;
ALTER TABLE items DROP COLUMN viewed_at;
