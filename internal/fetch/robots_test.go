package fetch_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/fetch"
	"github.com/stretchr/testify/require"
)

func TestRobotsCache_CacheAnd5xxPause(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /private\nCrawl-delay: 5\n"))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	cache := fetch.NewRobotsCache(srv.Client(), "cicada-bot", time.Hour)
	ctx := context.Background()

	pol, err := cache.Policy(ctx, srv.URL)
	require.NoError(t, err)
	require.True(t, pol.AllowsPath("/products/1"))
	require.False(t, pol.AllowsPath("/private/secret"))
	require.Equal(t, 5*time.Second, pol.CrawlDelay)

	// Second call hits cache without another request.
	pol2, err := cache.Policy(ctx, srv.URL)
	require.NoError(t, err)
	require.Equal(t, int32(1), hits.Load())
	require.Equal(t, pol.CrawlDelay, pol2.CrawlDelay)

	// Expire cache and verify 5xx pauses the shop.
	expiredCache := fetch.NewRobotsCache(srv.Client(), "cicada-bot", time.Nanosecond)
	_, err = expiredCache.Policy(ctx, srv.URL)
	require.NoError(t, err)
	pol5xx, err := expiredCache.Policy(ctx, srv.URL)
	require.NoError(t, err)
	require.True(t, pol5xx.PauseShop)
	require.False(t, pol5xx.AllowsPath("/products/1"))
}

func TestRetryPolicy_RetryAfterAndBackoff(t *testing.T) {
	now := time.Now().UTC()
	policy := fetch.DefaultRetryPolicy()

	require.True(t, fetch.ShouldRetryStatus(http.StatusTooManyRequests))
	require.True(t, fetch.ShouldRetryStatus(http.StatusServiceUnavailable))
	require.False(t, fetch.ShouldRetryStatus(http.StatusNotFound))

	require.Equal(t, 12*time.Second, policy.Backoff(0, "12", now))
	require.Equal(t, 500*time.Millisecond, policy.Backoff(0, "", now))
	require.Equal(t, time.Second, policy.Backoff(1, "", now))
}

func TestIsBlockedIP(t *testing.T) {
	require.True(t, fetch.IsBlockedIP(netip.MustParseAddr("127.0.0.1")))
	require.True(t, fetch.IsBlockedIP(netip.MustParseAddr("10.0.0.5")))
	require.True(t, fetch.IsBlockedIP(netip.MustParseAddr("169.254.169.254")))
	require.False(t, fetch.IsBlockedIP(netip.MustParseAddr("93.184.216.34")))
}
