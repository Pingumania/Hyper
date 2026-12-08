-- +goose Up
-- One cached image file; path is relative to the image directory under the data directory.
CREATE TABLE images (
    path         TEXT PRIMARY KEY,
    item_id      INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    url          TEXT NOT NULL,
    blurhash     TEXT NOT NULL,
    bytes        INTEGER NOT NULL,
    last_used_at INTEGER NOT NULL
) STRICT;
CREATE INDEX images_item ON images (item_id);

-- +goose Down
DROP TABLE images;
