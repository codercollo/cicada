package worker

import (
	"context"
	"fmt"

	"github.com/codercollo/cicada/internal/mail"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
)

type OutboxEvent struct {
	ID             int64
	AlertID        int64
	ObservationID  int64
	RecipientEmail string
	PageName       string
	PageURL        string
	AlertKind      string
	PriceMinor     int64
	Currency       string
	InStock        bool
}

type WorkerStore interface {
	GetUserByID(ctx context.Context, id int64) (UserRecord, error)
	MarkOutboxSent(ctx context.Context, eventID int64) error
	MarkOutboxFailed(ctx context.Context, eventID int64) error
}

type OutboxStore interface {
	ClaimPendingOutboxEvents(ctx context.Context, limit int32) ([]OutboxEvent, error)
	MarkOutboxQueued(ctx context.Context, eventID int64) error
	MarkOutboxFailed(ctx context.Context, eventID int64) error
}

type UserRecord struct {
	ID    int64
	Email string
}

type RedisTaskProcessor struct {
	server        *asynq.Server
	store         WorkerStore
	mailer        mail.Sender
	publicBaseURL string
}

func NewRedisTaskProcessor(
	redisOpt asynq.RedisClientOpt,
	store WorkerStore,
	mailer mail.Sender,
	publicBaseURL string,
) *RedisTaskProcessor {
	server := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Queues: map[string]int{
				QueueCritical: 6,
				QueueDefault:  3,
				QueueLow:      1,
			},
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
				log.Error().
					Err(err).
					Str("type", task.Type()).
					Bytes("payload", task.Payload()).
					Msg("asynq task failed")
			}),
		},
	)
	return &RedisTaskProcessor{
		server:        server,
		store:         store,
		mailer:        mailer,
		publicBaseURL: publicBaseURL,
	}
}

func (p *RedisTaskProcessor) Start() error {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskVerifyEmail, p.ProcessTaskVerifyEmail)
	mux.HandleFunc(TaskAlertEmail, p.ProcessTaskAlertEmail)
	if err := p.server.Start(mux); err != nil {
		return fmt.Errorf("start asynq processor: %w", err)
	}
	return nil
}

func (p *RedisTaskProcessor) Shutdown() {
	p.server.Shutdown()
}
