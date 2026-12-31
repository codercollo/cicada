-- name: CreateShop :one
INSERT INTO shops (
    hostname,
    adapter_key,
    currency,
    enabled,
    min_delay_ms
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: GetShop :one
SELECT * FROM shops
WHERE id = $1;

-- name: GetShopForShare :one
SELECT * FROM shops
WHERE id = $1
FOR SHARE;

-- name: ListEnabledShops :many
SELECT * FROM shops
WHERE enabled = true
ORDER BY id;

-- name: ClaimShopSlot :one
UPDATE shops
SET slot_token = $2,
    slot_started_at = now(),
    next_slot_at = now() + ($3 * interval '1 millisecond')
WHERE id = $1
  AND enabled = true
  AND next_slot_at <= now()
  AND assignment_epoch = $4
RETURNING *;

-- name: ReleaseShopSlot :exec
UPDATE shops
SET next_slot_at = GREATEST(COALESCE(slot_started_at, now()) + ($2 * interval '1 millisecond'), now()),
    slot_token = NULL
WHERE id = $1
  AND slot_token = $3;

-- name: BackoffShopSlot :exec
UPDATE shops
SET next_slot_at = GREATEST(next_slot_at, $2),
    slot_token = NULL
WHERE id = $1
  AND slot_token = $3;

-- name: SetShopParserBroken :exec
UPDATE shops
SET parser_broken = $2
WHERE id = $1;