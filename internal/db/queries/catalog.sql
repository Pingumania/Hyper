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
UPDATE items SET depth = 'full', original_name = ?, original_lang = ?, cover = ?, shallow_date = ?, shallow_precision = ?, synced_at = ?
WHERE id = ?;

-- name: UpsertItemText :exec
INSERT INTO item_texts (item_id, lang, name, summary, tagline) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (item_id, lang) DO UPDATE SET name = excluded.name, summary = excluded.summary, tagline = excluded.tagline;

-- name: UpsertItemDetails :exec
INSERT INTO item_details (item_id, lang, json) VALUES (?, ?, ?)
ON CONFLICT (item_id, lang) DO UPDATE SET json = excluded.json;

-- name: DeleteReleases :exec
DELETE FROM releases WHERE item_id = ?;

-- name: InsertRelease :exec
INSERT INTO releases (item_id, country, release_type, date, precision) VALUES (?, ?, ?, ?, ?);

-- name: ListReleases :many
SELECT country, release_type, date, precision FROM releases WHERE item_id = ?
ORDER BY country, date;

-- The Primary release date is the earliest dated Release in the Region, else the earliest anywhere, else the shallow date.

-- name: GetItem :one
SELECT i.id, i.media_type, i.depth, i.cover,
    CAST(COALESCE(t.name, i.original_name) AS TEXT) AS name,
    CAST(COALESCE(t.summary, '') AS TEXT) AS summary,
    CAST(COALESCE(t.tagline, '') AS TEXT) AS tagline,
    CAST(COALESCE(d.json, '{}') AS TEXT) AS details,
    CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
    CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision,
    EXISTS (SELECT 1 FROM library_items l WHERE l.user_id = sqlc.arg(user_id) AND l.item_id = i.id) AS tracked
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_details d ON d.item_id = i.id AND d.lang = sqlc.arg(lang)
WHERE i.id = sqlc.arg(id);

-- name: ListItemSummaries :many
SELECT i.id, i.media_type, i.cover,
    CAST(COALESCE(t.name, i.original_name) AS TEXT) AS name,
    CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
    CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision,
    EXISTS (SELECT 1 FROM library_items l WHERE l.user_id = sqlc.arg(user_id) AND l.item_id = i.id) AS tracked
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
WHERE i.id IN (sqlc.slice(ids));

-- name: ListLibrary :many
SELECT i.id, i.media_type, i.cover,
    CAST(COALESCE(t.name, i.original_name) AS TEXT) AS name,
    CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
    CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision
FROM library_items l
JOIN items i ON i.id = l.item_id
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
WHERE l.user_id = sqlc.arg(user_id)
ORDER BY l.added_at DESC, i.id;

-- name: TrackItem :exec
INSERT INTO library_items (user_id, item_id, added_at) VALUES (?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: UntrackItem :exec
DELETE FROM library_items WHERE user_id = ? AND item_id = ?;
