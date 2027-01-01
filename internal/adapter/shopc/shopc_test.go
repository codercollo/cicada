package shopc_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/codercollo/cicada/internal/adapter/shopc"
	"github.com/stretchr/testify/require"
)

func TestAdapter_ParseFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "product.html"))
	require.NoError(t, err)

	ad := shopc.New()
	obs, err := ad.Parse(context.Background(), "https://shopc.example/relay-c", body)
	require.NoError(t, err)
	require.Equal(t, "shopc", ad.Slug())
	require.Equal(t, "Cicada Relay Node C", obs.Name)
	require.NotNil(t, obs.PriceMinor)
	require.Equal(t, int64(1450000), *obs.PriceMinor)
	require.Equal(t, "KES", obs.Currency)
	require.True(t, obs.InStock)
}
