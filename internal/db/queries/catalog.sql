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
INSERT INTO item_texts (item_id, lang, name, summary, tagline, genres, keywords) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (item_id, lang) DO UPDATE SET
    name = excluded.name, summary = excluded.summary, tagline = excluded.tagline, genres = excluded.genres, keywords = excluded.keywords;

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
    CAST(COALESCE(NULLIF(t.genres, '[]'), f.genres, '[]') AS TEXT) AS genres,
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

-- name: ListItemSummaries :many
SELECT i.id, i.media_type, i.cover,
    CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
    CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
    CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision,
    EXISTS (SELECT 1 FROM library_items l WHERE l.user_id = sqlc.arg(user_id) AND l.item_id = i.id) AS tracked
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
WHERE i.id IN (sqlc.slice(ids));

-- name: TrackItem :exec
INSERT INTO library_items (user_id, item_id, added_at) VALUES (?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: UntrackItem :exec
DELETE FROM library_items WHERE user_id = ? AND item_id = ?;
