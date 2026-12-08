-- name: SetItemPopularity :exec
UPDATE items SET popularity = ? WHERE id = ?;

-- Ranks Library Items first, then an exact name, then a name prefix, then provider popularity.
-- library 1 limits to the user's Library; collection_id 0 means no Collection limit; an empty media_type means all.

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
        MAX(lower(s.name) = lower(q.term)) AS exact,
        MAX(substr(lower(s.name), 1, length(q.term)) = lower(q.term)) AS prefix
    FROM (SELECT CAST(sqlc.arg(term) AS TEXT) AS term, CAST(sqlc.arg(fts) AS TEXT) AS fts) q
    JOIN item_search s ON item_search MATCH q.fts
    GROUP BY s.item_id
) m
JOIN items i ON i.id = m.item_id
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region, CAST(sqlc.arg(user_id) AS INTEGER) AS user_id,
    CAST(sqlc.arg(library) AS INTEGER) AS library, CAST(sqlc.arg(collection_id) AS INTEGER) AS collection_id,
    CAST(sqlc.arg(media_type) AS TEXT) AS media_type) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
LEFT JOIN library_items l ON l.user_id = p.user_id AND l.item_id = i.id
WHERE (p.media_type = '' OR i.media_type = p.media_type)
    AND (p.library = 0 OR l.item_id IS NOT NULL)
    AND (p.collection_id = 0 OR EXISTS (SELECT 1 FROM collection_items c
        WHERE c.collection_id = p.collection_id AND c.user_id = p.user_id AND c.item_id = i.id))
ORDER BY tracked DESC, m.exact DESC, m.prefix DESC, i.popularity DESC, i.id
LIMIT sqlc.arg(lim);
