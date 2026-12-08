-- name: DeleteItemRelations :exec
DELETE FROM item_relations WHERE item_id = ?;

-- name: InsertItemRelation :exec
INSERT INTO item_relations (item_id, position, relation, related_id) VALUES (?, ?, ?, ?);

-- name: ListItemRelations :many
SELECT relation, related_id FROM item_relations WHERE item_id = ? ORDER BY position;

-- name: GetItemSource :one
SELECT provider, synced_at FROM items WHERE id = ?;
