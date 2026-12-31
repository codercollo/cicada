package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
)

const TaskAlertEmail = "task:alert_email"

type PayloadAlertEmail struct {
	EventID       int64  `json:"event_id"`
	AlertID       int64  `json:"alert_id"`
	ObservationID int64  `json:"observation_id"`
	Recipient     string `json:"recipient"`
	PageName      string `json:"page_name"`
	PageURL       string `json:"page_url"`
	Kind          string `json:"kind"`
	PriceMinor    int64  `json:"price_minor"`
	Currency      string `json:"currency"`
	InStock       bool   `json:"in_stock"`
}

func (p *RedisTaskProcessor) ProcessTaskAlertEmail(ctx context.Context, task *asynq.Task) error {
	var payload PayloadAlertEmail
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal alert email payload: %w", asynq.SkipRetry)
	}

	subject := fmt.Sprintf("Cicada alert: %s", payload.PageName)
	stockLabel := "out of stock"
	if payload.InStock {
		stockLabel = "in stock"
	}
	body := fmt.Sprintf(
		`<p>Alert <strong>%s</strong> triggered for <a href="%s">%s</a>.</p><p>Price: %d %s (%s)</p>`,
		payload.Kind,
		payload.PageURL,
		payload.PageName,
		payload.PriceMinor,
		payload.Currency,
		stockLabel,
	)

	if err := p.mailer.SendEmail(subject, body, []string{payload.Recipient}, nil, nil, nil); err != nil {
		if markErr := p.store.MarkOutboxFailed(ctx, payload.EventID); markErr != nil {
			log.Error().Err(markErr).Int64("event_id", payload.EventID).Msg("mark outbox failed error")
		}
		return fmt.Errorf("send alert email: %w", err)
	}

	if err := p.store.MarkOutboxSent(ctx, payload.EventID); err != nil {
		return fmt.Errorf("mark outbox sent: %w", err)
	}
	return nil
}
