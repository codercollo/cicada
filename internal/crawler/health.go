package crawler

import (
	"sync"
	"time"
)

type ShopHealth struct {
	ShopID            int64     `json:"shop_id"`
	Slug              string    `json:"slug"`
	ConsecutiveErrors int       `json:"consecutive_errors"`
	ParseFailures     int       `json:"parse_failures"`
	AlertsPaused      bool      `json:"alerts_paused"`
	LastError         string    `json:"last_error,omitempty"`
	LastCheckedAt     time.Time `json:"last_checked_at"`
	LagSeconds        int64     `json:"lag_seconds"`
}

type HealthTracker struct {
	mu    sync.RWMutex
	shops map[int64]ShopHealth
}

func NewHealthTracker() *HealthTracker {
	return &HealthTracker{shops: make(map[int64]ShopHealth)}
}

func (h *HealthTracker) RecordFetchOK(shopID int64, slug string, lagSeconds int64, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()

	cur := h.shops[shopID]
	cur.ShopID = shopID
	cur.Slug = slug
	cur.ConsecutiveErrors = 0
	cur.LastError = ""
	cur.LastCheckedAt = now.UTC()
	cur.LagSeconds = lagSeconds
	h.shops[shopID] = cur
}

func (h *HealthTracker) RecordFetchError(shopID int64, slug, errMsg string, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()

	cur := h.shops[shopID]
	cur.ShopID = shopID
	cur.Slug = slug
	cur.ConsecutiveErrors++
	cur.LastError = errMsg
	cur.LastCheckedAt = now.UTC()
	h.shops[shopID] = cur
}

func (h *HealthTracker) RecordParseFailure(shopID int64, slug, errMsg string, pauseThreshold int, now time.Time) ShopHealth {
	if pauseThreshold <= 0 {
		pauseThreshold = 3
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	cur := h.shops[shopID]
	cur.ShopID = shopID
	cur.Slug = slug
	cur.ParseFailures++
	cur.LastError = errMsg
	cur.LastCheckedAt = now.UTC()
	if cur.ParseFailures >= pauseThreshold {
		cur.AlertsPaused = true
	}
	h.shops[shopID] = cur
	return cur
}

func (h *HealthTracker) Snapshot() []ShopHealth {
	h.mu.RLock()
	defer h.mu.RUnlock()

	out := make([]ShopHealth, 0, len(h.shops))
	for _, v := range h.shops {
		out = append(out, v)
	}
	return out
}
