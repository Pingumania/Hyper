-- name: ListUsers :many
SELECT id, username, role, disabled, COUNT(*) OVER () AS total
FROM users
ORDER BY username
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: UpdateUserAccess :one
-- Matches no row when the change would leave no enabled admin.
UPDATE users SET role = sqlc.arg(role), disabled = sqlc.arg(disabled)
WHERE users.id = sqlc.arg(id)
    AND ((CAST(sqlc.arg(role) AS TEXT) = 'admin' AND CAST(sqlc.arg(disabled) AS INTEGER) = 0)
        OR EXISTS (SELECT 1 FROM users o WHERE o.id != sqlc.arg(id) AND o.role = 'admin' AND o.disabled = 0))
RETURNING *;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = ?;

-- name: DeleteUser :execrows
-- Library, Collections, sessions and login links go with the user by ON DELETE CASCADE; the Feed token is a users column.
-- Matches no row when it would delete the last enabled admin.
DELETE FROM users
WHERE users.id = sqlc.arg(id)
    AND (users.role != 'admin' OR users.disabled != 0
        OR EXISTS (SELECT 1 FROM users o WHERE o.id != sqlc.arg(id) AND o.role = 'admin' AND o.disabled = 0));
