-- name: InsertCrawlAttempt :one
INSERT INTO crawl_attempts (
    shop_id,
    page_id,
    http_status,
    outcome,
    duration_ms,
    error
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: InsertPriceObservation :one
INSERT INTO price_observations (
    page_id,
    name,
    price_minor,
    currency,
    in_stock,
    content_hash
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: ListRecentParseOutcomes :many
SELECT outcome FROM crawl_attempts
WHERE shop_id = $1
  AND outcome IN ('changed', 'unchanged', 'suspect', 'parse_error')
ORDER BY id DESC
LIMIT $2;