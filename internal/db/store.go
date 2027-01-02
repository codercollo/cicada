package db

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShopRecord struct {
	ID              int64
	Hostname        string
	AdapterKey      string
	Currency        string
	Enabled         bool
	MinDelayMS      int32
	ParserBroken    bool
	AssignmentEpoch int64
	SlotToken       *uuid.UUID
	SlotStartedAt   *time.Time
	NextSlotAt      time.Time
}

type PageRecord struct {
	ID           int64
	ShopID       int64
	URL          string
	Kind         string
	Status       string
	ParentID     *int64
	Depth        int16
	Tier         int16
	Name         *string
	PriceMinor   *int64
	Currency     *string
	InStock      *bool
	ContentHash  []byte
	SuspectHash  []byte
	ETag         *string
	LastModified *string
	FailCount    int32
	NextCheckAt  time.Time
}

type TxQueries interface {
	GetShopForShare(ctx context.Context, id int64) (ShopRecord, error)
	GetPageForUpdate(ctx context.Context, id int64) (PageRecord, error)
	InsertCrawlAttempt(ctx context.Context, arg InsertCrawlAttemptParams) (int64, error)
	InsertPriceObservation(ctx context.Context, arg InsertPriceObservationParams) (int64, error)
	MarkPageUnchanged(ctx context.Context, arg MarkPageUnchangedParams) error
	MarkPageChanged(ctx context.Context, arg MarkPageChangedParams) error
	RecordSuspectHash(ctx context.Context, arg RecordSuspectHashParams) error
	RecordPageFailure(ctx context.Context, arg RecordPageFailureParams) error
	ListRecentParseOutcomes(ctx context.Context, shopID int64, limit int32) ([]string, error)
	SetShopParserBroken(ctx context.Context, shopID int64, broken bool) error
}

type Store interface {
	ClaimShopSlot(ctx context.Context, shopID int64, token uuid.UUID, leaseMS int32, epoch int64) (ShopRecord, error)
	ReleaseShopSlot(ctx context.Context, shopID int64, delayMS int32, token uuid.UUID) error
	BackoffShopSlot(ctx context.Context, shopID int64, nextSlotAt time.Time, token uuid.UUID) error
	RecordObservationTx(ctx context.Context, input RecordObservationInput) (RecordObservationResult, error)
}

type PgStore struct {
	pool    *pgxpool.Pool
	txFn    func(ctx context.Context, fn func(TxQueries) error) error
	queries TxQueries
}

func NewStore(pool *pgxpool.Pool) *PgStore {
	return &PgStore{
		pool: pool,
		txFn: func(ctx context.Context, fn func(TxQueries) error) error {
			tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				return err
			}
			defer func() { _ = tx.Rollback(ctx) }()

			q := newPgTxQueries(tx)
			if err := fn(q); err != nil {
				return err
			}
			return tx.Commit(ctx)
		},
	}
}

func (s *PgStore) ClaimShopSlot(ctx context.Context, shopID int64, token uuid.UUID, leaseMS int32, epoch int64) (ShopRecord, error) {
	var rec ShopRecord
	err := s.pool.QueryRow(ctx, `
		UPDATE shops
		SET slot_token = $2,
		    slot_started_at = now(),
		    next_slot_at = now() + ($3 * interval '1 millisecond')
		WHERE id = $1
		  AND enabled = true
		  AND next_slot_at <= now()
		  AND assignment_epoch = $4
		RETURNING id, hostname, adapter_key, currency, enabled, min_delay_ms,
		          parser_broken, assignment_epoch, slot_token, slot_started_at, next_slot_at
	`, shopID, token, leaseMS, epoch).Scan(
		&rec.ID, &rec.Hostname, &rec.AdapterKey, &rec.Currency, &rec.Enabled,
		&rec.MinDelayMS, &rec.ParserBroken, &rec.AssignmentEpoch, &rec.SlotToken,
		&rec.SlotStartedAt, &rec.NextSlotAt,
	)
	if err != nil {
		return ShopRecord{}, fmt.Errorf("claim shop slot %d: %w", shopID, err)
	}
	return rec, nil
}

func (s *PgStore) ReleaseShopSlot(ctx context.Context, shopID int64, delayMS int32, token uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE shops
		SET next_slot_at = GREATEST(COALESCE(slot_started_at, now()) + ($2 * interval '1 millisecond'), now()),
		    slot_token = NULL
		WHERE id = $1 AND slot_token = $3
	`, shopID, delayMS, token)
	if err != nil {
		return fmt.Errorf("release shop slot %d: %w", shopID, err)
	}
	return nil
}

func (s *PgStore) BackoffShopSlot(ctx context.Context, shopID int64, nextSlotAt time.Time, token uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE shops
		SET next_slot_at = GREATEST(next_slot_at, $2),
		    slot_token = NULL
		WHERE id = $1 AND slot_token = $3
	`, shopID, nextSlotAt, token)
	if err != nil {
		return fmt.Errorf("backoff shop slot %d: %w", shopID, err)
	}
	return nil
}

type pgTxQueries struct {
	tx pgx.Tx
}

func newPgTxQueries(tx pgx.Tx) TxQueries { return &pgTxQueries{tx: tx} }

func (q *pgTxQueries) EvaluateAlerts(ctx context.Context, pageID, observationID int64, priceMinor *int64, currency string, inStock bool) error {
	rows, err := q.tx.Query(ctx, `
		SELECT a.id, a.kind::text, a.threshold_minor, TRIM(COALESCE(a.currency, '')), a.enabled, a.armed
		FROM alerts a
		JOIN watches w ON w.id = a.watch_id
		WHERE w.page_id = $1
		FOR UPDATE OF a
	`, pageID)
	if err != nil {
		return err
	}
	defer rows.Close()

	type rule struct {
		id             int64
		kind           string
		thresholdMinor *int64
		currency       string
		enabled        bool
		armed          bool
	}
	var rules []rule
	for rows.Next() {
		var r rule
		if err := rows.Scan(&r.id, &r.kind, &r.thresholdMinor, &r.currency, &r.enabled, &r.armed); err != nil {
			return err
		}
		rules = append(rules, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, r := range rules {
		matched := false
		if r.enabled {
			switch r.kind {
			case "price_below":
				matched = r.thresholdMinor != nil && priceMinor != nil && r.currency != "" && r.currency == currency && *priceMinor < *r.thresholdMinor
			case "back_in_stock":
				matched = inStock
			}
		}
		if matched && r.armed {
			if _, err := q.tx.Exec(ctx, `
				INSERT INTO alert_events (alert_id, observation_id, status)
				VALUES ($1, $2, 'pending')
				ON CONFLICT (alert_id, observation_id) DO NOTHING
			`, r.id, observationID); err != nil {
				return err
			}
			_, err = q.tx.Exec(ctx, `UPDATE alerts SET armed = false WHERE id = $1`, r.id)
			if err != nil {
				return err
			}
		} else if !matched && r.enabled && !r.armed {
			if _, err := q.tx.Exec(ctx, `UPDATE alerts SET armed = true WHERE id = $1`, r.id); err != nil {
				return err
			}
		}
	}
	return nil
}

func (q *pgTxQueries) GetShopForShare(ctx context.Context, id int64) (ShopRecord, error) {
	var rec ShopRecord
	err := q.tx.QueryRow(ctx, `
		SELECT id, hostname, adapter_key, currency, enabled, min_delay_ms,
		       parser_broken, assignment_epoch, slot_token, slot_started_at, next_slot_at
		FROM shops WHERE id = $1 FOR SHARE
	`, id).Scan(
		&rec.ID, &rec.Hostname, &rec.AdapterKey, &rec.Currency, &rec.Enabled,
		&rec.MinDelayMS, &rec.ParserBroken, &rec.AssignmentEpoch, &rec.SlotToken,
		&rec.SlotStartedAt, &rec.NextSlotAt,
	)
	return rec, err
}

func (q *pgTxQueries) GetPageForUpdate(ctx context.Context, id int64) (PageRecord, error) {
	var rec PageRecord
	err := q.tx.QueryRow(ctx, `
		SELECT id, shop_id, url, kind::text, status::text, parent_id, depth, tier,
		       name, price_minor, currency, in_stock, content_hash, suspect_hash,
		       etag, last_modified, fail_count, next_check_at
		FROM pages WHERE id = $1 FOR UPDATE
	`, id).Scan(
		&rec.ID, &rec.ShopID, &rec.URL, &rec.Kind, &rec.Status, &rec.ParentID,
		&rec.Depth, &rec.Tier, &rec.Name, &rec.PriceMinor, &rec.Currency,
		&rec.InStock, &rec.ContentHash, &rec.SuspectHash, &rec.ETag,
		&rec.LastModified, &rec.FailCount, &rec.NextCheckAt,
	)
	return rec, err
}

func (q *pgTxQueries) InsertCrawlAttempt(ctx context.Context, arg InsertCrawlAttemptParams) (int64, error) {
	var id int64
	err := q.tx.QueryRow(ctx, `
		INSERT INTO crawl_attempts (shop_id, page_id, http_status, outcome, duration_ms, error)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, arg.ShopID, arg.PageID, arg.HTTPStatus, arg.Outcome, arg.DurationMS, arg.Error).Scan(&id)
	return id, err
}

func (q *pgTxQueries) InsertPriceObservation(ctx context.Context, arg InsertPriceObservationParams) (int64, error) {
	var id int64
	err := q.tx.QueryRow(ctx, `
		INSERT INTO price_observations (page_id, name, price_minor, currency, in_stock, content_hash)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, arg.PageID, arg.Name, arg.PriceMinor, arg.Currency, arg.InStock, arg.ContentHash).Scan(&id)
	return id, err
}

func (q *pgTxQueries) MarkPageUnchanged(ctx context.Context, arg MarkPageUnchangedParams) error {
	_, err := q.tx.Exec(ctx, `
		UPDATE pages
		SET last_checked_at = now(), next_check_at = $2, fail_count = 0,
		    suspect_hash = NULL, etag = COALESCE($3, etag), last_modified = COALESCE($4, last_modified)
		WHERE id = $1
	`, arg.ID, arg.NextCheckAt, arg.ETag, arg.LastModified)
	return err
}

func (q *pgTxQueries) MarkPageChanged(ctx context.Context, arg MarkPageChangedParams) error {
	_, err := q.tx.Exec(ctx, `
		UPDATE pages
		SET name = $2, price_minor = $3, currency = $4, in_stock = $5, content_hash = $6,
		    suspect_hash = NULL, etag = COALESCE($7, etag), last_modified = COALESCE($8, last_modified),
		    fail_count = 0, last_checked_at = now(), last_changed_at = now(), next_check_at = $9
		WHERE id = $1
	`, arg.ID, arg.Name, arg.PriceMinor, arg.Currency, arg.InStock, arg.ContentHash,
		arg.ETag, arg.LastModified, arg.NextCheckAt)
	return err
}

func (q *pgTxQueries) RecordSuspectHash(ctx context.Context, arg RecordSuspectHashParams) error {
	_, err := q.tx.Exec(ctx, `
		UPDATE pages SET suspect_hash = $2, last_checked_at = now(), next_check_at = $3 WHERE id = $1
	`, arg.ID, arg.SuspectHash, arg.NextCheckAt)
	return err
}

func (q *pgTxQueries) RecordPageFailure(ctx context.Context, arg RecordPageFailureParams) error {
	_, err := q.tx.Exec(ctx, `
		UPDATE pages
		SET fail_count = fail_count + 1,
		    status = CASE WHEN fail_count + 1 >= $2 THEN 'gone'::page_status ELSE status END,
		    last_checked_at = now(), next_check_at = $3
		WHERE id = $1
	`, arg.ID, arg.GoneThreshold, arg.NextCheckAt)
	return err
}

func (q *pgTxQueries) ListRecentParseOutcomes(ctx context.Context, shopID int64, limit int32) ([]string, error) {
	rows, err := q.tx.Query(ctx, `
		SELECT outcome FROM crawl_attempts
		WHERE shop_id = $1 AND outcome IN ('changed', 'unchanged', 'suspect', 'parse_error')
		ORDER BY id DESC LIMIT $2
	`, shopID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var o string
		if err := rows.Scan(&o); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (q *pgTxQueries) SetShopParserBroken(ctx context.Context, shopID int64, broken bool) error {
	_, err := q.tx.Exec(ctx, `UPDATE shops SET parser_broken = $2 WHERE id = $1`, shopID, broken)
	return err
}
