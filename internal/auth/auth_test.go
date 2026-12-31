package auth_test

import (
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/auth"
	"github.com/stretchr/testify/require"
)

func TestPasswordAndTokenMaker(t *testing.T) {
	hashed, err := auth.HashPassword("s3cr3t-pass")
	require.NoError(t, err)
	require.NoError(t, auth.CheckPassword("s3cr3t-pass", hashed))
	require.Error(t, auth.CheckPassword("wrong", hashed))

	maker, err := auth.NewTokenMaker("0123456789abcdef0123456789abcdef")
	require.NoError(t, err)

	tok, payload, err := maker.CreateToken(42, "user", 15*time.Minute)
	require.NoError(t, err)
	require.Equal(t, int64(42), payload.UserID)

	verified, err := maker.VerifyToken(tok)
	require.NoError(t, err)
	require.Equal(t, payload.ID, verified.ID)

	expired, _, err := maker.CreateToken(42, "user", -time.Minute)
	require.NoError(t, err)
	_, err = maker.VerifyToken(expired)
	require.ErrorIs(t, err, auth.ErrExpiredToken)
}
