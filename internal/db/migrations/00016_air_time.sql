-- +goose Up
-- A series' Air time: IANA zone and HH:MM, empty when unknown.
ALTER TABLE items ADD COLUMN air_zone TEXT NOT NULL DEFAULT '';
ALTER TABLE items ADD COLUMN air_clock TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE items DROP COLUMN air_clock;
ALTER TABLE items DROP COLUMN air_zone;
