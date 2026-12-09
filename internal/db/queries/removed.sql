-- A 404 sync; the Item becomes Removed on the 3rd consecutive one at least 3 days after the first.
-- name: MarkMissing :exec
UPDATE items SET
    missing_count = missing_count + 1,
    missing_since = COALESCE(missing_since, CAST(sqlc.arg(now) AS INTEGER)),
    removed_at = CASE WHEN missing_count + 1 >= 3 AND CAST(sqlc.arg(now) AS INTEGER) - COALESCE(missing_since, CAST(sqlc.arg(now) AS INTEGER)) >= 3 * 86400
        THEN CAST(sqlc.arg(now) AS INTEGER) END
WHERE id = sqlc.arg(id);

-- name: ClearMissing :exec
UPDATE items SET missing_count = 0, missing_since = NULL WHERE id = ?;

-- name: GetMissingCount :one
SELECT missing_count FROM items WHERE id = ?;

-- name: GetItemRemovedAt :one
SELECT removed_at FROM items WHERE id = ?;

-- Removed Items past the grace period, or that nobody tracks.
-- name: ListPurgeableItems :many
SELECT id FROM items
WHERE removed_at IS NOT NULL
    AND (removed_at <= CAST(sqlc.arg(cutoff) AS INTEGER) OR NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = items.id));

-- Deleting cascades to Releases, Date changes, Library and Collection rows.
-- name: DeleteRemovedItem :exec
DELETE FROM items WHERE id = ? AND removed_at IS NOT NULL;

-- Removed Items in the user's Library since a time, newest first.
-- name: ListRemovedChanges :many
SELECT i.id, i.media_type, i.cover, CAST(COALESCE(NULLIF(t.name, ''), NULLIF(f.name, ''), i.original_name) AS TEXT) AS name, CAST(i.removed_at AS INTEGER) AS removed_at
FROM items i
JOIN library_items l ON l.item_id = i.id AND l.user_id = sqlc.arg(user_id)
LEFT JOIN item_texts t ON t.item_id = i.id AND t.lang = sqlc.arg(lang)
LEFT JOIN item_texts f ON f.item_id = i.id AND f.lang = sqlc.arg(instance_lang)
WHERE i.removed_at >= CAST(sqlc.arg(since) AS INTEGER)
ORDER BY i.removed_at DESC, i.id DESC;
