-- +goose Up
CREATE TABLE items (
    id             INTEGER PRIMARY KEY,
    provider       TEXT NOT NULL,
    provider_id    TEXT NOT NULL,
    media_type     TEXT NOT NULL CHECK (media_type IN ('movie', 'series', 'game')),
    depth          TEXT NOT NULL CHECK (depth IN ('shallow', 'full')),
    original_name  TEXT NOT NULL,
    original_lang  TEXT NOT NULL,
    cover          TEXT NOT NULL,
    -- The provider's headline date, shown until Releases are fetched.
    shallow_date      TEXT,
    shallow_precision TEXT NOT NULL,
    synced_at      INTEGER,
    UNIQUE (provider, provider_id)
) STRICT;

CREATE TABLE item_texts (
    item_id INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    lang    TEXT NOT NULL,
    name    TEXT NOT NULL,
    summary TEXT NOT NULL,
    tagline TEXT NOT NULL,
    PRIMARY KEY (item_id, lang)
) STRICT;

CREATE TABLE item_details (
    item_id INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    lang    TEXT NOT NULL,
    json    TEXT NOT NULL,
    PRIMARY KEY (item_id, lang)
) STRICT;

CREATE TABLE releases (
    id           INTEGER PRIMARY KEY,
    item_id      INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    country      TEXT,
    release_type TEXT CHECK (release_type IN ('theatrical', 'digital', 'physical')),
    date         TEXT,
    precision    TEXT NOT NULL CHECK (precision IN ('day', 'month', 'quarter', 'year', 'tba'))
) STRICT;

CREATE UNIQUE INDEX releases_movie_key ON releases (item_id, country, release_type) WHERE release_type IS NOT NULL;

CREATE TABLE library_items (
    user_id  INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    item_id  INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    added_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, item_id)
) STRICT;

CREATE INDEX library_items_item_id ON library_items (item_id);

-- +goose Down
DROP TABLE library_items;
DROP TABLE releases;
DROP TABLE item_details;
DROP TABLE item_texts;
DROP TABLE items;
