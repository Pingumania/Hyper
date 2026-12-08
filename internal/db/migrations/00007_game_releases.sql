-- +goose Up
ALTER TABLE releases ADD COLUMN platform TEXT;
-- IGDB release region name, such as europe or worldwide.
ALTER TABLE releases ADD COLUMN region TEXT;

CREATE UNIQUE INDEX releases_game_key ON releases (item_id, platform, region) WHERE platform IS NOT NULL;

-- +goose Down
DROP INDEX releases_game_key;
ALTER TABLE releases DROP COLUMN region;
ALTER TABLE releases DROP COLUMN platform;
