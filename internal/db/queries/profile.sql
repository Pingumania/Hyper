-- name: SetUsername :exec
UPDATE users SET username = ? WHERE id = ?;

-- name: SetUserPassword :exec
UPDATE users SET password_hash = ? WHERE id = ?;

-- name: DeleteOtherSessions :exec
DELETE FROM sessions WHERE user_id = ? AND token_hash != ?;

-- name: EndRecovery :exec
UPDATE sessions SET recovery = 0 WHERE token_hash = ?;

-- name: SetUserPicture :exec
INSERT INTO user_pictures (user_id, version, jpeg) VALUES (?, ?, ?)
ON CONFLICT (user_id) DO UPDATE SET version = excluded.version, jpeg = excluded.jpeg;

-- name: GetUserPictureVersion :one
SELECT version FROM user_pictures WHERE user_id = ?;

-- name: GetUserPicture :one
SELECT jpeg FROM user_pictures WHERE user_id = ?;

-- name: DeleteUserPicture :exec
DELETE FROM user_pictures WHERE user_id = ?;
