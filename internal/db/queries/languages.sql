-- name: SetUserLanguage :exec
UPDATE users SET lang = ? WHERE id = ?;

-- Language overrides of enabled users; with the instance Language these are the Languages in use.
-- name: ListUserLanguages :many
SELECT DISTINCT lang FROM users WHERE lang IS NOT NULL AND disabled = 0 ORDER BY lang;

-- name: DeleteTextsNotIn :exec
DELETE FROM item_texts WHERE lang NOT IN (sqlc.slice(langs));
