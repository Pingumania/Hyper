-- name: InsertEpisodeRelease :exec
INSERT INTO releases (item_id, season, episode, date, precision) VALUES (?, ?, ?, ?, ?);

-- name: ListEpisodeReleases :many
SELECT CAST(season AS INTEGER) AS season, CAST(episode AS INTEGER) AS episode, date, precision FROM releases
WHERE item_id = ? AND episode IS NOT NULL
ORDER BY season, episode;

-- name: GetSeriesSync :one
SELECT CAST(COALESCE(series_status, '') AS TEXT) AS series_status, seasons_synced_at FROM items WHERE id = ?;

-- name: SetSeriesStatus :exec
UPDATE items SET series_status = ? WHERE id = ?;

-- name: SetSeasonsSyncedAt :exec
UPDATE items SET seasons_synced_at = ? WHERE id = ?;

-- Seasons whose episodes all aired before today; the last season never counts, since new episodes join it.

-- name: ListFinishedSeasons :many
SELECT CAST(r.season AS INTEGER) AS season FROM releases r
WHERE r.item_id = sqlc.arg(item_id) AND r.episode IS NOT NULL
GROUP BY r.season
HAVING r.season < (SELECT MAX(x.season) FROM releases x WHERE x.item_id = sqlc.arg(item_id) AND x.episode IS NOT NULL)
    AND MIN(COALESCE(r.precision = 'day' AND r.date < CAST(sqlc.arg(today) AS TEXT), 0)) = 1
ORDER BY r.season;
