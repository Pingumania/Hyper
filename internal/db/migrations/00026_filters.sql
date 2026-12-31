-- +goose Up
ALTER TABLE platforms DROP COLUMN kind;

CREATE TABLE item_genres (
    item_id  INTEGER NOT NULL,
    lang     TEXT NOT NULL,
    name     TEXT NOT NULL,
    position INTEGER NOT NULL,
    PRIMARY KEY (item_id, lang, name),
    FOREIGN KEY (item_id, lang) REFERENCES item_texts (item_id, lang) ON DELETE CASCADE
) STRICT;

INSERT OR IGNORE INTO item_genres (item_id, lang, name, position)
SELECT t.item_id, t.lang, g.value, g.key FROM item_texts t, json_each(t.genres) g;

ALTER TABLE item_texts DROP COLUMN genres;

-- Lets the worker refresh the Discover lists at once, which stores the genres of their Shallow Items.
UPDATE discover_entries SET expires_at = 0;

-- +goose Down
ALTER TABLE item_texts ADD COLUMN genres TEXT NOT NULL DEFAULT '[]';
UPDATE item_texts SET genres = (SELECT json_group_array(g.name) FROM (SELECT name FROM item_genres
    WHERE item_id = item_texts.item_id AND lang = item_texts.lang ORDER BY position) g);
DROP TABLE item_genres;
ALTER TABLE platforms ADD COLUMN kind TEXT NOT NULL DEFAULT '' CHECK (kind IN ('', 'pc', 'console'));
