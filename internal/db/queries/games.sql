-- name: InsertGameRelease :exec
INSERT INTO releases (item_id, platform, region, date, precision) VALUES (?, ?, ?, ?, ?);

-- name: UpsertPlatform :exec
INSERT INTO platforms (provider, id, name) VALUES (?, ?, ?)
ON CONFLICT (provider, id) DO UPDATE SET name = excluded.name;

-- name: AddItemPlatform :exec
INSERT INTO item_platforms (item_id, platform) VALUES (?, ?)
ON CONFLICT DO NOTHING;

-- name: DeleteItemPlatforms :exec
DELETE FROM item_platforms WHERE item_id = ?;
