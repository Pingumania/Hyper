-- name: SetItemPopularity :exec
UPDATE items SET popularity = ? WHERE id = ?;

-- Ranks Library Items first, then an exact name, then a name prefix, then provider popularity.
-- library 1 limits to the user's Library; collection_id 0 means no Collection limit; an empty media_type means all; platforms and genres are JSON arrays of names, of which an Item needs one each; empty means all.

-- name: SearchItems :many
SELECT i.id, i.media_type, i.cover,
    CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
    CAST(COALESCE((SELECT r.date FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_date, '') AS TEXT) AS primary_date,
    CAST(COALESCE((SELECT r.precision FROM releases r WHERE r.item_id = i.id AND r.date IS NOT NULL
        ORDER BY r.country IS NOT p.region, r.date LIMIT 1), i.shallow_precision) AS TEXT) AS primary_precision,
    l.item_id IS NOT NULL AS tracked
FROM (
    SELECT CAST(s.item_id AS INTEGER) AS item_id,
        MAX(fold(s.name) = fold(q.term)) AS exact,
        MAX(substr(fold(s.name), 1, length(q.term)) = fold(q.term)) AS prefix
    FROM (SELECT CAST(sqlc.arg(term) AS TEXT) AS term, CAST(sqlc.arg(fts) AS TEXT) AS fts) q
    JOIN item_search s ON item_search MATCH q.fts
    GROUP BY s.item_id
) m
JOIN items i ON i.id = m.item_id
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region, CAST(sqlc.arg(user_id) AS INTEGER) AS user_id,
    CAST(sqlc.arg(library) AS INTEGER) AS library, CAST(sqlc.arg(collection_id) AS INTEGER) AS collection_id,
    CAST(sqlc.arg(media_type) AS TEXT) AS media_type, CAST(sqlc.arg(platforms) AS TEXT) AS platforms, CAST(sqlc.arg(genres) AS TEXT) AS genres) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
LEFT JOIN library_items l ON l.user_id = p.user_id AND l.item_id = i.id
WHERE (p.media_type = '' OR i.media_type = p.media_type)
    AND (p.platforms = '' OR EXISTS (SELECT 1 FROM item_platforms ip JOIN items g ON g.id = ip.item_id
        JOIN platforms pl ON pl.provider = g.provider AND pl.id = ip.platform
        WHERE ip.item_id = i.id AND pl.name IN (SELECT value FROM json_each(p.platforms))))
    AND (p.genres = '' OR EXISTS (SELECT 1 FROM item_genres ig WHERE ig.item_id = i.id
        AND ig.lang IN (sqlc.arg(lang), sqlc.arg(instance_lang)) AND ig.name IN (SELECT value FROM json_each(p.genres))))
    AND (p.library = 0 OR l.item_id IS NOT NULL)
    AND (p.collection_id = 0 OR EXISTS (SELECT 1 FROM collection_items c
        WHERE c.collection_id = p.collection_id AND c.user_id = p.user_id AND c.item_id = i.id))
ORDER BY tracked DESC, m.exact DESC, m.prefix DESC, i.popularity DESC, i.id
LIMIT sqlc.arg(lim);
