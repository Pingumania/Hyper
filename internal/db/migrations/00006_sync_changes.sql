-- +goose Up
ALTER TABLE items ADD COLUMN next_sync_at INTEGER;

-- One Date change of a Release, keyed like the Release so it outlives a dropped one; new_precision is NULL when the provider dropped the Release.
CREATE TABLE date_changes (
    id            INTEGER PRIMARY KEY,
    item_id       INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    country       TEXT,
    release_type  TEXT,
    old_date      TEXT,
    old_precision TEXT NOT NULL,
    new_date      TEXT,
    new_precision TEXT,
    changed_at    INTEGER NOT NULL
) STRICT;

CREATE INDEX date_changes_item_id ON date_changes (item_id, changed_at);
CREATE INDEX date_changes_changed_at ON date_changes (changed_at);

-- +goose Down
DROP TABLE date_changes;
ALTER TABLE items DROP COLUMN next_sync_at;
