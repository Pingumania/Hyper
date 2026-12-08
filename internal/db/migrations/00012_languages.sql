-- +goose Up
-- Genres and keywords differ by Language and move next to the other text; the rest of the details document is stored once per Item.
ALTER TABLE item_texts ADD COLUMN genres TEXT NOT NULL DEFAULT '[]';
ALTER TABLE item_texts ADD COLUMN keywords TEXT NOT NULL DEFAULT '[]';
ALTER TABLE items ADD COLUMN details TEXT NOT NULL DEFAULT '{}';

UPDATE item_texts SET genres = COALESCE((SELECT json_extract(d.json, '$.genres') FROM item_details d
    WHERE d.item_id = item_texts.item_id AND d.lang = item_texts.lang), '[]');
UPDATE items SET details = COALESCE((SELECT json_remove(d.json, '$.genres') FROM item_details d
    WHERE d.item_id = items.id LIMIT 1), '{}');

DROP TABLE item_details;

-- +goose Down
CREATE TABLE item_details (
    item_id INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    lang    TEXT NOT NULL,
    json    TEXT NOT NULL,
    PRIMARY KEY (item_id, lang)
) STRICT;

INSERT INTO item_details (item_id, lang, json)
SELECT t.item_id, t.lang, json_set(i.details, '$.genres', json(t.genres)) FROM item_texts t JOIN items i ON i.id = t.item_id;

ALTER TABLE items DROP COLUMN details;
ALTER TABLE item_texts DROP COLUMN keywords;
ALTER TABLE item_texts DROP COLUMN genres;
