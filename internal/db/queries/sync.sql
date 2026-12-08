-- name: ListReleaseRows :many
SELECT id, country, release_type, platform, region, season, episode, date, precision FROM releases WHERE item_id = ?;

-- name: UpdateReleaseDate :exec
UPDATE releases SET date = ?, precision = ? WHERE id = ?;

-- name: DeleteRelease :exec
DELETE FROM releases WHERE id = ?;

-- name: InsertDateChange :exec
INSERT INTO date_changes (item_id, country, release_type, platform, region, season, episode, old_date, old_precision, new_date, new_precision, changed_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListItemDateChanges :many
SELECT country, release_type, platform, region, season, episode, old_date, old_precision, new_date, new_precision, changed_at
FROM date_changes WHERE item_id = ?
ORDER BY changed_at, id;

-- Tracked full Items; untracked and Removed Items get no background sync.
-- name: ListSyncItems :many
SELECT i.id, i.synced_at, i.next_sync_at FROM items i
WHERE i.depth = 'full' AND i.removed_at IS NULL AND EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = i.id)
    AND (i.next_sync_at IS NULL OR i.next_sync_at <= ?)
ORDER BY i.next_sync_at, i.id;

-- name: SetNextSync :exec
UPDATE items SET next_sync_at = ? WHERE id = ?;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= ?;

-- Date changes in the user's Library since a time, newest first. Movie changes count only in the Region, unless the movie has no Release there.
-- name: ListChanges :many
SELECT c.id, c.item_id, i.media_type, i.cover,
    CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name,
    c.country, c.release_type, c.platform, c.region, c.season, c.episode, c.old_date, c.old_precision, c.new_date, c.new_precision, c.changed_at
FROM date_changes c
JOIN library_items l ON l.item_id = c.item_id AND l.user_id = sqlc.arg(user_id)
JOIN items i ON i.id = c.item_id
CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region) p
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
WHERE c.changed_at >= sqlc.arg(since)
    AND (i.media_type <> 'movie' OR c.country = p.region
        OR NOT EXISTS (SELECT 1 FROM releases r WHERE r.item_id = i.id AND r.country = p.region))
ORDER BY c.changed_at DESC, c.id DESC;
