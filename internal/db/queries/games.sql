-- name: InsertGameRelease :exec
INSERT INTO releases (item_id, platform, region, date, precision) VALUES (?, ?, ?, ?, ?);
