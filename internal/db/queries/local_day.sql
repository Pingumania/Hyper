-- name: SetUserTimeZone :exec
UPDATE users SET time_zone = ? WHERE id = ?;

-- name: SetAirTime :exec
UPDATE items SET air_zone = ?, air_clock = ? WHERE id = ?;

-- name: GetAirTime :one
SELECT air_zone, air_clock FROM items WHERE id = ?;
