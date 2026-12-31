package shopa_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codercollo/cicada/internal/adapter/shopa"
	"github.com/stretchr/testify/require"
)

func TestShopA_ParseProductAndNormalize(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "product.html"))
	require.NoError(t, err)

	a := shopa.New()
	prod, err := a.ParseProduct(raw)
	require.NoError(t, err)
	require.Equal(t, "Cicada Field Radio", prod.Name)
	require.NotNil(t, prod.PriceMinor)
	require.Equal(t, int64(12999), *prod.PriceMinor)
	require.Equal(t, "USD", prod.Currency)
	require.True(t, prod.InStock)

	norm, err := a.Normalize("https://shopa.example.com/p/radio?utm_source=email&ref=abc#top")
	require.NoError(t, err)
	require.Equal(t, "https://shopa.example.com/p/radio", norm)
}
