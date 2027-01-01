package shopb_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/codercollo/cicada/internal/adapter/shopb"
	"github.com/stretchr/testify/require"
)

func TestAdapter_ParseFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "product.html"))
	require.NoError(t, err)

	ad := shopb.New()
	obs, err := ad.Parse(context.Background(), "https://shopb.example/sensor-b", body)
	require.NoError(t, err)
	require.Equal(t, "shopb", ad.Slug())
	require.Equal(t, "Cicada Field Sensor B", obs.Name)
	require.NotNil(t, obs.PriceMinor)
	require.Equal(t, int64(12900), *obs.PriceMinor)
	require.Equal(t, "USD", obs.Currency)
	require.False(t, obs.InStock)
}
