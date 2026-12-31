package frontier_test

import (
	"math/rand"
	"testing"

	"github.com/codercollo/cicada/internal/frontier"
	"github.com/stretchr/testify/require"
)

func TestSelector_PickTier(t *testing.T) {
	sel := frontier.NewSelector(rand.New(rand.NewSource(42)))

	_, err := sel.PickTier(map[int16]int{})
	require.ErrorIs(t, err, frontier.ErrNoDueTier)

	counts := map[int16]int{}
	due := map[int16]int{1: 5, 2: 5, 3: 5}
	for i := 0; i < 10000; i++ {
		tier, err := sel.PickTier(due)
		require.NoError(t, err)
		counts[tier]++
	}

	// Expected ratio ~6:3:1 (60%, 30%, 10%).
	require.InDelta(t, 0.60, float64(counts[1])/10000, 0.03)
	require.InDelta(t, 0.30, float64(counts[2])/10000, 0.03)
	require.InDelta(t, 0.10, float64(counts[3])/10000, 0.03)
}
