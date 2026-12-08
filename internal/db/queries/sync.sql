-- name: ListReleaseRows :many
SELECT id, country, release_type, date, precision FROM releases WHERE item_id = ?;

-- name: UpdateReleaseDate :exec
UPDATE releases SET date = ?, precision = ? WHERE id = ?;

-- name: DeleteRelease :exec
DELETE FROM releases WHERE id = ?;

-- name: InsertDateChange :exec
INSERT INTO date_changes (item_id, country, release_type, old_date, old_precision, new_date, new_precision, changed_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListItemDateChanges :many
SELECT country, release_type, old_date, old_precision, new_date, new_precision, changed_at
FROM date_changes WHERE item_id = ?
ORDER BY changed_at, id;

-- Tracked full Items; untracked Items get no background sync.
-- name: ListSyncItems :many
SELECT i.id, i.synced_at, i.next_sync_at FROM items i
WHERE i.depth = 'full' AND EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = i.id)
    AND (i.next_sync_at IS NULL OR i.next_sync_at <= ?)
ORDER BY i.next_sync_at, i.id;

-- name: SetNextSync :exec
UPDATE items SET next_sync_at = ? WHERE id = ?;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= ?;
