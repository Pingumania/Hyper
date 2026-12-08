-- +goose Up
ALTER TABLE date_changes ADD COLUMN platform TEXT;
ALTER TABLE date_changes ADD COLUMN region TEXT;

-- +goose Down
ALTER TABLE date_changes DROP COLUMN region;
ALTER TABLE date_changes DROP COLUMN platform;
