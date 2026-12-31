package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
)

type OutboxRelay struct {
	store       OutboxStore
	distributor TaskDistributor
	batchSize   int32
	interval    time.Duration
}

func NewOutboxRelay(store OutboxStore, distributor TaskDistributor, batchSize int32, interval time.Duration) *OutboxRelay {
	if batchSize <= 0 {
		batchSize = 50
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	return &OutboxRelay{
		store:       store,
		distributor: distributor,
		batchSize:   batchSize,
		interval:    interval,
	}
}

func (r *OutboxRelay) Run(ctx context.Context) error {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		if err := r.FlushOnce(ctx); err != nil && ctx.Err() == nil {
			log.Error().Err(err).Msg("outbox relay flush failed")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (r *OutboxRelay) FlushOnce(ctx context.Context) error {
	events, err := r.store.ClaimPendingOutboxEvents(ctx, r.batchSize)
	if err != nil {
		return fmt.Errorf("claim pending outbox events: %w", err)
	}
	for _, ev := range events {
		payload := PayloadAlertEmail{
			EventID:       ev.ID,
			AlertID:       ev.AlertID,
			ObservationID: ev.ObservationID,
			Recipient:     ev.RecipientEmail,
			PageName:      ev.PageName,
			PageURL:       ev.PageURL,
			Kind:          ev.AlertKind,
			PriceMinor:    ev.PriceMinor,
			Currency:      ev.Currency,
			InStock:       ev.InStock,
		}
		err := r.distributor.DistributeTaskAlertEmail(
			ctx,
			payload,
			asynq.MaxRetry(5),
			asynq.Queue(QueueCritical),
		)
		if err != nil {
			_ = r.store.MarkOutboxFailed(ctx, ev.ID)
			return fmt.Errorf("distribute outbox event %d: %w", ev.ID, err)
		}
		if err := r.store.MarkOutboxQueued(ctx, ev.ID); err != nil {
			return fmt.Errorf("mark outbox event %d queued: %w", ev.ID, err)
		}
	}
	return nil
}
