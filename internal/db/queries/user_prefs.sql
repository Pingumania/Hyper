-- name: SetUserRegion :exec
UPDATE users SET region = ? WHERE id = ?;
