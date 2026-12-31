-- name: UpsertShallowItem :one
INSERT INTO items (provider, provider_id, media_type, depth, original_name, original_lang, cover, shallow_date, shallow_precision)
VALUES (?, ?, ?, 'shallow', ?, ?, ?, ?, ?)
ON CONFLICT (provider, provider_id) DO UPDATE SET
    cover = excluded.cover, shallow_date = excluded.shallow_date, shallow_precision = excluded.shallow_precision
RETURNING id;

-- name: UpsertItemName :exec
INSERT INTO item_texts (item_id, lang, name, summary, tagline) VALUES (?, ?, ?, ?, '')
ON CONFLICT (item_id, lang) DO UPDATE SET name = excluded.name;

-- name: GetItemRef :one
SELECT id, provider, provider_id, depth FROM items WHERE id = ?;

-- name: UpdateFullItem :exec
UPDATE items SET depth = 'full', original_name = ?, original_lang = ?, cover = ?, shallow_date = ?, shallow_precision = ?, synced_at = ?, details = ?
WHERE id = ?;

-- name: UpsertItemText :exec
INSERT INTO item_texts (item_id, lang, name, summary, tagline, keywords) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (item_id, lang) DO UPDATE SET
    name = excluded.name, summary = excluded.summary, tagline = excluded.tagline, keywords = excluded.keywords;

-- name: DeleteItemGenres :exec
DELETE FROM item_genres WHERE item_id = ? AND lang = ?;

-- name: AddItemGenre :exec
INSERT INTO item_genres (item_id, lang, name, position) VALUES (?, ?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: InsertRelease :exec
INSERT INTO releases (item_id, country, release_type, date, precision) VALUES (?, ?, ?, ?, ?);

-- Every Release of an Item: episodes in order, else grouped by platform or country, TBA last within each group.
-- name: ListReleases :many
SELECT r.country, r.release_type, r.platform, CAST(COALESCE(pl.name, r.platform, '') AS TEXT) AS platform_name,
    r.region, r.season, r.episode, r.name, r.date, r.precision
FROM releases r
JOIN items i ON i.id = r.item_id
LEFT JOIN platforms pl ON pl.provider = i.provider AND pl.id = r.platform
WHERE r.item_id = ?
ORDER BY r.season, r.episode, platform_name, r.country, r.date IS NULL, r.date, r.region, r.release_type;

-- Missing text falls back to the instance Language, then the original name.
-- The Primary release date is the earliest dated Release in the Region, else the earliest anywhere, else the shallow date.

-- name: GetItem :one
SELECT i.id, i.media_type, i.depth, i.cover, i.original_name,
    CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
    CAST(COALESCE(NULLIF(t.summary, ''), f.summary, '') AS TEXT) AS summary,
    CAST(COALESCE(NULLIF(t.tagline, ''), f.tagline, '') AS TEXT) AS tagline,
    CAST((SELECT json_group_array(g.name) FROM (SELECT ig.name FROM item_genres ig WHERE ig.item_id = i.id
        AND ig.lang = CASE WHEN EXISTS (SELECT 1 FROM item_genres o WHERE o.item_id = i.id AND o.lang = sqlc.arg(lang))
            THEN sqlc.arg(lang) ELSE sqlc.arg(instance_lang) END
        ORDER BY ig.position) g) AS TEXT) AS genres,
    CAST(COALESCE(NULLIF(t.keywords, '[]'), f.keywords, '[]') AS TEXT) AS keywords,
    i.details,
    CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
    CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision,
    EXISTS (SELECT 1 FROM library_items l WHERE l.user_id = sqlc.arg(user_id) AND l.item_id = i.id) AS tracked
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
WHERE i.id = sqlc.arg(id);

-- platforms and genres are JSON arrays of names, of which an Item needs one each; empty means all.
-- name: ListItemSummaries :many
SELECT i.id, i.media_type, i.cover,
    CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
    CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
    CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision,
    EXISTS (SELECT 1 FROM library_items l WHERE l.user_id = sqlc.arg(user_id) AND l.item_id = i.id) AS tracked
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region, CAST(sqlc.arg(platforms) AS TEXT) AS platforms, CAST(sqlc.arg(genres) AS TEXT) AS genres) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
WHERE (p.platforms = '' OR EXISTS (SELECT 1 FROM item_platforms ip JOIN items g ON g.id = ip.item_id
        JOIN platforms pl ON pl.provider = g.provider AND pl.id = ip.platform
        WHERE ip.item_id = i.id AND pl.name IN (SELECT value FROM json_each(p.platforms))))
    AND (p.genres = '' OR EXISTS (SELECT 1 FROM item_genres ig WHERE ig.item_id = i.id
        AND ig.lang IN (sqlc.arg(lang), sqlc.arg(instance_lang)) AND ig.name IN (SELECT value FROM json_each(p.genres))))
    AND i.id IN (sqlc.slice(ids));

-- name: TrackItem :exec
INSERT INTO library_items (user_id, item_id, added_at) VALUES (?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: UntrackItem :exec
DELETE FROM library_items WHERE user_id = ? AND item_id = ?;
