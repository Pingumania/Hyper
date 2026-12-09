-- +goose Up
-- An episode's name in the instance Language, empty for other Releases or when the provider has none.
ALTER TABLE releases ADD COLUMN name TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE releases DROP COLUMN name;
