-- +goose Up
CREATE TABLE platforms (
    provider TEXT NOT NULL,
    id       TEXT NOT NULL,
    name     TEXT NOT NULL,
    PRIMARY KEY (provider, id)
) STRICT;

-- +goose Down
DROP TABLE platforms;
