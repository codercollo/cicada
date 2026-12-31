package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueLow      = "low"
)

type TaskDistributor interface {
	DistributeTaskVerifyEmail(ctx context.Context, payload PayloadVerifyEmail, opts ...asynq.Option) error
	DistributeTaskAlertEmail(ctx context.Context, payload PayloadAlertEmail, opts ...asynq.Option) error
}

type RedisTaskDistributor struct {
	client *asynq.Client
}

func NewRedisTaskDistributor(redisOpt asynq.RedisClientOpt) *RedisTaskDistributor {
	return &RedisTaskDistributor{
		client: asynq.NewClient(redisOpt),
	}
}

func (d *RedisTaskDistributor) Close() error {
	return d.client.Close()
}

func (d *RedisTaskDistributor) DistributeTaskVerifyEmail(
	ctx context.Context,
	payload PayloadVerifyEmail,
	opts ...asynq.Option,
) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal verify email payload: %w", err)
	}
	task := asynq.NewTask(TaskVerifyEmail, raw, opts...)
	info, err := d.client.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("enqueue verify email task: %w", err)
	}
	_ = info
	return nil
}

func (d *RedisTaskDistributor) DistributeTaskAlertEmail(
	ctx context.Context,
	payload PayloadAlertEmail,
	opts ...asynq.Option,
) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal alert email payload: %w", err)
	}
	task := asynq.NewTask(TaskAlertEmail, raw, opts...)
	info, err := d.client.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("enqueue alert email task: %w", err)
	}
	_ = info
	return nil
}
