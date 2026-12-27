-- An Item is kept while it is tracked, in a Discover list, or related to such an Item; the rest are leftovers.
-- name: GetMaintenance :one
SELECT
    (SELECT COUNT(DISTINCT item_id) FROM library_items) AS tracked,
    CAST(COALESCE((SELECT MAX(i.synced_at) FROM items i WHERE EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = i.id)), 0) AS INTEGER) AS synced_at,
    (SELECT COUNT(*) FROM items i WHERE i.depth = 'full' AND i.removed_at IS NULL AND i.next_sync_at <= CAST(sqlc.arg(now) AS INTEGER)
        AND EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = i.id)) AS library_due,
    CAST(EXISTS (SELECT 1 FROM discover_entries WHERE expires_at = 0) AS INTEGER) AS discover_due,
    CAST((SELECT COALESCE(SUM(bytes), 0) FROM images) AS INTEGER) AS image_bytes,
    (SELECT COUNT(*) FROM items i
        WHERE NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = i.id)
            AND NOT EXISTS (SELECT 1 FROM discover_entries d WHERE d.item_id = i.id)
            AND NOT EXISTS (SELECT 1 FROM item_relations r WHERE r.related_id = i.id
                AND (EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = r.item_id) OR EXISTS (SELECT 1 FROM discover_entries d WHERE d.item_id = r.item_id)))) AS leftovers,
    CAST(EXISTS (SELECT 1 FROM items i WHERE i.viewed_at = 0 AND NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = i.id)) AS INTEGER) AS leftovers_due;

-- name: SyncLibraryNow :exec
UPDATE items SET next_sync_at = CAST(sqlc.arg(now) AS INTEGER)
WHERE depth = 'full' AND removed_at IS NULL AND EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = items.id);

-- An expired list keeps its entries until the worker has replaced them.
-- name: ExpireDiscoverLists :exec
UPDATE discover_entries SET expires_at = 0;

-- A view at 0 makes the worker purge a leftover as unviewed; opening or listing it before then saves it.
-- name: ExpireLeftoverItems :exec
UPDATE items SET viewed_at = 0
WHERE NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = items.id)
    AND NOT EXISTS (SELECT 1 FROM discover_entries d WHERE d.item_id = items.id)
    AND NOT EXISTS (SELECT 1 FROM item_relations r WHERE r.related_id = items.id
        AND (EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = r.item_id) OR EXISTS (SELECT 1 FROM discover_entries d WHERE d.item_id = r.item_id)));

-- name: ListImagePaths :many
SELECT path FROM images;
