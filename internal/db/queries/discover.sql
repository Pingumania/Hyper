-- A Discover list is due when none of its entries is still fresh.
-- name: CountFreshDiscoverEntries :one
SELECT COUNT(*) FROM discover_entries WHERE list = ? AND media_type = ? AND expires_at > ?;

-- name: DeleteDiscoverList :exec
DELETE FROM discover_entries WHERE list = ? AND media_type = ?;

-- name: InsertDiscoverEntry :exec
INSERT INTO discover_entries (list, media_type, position, item_id, expires_at) VALUES (?, ?, ?, ?, ?);

-- name: ListDiscoverItemIDs :many
SELECT item_id FROM discover_entries WHERE list = ? AND media_type = ? ORDER BY position;

-- name: SetItemViewed :exec
UPDATE items SET viewed_at = CAST(sqlc.arg(now) AS INTEGER) WHERE id = sqlc.arg(id);

-- Opening an Item counts as a view; an untracked full Item synced before stale_before is also marked for a worker refresh.
-- name: ViewItem :exec
UPDATE items SET viewed_at = CAST(sqlc.arg(now) AS INTEGER),
    refresh_requested = refresh_requested OR (depth = 'full' AND synced_at < CAST(sqlc.arg(stale_before) AS INTEGER)
        AND NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = items.id))
WHERE id = sqlc.arg(id);

-- name: ListRefreshRequestedItems :many
SELECT id FROM items WHERE refresh_requested = 1 AND removed_at IS NULL ORDER BY id;

-- name: ClearRefreshRequested :exec
UPDATE items SET refresh_requested = 0 WHERE id = ?;

-- Untracked Items not viewed since cutoff; Collections hold only tracked Items, so they are covered too.
-- name: ListUnviewedItems :many
SELECT id FROM items
WHERE viewed_at <= CAST(sqlc.arg(cutoff) AS INTEGER) AND NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = items.id);

-- Deletes only if still untracked and unviewed, so an Item tracked or opened since the listing survives.
-- name: DeleteUnviewedItem :exec
DELETE FROM items
WHERE id = sqlc.arg(id) AND viewed_at <= CAST(sqlc.arg(cutoff) AS INTEGER) AND NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = items.id);
