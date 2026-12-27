-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at, recovery) VALUES (?, ?, ?, ?);

-- name: GetSessionUser :one
SELECT sqlc.embed(users), sessions.recovery
FROM sessions JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = ? AND sessions.expires_at > ? AND users.disabled = 0;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = ?;
