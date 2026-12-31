-- The names an Item list can be filtered by, most used first: those of the user's Library when library is 1, else of the Discover lists. An empty media_type means all.

-- name: ListFilterPlatforms :many
SELECT pl.name
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(library) AS INTEGER) AS library, CAST(sqlc.arg(user_id) AS INTEGER) AS user_id, CAST(sqlc.arg(media_type) AS TEXT) AS media_type) p
JOIN item_platforms ip ON ip.item_id = i.id
JOIN platforms pl ON pl.provider = i.provider AND pl.id = ip.platform
WHERE (p.media_type = '' OR i.media_type = p.media_type)
    AND CASE p.library WHEN 1 THEN EXISTS (SELECT 1 FROM library_items l WHERE l.user_id = p.user_id AND l.item_id = i.id)
        ELSE EXISTS (SELECT 1 FROM discover_entries d WHERE d.item_id = i.id) END
GROUP BY pl.name
ORDER BY COUNT(*) DESC, pl.name;

-- name: ListFilterGenres :many
SELECT g.name
FROM items i
CROSS JOIN (SELECT CAST(sqlc.arg(library) AS INTEGER) AS library, CAST(sqlc.arg(user_id) AS INTEGER) AS user_id, CAST(sqlc.arg(media_type) AS TEXT) AS media_type) p
JOIN item_genres g ON g.item_id = i.id
    AND g.lang = CASE WHEN EXISTS (SELECT 1 FROM item_genres o WHERE o.item_id = i.id AND o.lang = sqlc.arg(lang))
        THEN sqlc.arg(lang) ELSE sqlc.arg(instance_lang) END
WHERE (p.media_type = '' OR i.media_type = p.media_type)
    AND CASE p.library WHEN 1 THEN EXISTS (SELECT 1 FROM library_items l WHERE l.user_id = p.user_id AND l.item_id = i.id)
        ELSE EXISTS (SELECT 1 FROM discover_entries d WHERE d.item_id = i.id) END
GROUP BY g.name
ORDER BY COUNT(*) DESC, g.name;
