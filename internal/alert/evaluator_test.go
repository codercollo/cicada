package alert_test

import (
	"testing"

	"github.com/codercollo/cicada/internal/alert"
	"github.com/stretchr/testify/require"
)

func TestEvaluate_EdgeTriggeredAndRearm(t *testing.T) {
	threshold := int64(10000)
	low := int64(8500)
	high := int64(12000)

	rule := alert.Rule{
		ID: 1, Kind: alert.KindPriceBelow, ThresholdMinor: &threshold,
		Currency: "USD", Enabled: true, Armed: true,
	}

	// First match fires and disarms.
	d1 := alert.Evaluate(rule, alert.ObservationSnapshot{PriceMinor: &low, Currency: "USD", InStock: true})
	require.True(t, d1.ShouldFire)
	require.False(t, d1.NextArmed)

	// Currency mismatch does not fire.
	dMismatch := alert.Evaluate(rule, alert.ObservationSnapshot{PriceMinor: &low, Currency: "KES", InStock: true})
	require.False(t, dMismatch.ShouldFire)

	// Price rises above threshold -> re-arms.
	rule.Armed = d1.NextArmed
	d2 := alert.Evaluate(rule, alert.ObservationSnapshot{PriceMinor: &high, Currency: "USD", InStock: true})
	require.False(t, d2.ShouldFire)
	require.True(t, d2.NextArmed)

	// Price drops again -> fires once more.
	rule.Armed = d2.NextArmed
	d3 := alert.Evaluate(rule, alert.ObservationSnapshot{PriceMinor: &low, Currency: "USD", InStock: true})
	require.True(t, d3.ShouldFire)
	require.False(t, d3.NextArmed)
}
