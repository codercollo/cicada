package frontier_test

import (
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/frontier"
	"github.com/stretchr/testify/require"
)

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	ts, ok := frontier.ParseRetryAfter("12", now)
	require.True(t, ok)
	require.Equal(t, now.Add(12*time.Second), ts)

	_, ok = frontier.ParseRetryAfter("invalid", now)
	require.False(t, ok)
}
