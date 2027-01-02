package worker_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/worker"
	"github.com/stretchr/testify/require"
)

type fakeMaintenanceStore struct {
	sessionCutoff time.Time
	outboxCutoff  time.Time
	sessionCalls  int
	outboxCalls   int
	sessionErr    error
	outboxErr     error
}

func (f *fakeMaintenanceStore) PruneExpiredSessions(_ context.Context, before time.Time) (int64, error) {
	f.sessionCalls++
	f.sessionCutoff = before
	return 3, f.sessionErr
}

func (f *fakeMaintenanceStore) PruneDeliveredOutbox(_ context.Context, before time.Time) (int64, error) {
	f.outboxCalls++
	f.outboxCutoff = before
	return 7, f.outboxErr
}

func TestNewMaintenanceTask_DefaultAndCustomHours(t *testing.T) {
	task, err := worker.NewMaintenanceTask(0)
	require.NoError(t, err)
	require.Equal(t, worker.TaskMaintenancePrune, task.Type())

	var payload worker.MaintenancePayload
	require.NoError(t, json.Unmarshal(task.Payload(), &payload))
	require.Equal(t, 168, payload.OlderThanHours)

	custom, err := worker.NewMaintenanceTask(72)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(custom.Payload(), &payload))
	require.Equal(t, 72, payload.OlderThanHours)
}

func TestHandleMaintenancePrune_SuccessAndErrors(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	store := &fakeMaintenanceStore{}
	handler := worker.HandleMaintenancePrune(store, func() time.Time { return now })

	task, err := worker.NewMaintenanceTask(48)
	require.NoError(t, err)

	require.NoError(t, handler(context.Background(), task))
	require.Equal(t, 1, store.sessionCalls)
	require.Equal(t, 1, store.outboxCalls)
	require.Equal(t, now.Add(-48*time.Hour), store.sessionCutoff)
	require.Equal(t, now.Add(-48*time.Hour), store.outboxCutoff)

	store.sessionErr = errors.New("db down")
	require.Error(t, handler(context.Background(), task))
	require.Equal(t, 1, store.outboxCalls)

	store.sessionErr = nil
	store.outboxErr = errors.New("outbox lock")
	require.Error(t, handler(context.Background(), task))
}
