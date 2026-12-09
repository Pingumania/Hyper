-- name: InsertGameRelease :exec
INSERT INTO releases (item_id, platform, region, date, precision) VALUES (?, ?, ?, ?, ?);

-- name: UpsertPlatform :exec
INSERT INTO platforms (provider, id, name) VALUES (?, ?, ?)
ON CONFLICT (provider, id) DO UPDATE SET name = excluded.name;
