-- name: GetItemImageSources :one
SELECT cover, details FROM items WHERE id = ?;

-- name: TouchImage :execrows
UPDATE images SET last_used_at = ? WHERE path = ?;

-- name: UpsertImage :exec
INSERT INTO images (path, item_id, url, blurhash, blur, bytes, last_used_at) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (path) DO UPDATE SET blurhash = excluded.blurhash, blur = excluded.blur, bytes = excluded.bytes, last_used_at = excluded.last_used_at;

-- name: GetImageBlurhash :one
SELECT blurhash FROM images WHERE path = ?;

-- name: GetImageBlur :one
SELECT blur FROM images WHERE path = ?;

-- name: SetImageBlur :exec
UPDATE images SET blur = ? WHERE path = ?;

-- name: TotalImageBytes :one
SELECT CAST(COALESCE(SUM(bytes), 0) AS INTEGER) FROM images;

-- Images of tracked Items are pinned while they are the Item's current cover.
-- name: ListUnpinnedImages :many
SELECT im.path, im.bytes FROM images im JOIN items i ON i.id = im.item_id
WHERE im.url <> i.cover OR NOT EXISTS (SELECT 1 FROM library_items l WHERE l.item_id = im.item_id)
ORDER BY im.last_used_at, im.path;

-- name: ListItemImagePaths :many
SELECT path FROM images WHERE item_id = ?;

-- name: DeleteImage :exec
DELETE FROM images WHERE path = ?;
