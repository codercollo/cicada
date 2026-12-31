-- name: CreateSession :one
INSERT INTO sessions (
    id, user_id, refresh_token_hash, user_agent, client_ip, expires_at
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetSession :one
SELECT * FROM sessions
WHERE id = $1;

-- name: BlockSession :exec
UPDATE sessions
SET is_blocked = true
WHERE id = $1 AND user_id = $2;