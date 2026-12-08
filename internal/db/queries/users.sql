-- name: UpsertLocalUser :exec
INSERT INTO users (username, password_hash, role)
VALUES (?, ?, ?)
ON CONFLICT (username) DO UPDATE SET password_hash = excluded.password_hash, role = excluded.role;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;
