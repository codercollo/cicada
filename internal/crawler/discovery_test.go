package crawler_test

import (
	"strings"
	"testing"

	"github.com/codercollo/cicada/internal/crawler"
	"github.com/stretchr/testify/require"
)

func TestNormalizeDiscoveredURL(t *testing.T) {
	allowed := map[string]bool{"shopa.example": true}

	u, err := crawler.NormalizeDiscoveredURL("https://shopa.example/cat/1", "../item/42#top", allowed)
	require.NoError(t, err)
	require.Equal(t, "https://shopa.example/item/42", u)

	_, err = crawler.NormalizeDiscoveredURL("https://shopa.example/cat/1", "http://shopa.example/item/42", allowed)
	require.Error(t, err)

	_, err = crawler.NormalizeDiscoveredURL("https://shopa.example/cat/1", "https://evil.example/item/42", allowed)
	require.Error(t, err)

	longPath := "https://shopa.example/" + strings.Repeat("a", crawler.MaxURLBytes)
	_, err = crawler.NormalizeDiscoveredURL("https://shopa.example/", longPath, allowed)
	require.Error(t, err)
}

func TestDiscoveryBudget_DepthAndDailyCap(t *testing.T) {
	b := crawler.NewDiscoveryBudget()
	b.MaxNewPerDay = 2

	require.True(t, b.Allow("2027-01-02", 0))
	require.True(t, b.Allow("2027-01-02", crawler.MaxCategoryDepth))
	require.False(t, b.Allow("2027-01-02", crawler.MaxCategoryDepth+1))
	require.False(t, b.Allow("2027-01-02", 1))
	require.True(t, b.Allow("2027-01-03", 1))
}
