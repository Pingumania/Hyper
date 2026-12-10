-- A movie shows its Releases in the Region, else its earliest Release anywhere; a series shows every episode;
-- a game shows per platform its Release in game_region, else worldwide, else the earliest dated, else TBA. A Library movie without Releases shows its shallow date.
-- item_id 0 selects the user's Library; any other value selects that one Item.
-- Removed Items have no calendar entries.

-- name: ListCalendarReleases :many
SELECT i.id, i.provider, i.provider_id, i.media_type,
    CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
    CAST(COALESCE(r.country, '') AS TEXT) AS country,
    CAST(COALESCE(r.release_type, '') AS TEXT) AS release_type,
    CAST(COALESCE(r.platform, '') AS TEXT) AS platform,
    CAST(COALESCE(pl.name, r.platform, '') AS TEXT) AS platform_name,
    CAST(COALESCE(r.region, '') AS TEXT) AS region,
    r.season, r.episode,
    CAST(COALESCE(r.date, '') AS TEXT) AS date,
    r.precision, i.air_zone, i.air_clock, i.cover
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region, CAST(sqlc.arg(game_region) AS TEXT) AS game_region) p
JOIN releases r ON r.item_id = i.id
LEFT JOIN platforms pl ON pl.provider = i.provider AND pl.id = r.platform
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
WHERE ((CAST(sqlc.arg(item_id) AS INTEGER) = 0 AND i.id IN (SELECT l.item_id FROM library_items l WHERE l.user_id = sqlc.arg(user_id))) OR i.id = CAST(sqlc.arg(item_id) AS INTEGER))
    AND (CAST(sqlc.arg(media_type) AS TEXT) = '' OR i.media_type = CAST(sqlc.arg(media_type) AS TEXT)) AND i.removed_at IS NULL
    AND (r.episode IS NOT NULL
        OR (r.platform IS NOT NULL AND r.id = (SELECT x.id FROM releases x WHERE x.item_id = i.id AND x.platform = r.platform
            ORDER BY x.region IS NOT p.game_region, x.region IS NOT 'worldwide', x.date IS NULL, x.date, x.id LIMIT 1))
        OR (r.platform IS NULL AND r.country = p.region)
        OR (r.platform IS NULL AND NOT EXISTS (SELECT 1 FROM releases x WHERE x.item_id = i.id AND x.country = p.region)
            AND r.id = (SELECT x.id FROM releases x WHERE x.item_id = i.id ORDER BY x.date IS NULL, x.date, x.id LIMIT 1)))
UNION ALL
SELECT i.id, i.provider, i.provider_id, i.media_type,
    CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
    '' AS country, '' AS release_type, '' AS platform, '' AS platform_name, '' AS region, NULL AS season, NULL AS episode,
    CAST(COALESCE(i.shallow_date, '') AS TEXT) AS date,
    i.shallow_precision AS precision, i.air_zone, i.air_clock, i.cover
FROM items i
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
WHERE ((CAST(sqlc.arg(item_id) AS INTEGER) = 0 AND i.id IN (SELECT l.item_id FROM library_items l WHERE l.user_id = sqlc.arg(user_id))) OR i.id = CAST(sqlc.arg(item_id) AS INTEGER))
    AND (CAST(sqlc.arg(media_type) AS TEXT) = '' OR i.media_type = CAST(sqlc.arg(media_type) AS TEXT)) AND i.removed_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM releases x WHERE x.item_id = i.id);

-- name: SetFeedTokenHash :exec
UPDATE users SET feed_token_hash = ? WHERE id = ?;

-- name: GetUserByFeedTokenHash :one
SELECT * FROM users WHERE feed_token_hash = ? AND disabled = 0;
