-- +goose Up
CREATE TABLE item_platforms (
    item_id  INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    platform TEXT NOT NULL,
    PRIMARY KEY (item_id, platform)
) STRICT;

INSERT INTO item_platforms (item_id, platform) SELECT DISTINCT item_id, platform FROM releases WHERE platform IS NOT NULL;

-- Lets the worker refresh the game lists at once, which stores the platforms of their Shallow Items.
UPDATE discover_entries SET expires_at = 0 WHERE media_type = 'game';

-- +goose Down
DROP TABLE item_platforms;
