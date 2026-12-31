-- name: CreateCollection :one
INSERT INTO collections (user_id, name) VALUES (?, ?) RETURNING id, name;

-- name: ListCollections :many
SELECT id, name, COUNT(*) OVER () AS total FROM collections WHERE user_id = sqlc.arg(user_id)
ORDER BY name COLLATE NOCASE, id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: GetCollection :one
SELECT id, name FROM collections WHERE id = ? AND user_id = ?;

-- name: RenameCollection :one
UPDATE collections SET name = ? WHERE id = ? AND user_id = ? RETURNING id, name;

-- name: DeleteCollection :execrows
DELETE FROM collections WHERE id = ? AND user_id = ?;

-- name: AddCollectionItem :exec
INSERT INTO collection_items (collection_id, user_id, item_id) VALUES (?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: RemoveCollectionItem :exec
DELETE FROM collection_items WHERE collection_id = ? AND user_id = ? AND item_id = ?;

-- An Item is Released once the last day its Primary release date can mean has passed; a series never is.
-- list is empty (all), 'upcoming' or 'released'; an empty media_type means all; platforms and genres are JSON arrays of names, of which an Item needs one each; empty means all; collection_id 0 means the whole Library.

-- name: ListLibraryPage :many
SELECT id, x.media_type, cover, name, primary_date, primary_precision, removed, COUNT(*) OVER () AS total
FROM (
    SELECT i.id, i.media_type, i.cover, l.added_at, i.removed_at IS NOT NULL AS removed,
        CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
        CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
            ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
        CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
            ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision
    FROM library_items l
    JOIN items i ON i.id = l.item_id
    CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region, CAST(sqlc.arg(collection_id) AS INTEGER) AS collection_id) p
    LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
    LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
    LEFT JOIN collection_items c ON c.collection_id = p.collection_id AND c.item_id = l.item_id
    WHERE l.user_id = sqlc.arg(user_id) AND (p.collection_id = 0 OR c.item_id IS NOT NULL)
) x
CROSS JOIN (SELECT CAST(sqlc.arg(today) AS TEXT) AS today, CAST(sqlc.arg(list) AS TEXT) AS list, CAST(sqlc.arg(media_type) AS TEXT) AS media_type,
    CAST(sqlc.arg(platforms) AS TEXT) AS platforms, CAST(sqlc.arg(genres) AS TEXT) AS genres) q
WHERE (q.media_type = '' OR x.media_type = q.media_type)
    AND (q.platforms = '' OR EXISTS (SELECT 1 FROM item_platforms ip JOIN items g ON g.id = ip.item_id
        JOIN platforms pl ON pl.provider = g.provider AND pl.id = ip.platform
        WHERE ip.item_id = x.id AND pl.name IN (SELECT value FROM json_each(q.platforms))))
    AND (q.genres = '' OR EXISTS (SELECT 1 FROM item_genres ig WHERE ig.item_id = x.id
        AND ig.lang IN (sqlc.arg(lang), sqlc.arg(instance_lang)) AND ig.name IN (SELECT value FROM json_each(q.genres))))
    AND (q.list = '' OR (q.list = 'released') = (x.media_type <> 'series' AND x.primary_date <> '' AND CASE x.primary_precision
        WHEN 'day' THEN x.primary_date
        WHEN 'month' THEN date(x.primary_date, 'start of month', '+1 month', '-1 day')
        WHEN 'quarter' THEN date(x.primary_date, 'start of month', '+3 months', '-1 day')
        WHEN 'year' THEN date(x.primary_date, 'start of year', '+1 year', '-1 day')
    END <= q.today))
ORDER BY
    CASE q.list WHEN 'upcoming' THEN x.primary_date = '' END,
    CASE q.list WHEN 'upcoming' THEN x.primary_date END,
    CASE q.list WHEN 'released' THEN x.primary_date END DESC,
    x.added_at DESC, x.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- The ids of the user's Collections that hold an Item.
-- name: ListItemCollections :many
SELECT collection_id FROM collection_items WHERE user_id = ? AND item_id = ? ORDER BY collection_id;
