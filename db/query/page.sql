-- name: UpsertPage :one
INSERT INTO pages (
    shop_id,
    url,
    kind,
    parent_id,
    depth,
    tier,
    currency
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (url) DO NOTHING
RETURNING *;

-- name: GetPageForUpdate :one
SELECT * FROM pages
WHERE id = $1
FOR UPDATE;

-- name: PickNextDuePage :one
SELECT * FROM pages
WHERE shop_id = $1
  AND tier = $2
  AND status = 'active'
  AND next_check_at <= now()
ORDER BY next_check_at ASC, id ASC
LIMIT 1;

-- name: MarkPageUnchanged :exec
UPDATE pages
SET last_checked_at = now(),
    next_check_at = $2,
    fail_count = 0,
    suspect_hash = NULL,
    etag = COALESCE($3, etag),
    last_modified = COALESCE($4, last_modified)
WHERE id = $1;

-- name: MarkPageChanged :exec
UPDATE pages
SET name = $2,
    price_minor = $3,
    currency = $4,
    in_stock = $5,
    content_hash = $6,
    suspect_hash = NULL,
    etag = COALESCE($7, etag),
    last_modified = COALESCE($8, last_modified),
    fail_count = 0,
    last_checked_at = now(),
    last_changed_at = now(),
    next_check_at = $9
WHERE id = $1;

-- name: RecordSuspectHash :exec
UPDATE pages
SET suspect_hash = $2,
    last_checked_at = now(),
    next_check_at = $3
WHERE id = $1;

-- name: RecordPageFailure :exec
UPDATE pages
SET fail_count = fail_count + 1,
    status = CASE WHEN fail_count + 1 >= $2 THEN 'gone'::page_status ELSE status END,
    last_checked_at = now(),
    next_check_at = $3
WHERE id = $1;