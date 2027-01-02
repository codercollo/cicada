package telemetry

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
)

type Metrics struct {
	CrawlAttemptsTotal atomic.Uint64
	CrawlErrorsTotal   atomic.Uint64
	ParseBreakageTotal atomic.Uint64
	ObservationsStored atomic.Uint64
	AlertsFiredTotal   atomic.Uint64

	mu        sync.Mutex
	shopPause map[string]int
}

func NewMetrics() *Metrics {
	return &Metrics{shopPause: make(map[string]int)}
}

func (m *Metrics) SetShopAlertsPaused(slug string, paused bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if paused {
		m.shopPause[slug] = 1
	} else {
		m.shopPause[slug] = 0
	}
}

func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w,
			"# TYPE cicada_crawl_attempts_total counter\ncicada_crawl_attempts_total %d\n"+
				"# TYPE cicada_crawl_errors_total counter\ncicada_crawl_errors_total %d\n"+
				"# TYPE cicada_parse_breakage_total counter\ncicada_parse_breakage_total %d\n"+
				"# TYPE cicada_observations_stored_total counter\ncicada_observations_stored_total %d\n"+
				"# TYPE cicada_alerts_fired_total counter\ncicada_alerts_fired_total %d\n",
			m.CrawlAttemptsTotal.Load(),
			m.CrawlErrorsTotal.Load(),
			m.ParseBreakageTotal.Load(),
			m.ObservationsStored.Load(),
			m.AlertsFiredTotal.Load(),
		)
		m.mu.Lock()
		defer m.mu.Unlock()
		for slug, val := range m.shopPause {
			_, _ = fmt.Fprintf(w, "cicada_shop_alerts_paused{shop=%q} %d\n", slug, val)
		}
	})
}
