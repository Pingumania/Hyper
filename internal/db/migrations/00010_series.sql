-- +goose Up
-- returning or ended; NULL when unknown or not a series.
ALTER TABLE items ADD COLUMN series_status TEXT;
-- When every season of a series was last fetched; syncs in between skip finished seasons.
ALTER TABLE items ADD COLUMN seasons_synced_at INTEGER;

ALTER TABLE releases ADD COLUMN season INTEGER;
ALTER TABLE releases ADD COLUMN episode INTEGER;
CREATE UNIQUE INDEX releases_episode_key ON releases (item_id, season, episode) WHERE episode IS NOT NULL;

ALTER TABLE date_changes ADD COLUMN season INTEGER;
ALTER TABLE date_changes ADD COLUMN episode INTEGER;

-- +goose Down
ALTER TABLE date_changes DROP COLUMN episode;
ALTER TABLE date_changes DROP COLUMN season;
DROP INDEX releases_episode_key;
ALTER TABLE releases DROP COLUMN episode;
ALTER TABLE releases DROP COLUMN season;
ALTER TABLE items DROP COLUMN seasons_synced_at;
ALTER TABLE items DROP COLUMN series_status;
