-- name: UpsertLocalUser :exec
INSERT INTO users (username, password_hash, role)
VALUES (?, ?, ?)
ON CONFLICT (username) DO UPDATE SET password_hash = excluded.password_hash, role = excluded.role;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;

-- name: GetUserByOIDCSub :one
SELECT * FROM users WHERE oidc_sub = ?;

-- name: CreateOIDCUser :one
INSERT INTO users (oidc_sub, username, role) VALUES (?, ?, 'user') RETURNING *;

-- name: GetFirstAdmin :one
SELECT * FROM users WHERE role = 'admin' AND disabled = 0 ORDER BY id LIMIT 1;
