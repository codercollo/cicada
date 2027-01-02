package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

const TaskMaintenancePrune = "task:maintenance_prune"

type MaintenancePayload struct {
	OlderThanHours int `json:"older_than_hours"`
}

type MaintenanceStore interface {
	PruneExpiredSessions(ctx context.Context, before time.Time) (int64, error)
	PruneDeliveredOutbox(ctx context.Context, before time.Time) (int64, error)
}

func NewMaintenanceTask(olderThanHours int) (*asynq.Task, error) {
	if olderThanHours <= 0 {
		olderThanHours = 168
	}
	payload, err := json.Marshal(MaintenancePayload{OlderThanHours: olderThanHours})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TaskMaintenancePrune, payload), nil
}

func HandleMaintenancePrune(store MaintenanceStore, nowFunc func() time.Time) asynq.HandlerFunc {
	if nowFunc == nil {
		nowFunc = func() time.Time { return time.Now().UTC() }
	}
	return func(ctx context.Context, task *asynq.Task) error {
		var payload MaintenancePayload
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return fmt.Errorf("unmarshal maintenance payload: %w", err)
		}
		hours := payload.OlderThanHours
		if hours <= 0 {
			hours = 168
		}
		cutoff := nowFunc().Add(-time.Duration(hours) * time.Hour)
		if _, err := store.PruneExpiredSessions(ctx, cutoff); err != nil {
			return fmt.Errorf("prune expired sessions: %w", err)
		}
		if _, err := store.PruneDeliveredOutbox(ctx, cutoff); err != nil {
			return fmt.Errorf("prune delivered outbox: %w", err)
		}
		return nil
	}
}
