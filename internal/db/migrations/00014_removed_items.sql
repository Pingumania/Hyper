-- +goose Up
-- missing_count and missing_since track consecutive provider 404s; removed_at is set once the Item counts as Removed.
ALTER TABLE items ADD COLUMN missing_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE items ADD COLUMN missing_since INTEGER;
ALTER TABLE items ADD COLUMN removed_at INTEGER;

CREATE INDEX items_removed_at ON items (removed_at) WHERE removed_at IS NOT NULL;

-- +goose Down
DROP INDEX items_removed_at;
ALTER TABLE items DROP COLUMN removed_at;
ALTER TABLE items DROP COLUMN missing_since;
ALTER TABLE items DROP COLUMN missing_count;
