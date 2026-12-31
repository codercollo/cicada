-- name: CreateWatch :one
INSERT INTO watches (user_id, page_id)
VALUES ($1, $2)
ON CONFLICT (user_id, page_id) DO UPDATE SET page_id = EXCLUDED.page_id
RETURNING *;

-- name: ListWatchesByUser :many
SELECT w.*, p.url, p.name, p.price_minor, p.currency, p.in_stock, p.last_checked_at
FROM watches w
JOIN pages p ON p.id = w.page_id
WHERE w.user_id = $1 AND w.id > $2
ORDER BY w.id ASC
LIMIT $3;

-- name: DeleteWatch :exec
DELETE FROM watches
WHERE id = $1 AND user_id = $2;

-- name: CountWatchesByUser :one
SELECT count(*)::bigint FROM watches
WHERE user_id = $1;