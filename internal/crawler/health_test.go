package crawler_test

import (
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/crawler"
	"github.com/stretchr/testify/require"
)

func TestHealthTracker_ParserBreakagePausesAlerts(t *testing.T) {
	tracker := crawler.NewHealthTracker()
	now := time.Now().UTC()

	h1 := tracker.RecordParseFailure(1, "shopa", "missing price", 3, now)
	require.False(t, h1.AlertsPaused)

	tracker.RecordParseFailure(1, "shopa", "missing price", 3, now)
	h3 := tracker.RecordParseFailure(1, "shopa", "missing price", 3, now)
	require.True(t, h3.AlertsPaused)

	tracker.RecordFetchOK(1, "shopa", 12, now)
	snap := tracker.Snapshot()
	require.Len(t, snap, 1)
	require.Equal(t, 0, snap[0].ConsecutiveErrors)
	require.True(t, snap[0].AlertsPaused)
	require.Equal(t, int64(12), snap[0].LagSeconds)
}
