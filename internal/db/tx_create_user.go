package db

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type CreateUserTxParams struct {
	Email          string
	HashedPassword string
	Role           string
	VerifySecret   string
	VerifyTTL      time.Duration
	AfterCreate    func(ctx context.Context, userID int64, email string, verifyID int64) error
}

type CreateUserTxResult struct {
	UserID   int64
	VerifyID int64
}

func HashSecret(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

func (s *PgStore) CreateUserTx(ctx context.Context, arg CreateUserTxParams) (CreateUserTxResult, error) {
	if arg.Role == "" {
		arg.Role = "user"
	}
	if arg.VerifyTTL <= 0 {
		arg.VerifyTTL = 15 * time.Minute
	}

	var out CreateUserTxResult
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return out, fmt.Errorf("begin create user tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, hashed_password, role)
		VALUES (lower($1), $2, $3::user_role)
		RETURNING id
	`, arg.Email, arg.HashedPassword, arg.Role).Scan(&out.UserID)
	if err != nil {
		return out, fmt.Errorf("insert user: %w", err)
	}

	expiresAt := time.Now().UTC().Add(arg.VerifyTTL)
	err = tx.QueryRow(ctx, `
		INSERT INTO verify_emails (user_id, secret_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id
	`, out.UserID, HashSecret(arg.VerifySecret), expiresAt).Scan(&out.VerifyID)
	if err != nil {
		return out, fmt.Errorf("insert verify email: %w", err)
	}

	if arg.AfterCreate != nil {
		if err := arg.AfterCreate(ctx, out.UserID, arg.Email, out.VerifyID); err != nil {
			return out, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return out, fmt.Errorf("commit create user tx: %w", err)
	}
	return out, nil
}
