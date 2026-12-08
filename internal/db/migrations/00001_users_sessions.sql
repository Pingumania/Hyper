-- +goose Up
CREATE TABLE users (
    id              INTEGER PRIMARY KEY,
    oidc_sub        TEXT UNIQUE,
    username        TEXT NOT NULL UNIQUE,
    password_hash   TEXT,
    role            TEXT NOT NULL CHECK (role IN ('user', 'admin')),
    disabled        INTEGER NOT NULL DEFAULT 0,
    region          TEXT,
    lang            TEXT,
    time_zone       TEXT,
    feed_token_hash BLOB UNIQUE
) STRICT;

CREATE TABLE sessions (
    token_hash BLOB PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL
) STRICT;

CREATE INDEX sessions_user_id ON sessions (user_id);

-- +goose Down
DROP TABLE sessions;
DROP TABLE users;
