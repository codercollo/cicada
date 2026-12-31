-- name: CreateAlert :one
INSERT INTO alerts (watch_id, kind, threshold_minor, currency, enabled, armed)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateAlert :one
UPDATE alerts
SET threshold_minor = COALESCE($3, threshold_minor),
    currency = COALESCE($4, currency),
    enabled = COALESCE($5, enabled),
    armed = COALESCE($6, armed)
WHERE id = $1
  AND EXISTS (
      SELECT 1 FROM watches w
      WHERE w.id = alerts.watch_id AND w.user_id = $2
  )
RETURNING *;

-- name: DeleteAlert :exec
DELETE FROM alerts
WHERE id = $1
  AND EXISTS (
      SELECT 1 FROM watches w
      WHERE w.id = alerts.watch_id AND w.user_id = $2
  );

-- name: ListAlertEventsByUser :many
SELECT ae.*
FROM alert_events ae
JOIN alerts a ON a.id = ae.alert_id
JOIN watches w ON w.id = a.watch_id
WHERE w.user_id = $1 AND ae.id > $2
ORDER BY ae.id DESC
LIMIT $3;

-- name: ClaimPendingOutboxEvents :many
SELECT * FROM alert_events
WHERE status = 'pending'
ORDER BY created_at ASC, id ASC
FOR UPDATE SKIP LOCKED
LIMIT $1;

-- name: MarkOutboxQueued :exec
UPDATE alert_events
SET status = 'queued', queued_at = now()
WHERE id = $1 AND status = 'pending';

-- name: MarkOutboxSent :exec
UPDATE alert_events
SET status = 'sent', sent_at = now()
WHERE id = $1 AND status <> 'sent';

-- name: MarkOutboxFailed :exec
UPDATE alert_events
SET status = 'failed'
WHERE id = $1 AND status <> 'sent';