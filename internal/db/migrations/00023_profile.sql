-- +goose Up
CREATE TABLE user_pictures (
    user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    -- version changes with every upload, so the picture's URL does too.
    version TEXT NOT NULL,
    jpeg    BLOB NOT NULL
) STRICT;

-- recovery marks a session started by a one-time login link; it may set a new password without the current one.
ALTER TABLE sessions ADD COLUMN recovery INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE sessions DROP COLUMN recovery;
DROP TABLE user_pictures;
