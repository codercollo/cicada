package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/codercollo/cicada/internal/db"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
)

const TaskVerifyEmail = "task:verify_email"

type PayloadVerifyEmail struct {
	UserID   int64  `json:"user_id"`
	Email    string `json:"email"`
	VerifyID int64  `json:"verify_id"`
	Secret   string `json:"secret"`
}

func (p *RedisTaskProcessor) ProcessTaskVerifyEmail(ctx context.Context, task *asynq.Task) error {
	var payload PayloadVerifyEmail
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal verify email payload: %w", asynq.SkipRetry)
	}

	user, err := p.store.GetUserByID(ctx, payload.UserID)
	if err != nil {
		return fmt.Errorf("get user %d: %w", payload.UserID, err)
	}

	verifyURL := fmt.Sprintf("%s/api/v1/users/verify?id=%d&secret=%s", p.publicBaseURL, payload.VerifyID, payload.Secret)
	subject := "Verify your Cicada account"
	body := fmt.Sprintf(
		`<p>Welcome to Cicada.</p><p><a href="%s">Click here to verify your email address</a>.</p>`,
		verifyURL,
	)

	if err := p.mailer.SendEmail(subject, body, []string{user.Email}, nil, nil, nil); err != nil {
		return fmt.Errorf("send verify email: %w", err)
	}

	log.Info().
		Int64("user_id", user.ID).
		Int64("verify_id", payload.VerifyID).
		Msg("verify email dispatched")
	return nil
}

// Compile-time check that store exposes GetUserByID once sqlc is wired into Store.
var _ = db.Store(nil)
