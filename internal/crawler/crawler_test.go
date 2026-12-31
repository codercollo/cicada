package crawler_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/adapter"
	"github.com/codercollo/cicada/internal/adapter/shopa"
	"github.com/codercollo/cicada/internal/crawler"
	"github.com/codercollo/cicada/internal/db"
	"github.com/codercollo/cicada/internal/fetch"
	"github.com/codercollo/cicada/internal/frontier"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	mu          sync.Mutex
	shop        db.ShopRecord
	inFlight    atomic.Int32
	maxInFlight atomic.Int32
	lastClaim   time.Time
	minGap      time.Duration
	recorded    int
}

func (m *memStore) ClaimShopSlot(_ context.Context, shopID int64, token uuid.UUID, _ int32, epoch int64) (db.ShopRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if !m.lastClaim.IsZero() {
		gap := now.Sub(m.lastClaim)
		if m.minGap == 0 || gap < m.minGap {
			m.minGap = gap
		}
	}
	m.lastClaim = now
	cur := m.inFlight.Add(1)
	if cur > m.maxInFlight.Load() {
		m.maxInFlight.Store(cur)
	}
	t := token
	m.shop.ID = shopID
	m.shop.AssignmentEpoch = epoch
	m.shop.SlotToken = &t
	return m.shop, nil
}

func (m *memStore) ReleaseShopSlot(_ context.Context, _ int64, delayMS int32, _ uuid.UUID) error {
	m.inFlight.Add(-1)
	time.Sleep(time.Duration(delayMS) * time.Millisecond)
	return nil
}

func (m *memStore) BackoffShopSlot(context.Context, int64, time.Time, uuid.UUID) error { return nil }

func (m *memStore) RecordObservationTx(_ context.Context, in db.RecordObservationInput) (db.RecordObservationResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.shop.SlotToken == nil || *m.shop.SlotToken != in.SlotToken {
		return db.RecordObservationResult{}, db.ErrStaleOwner
	}
	m.recorded++
	return db.RecordObservationResult{Outcome: "changed", Changed: true}, nil
}

type memQueue struct {
	page db.PageRecord
}

func (q *memQueue) DueCounts(context.Context, int64, time.Time) (map[int16]int, error) {
	return map[int16]int{1: 1}, nil
}

func (q *memQueue) PickNextDuePage(context.Context, int64, int16, time.Time) (db.PageRecord, error) {
	return q.page, nil
}

type fakeFetcher struct {
	body []byte
}

func (f *fakeFetcher) Fetch(context.Context, fetch.Request) (fetch.Response, error) {
	time.Sleep(15 * time.Millisecond)
	return fetch.Response{StatusCode: 200, Body: f.body}, nil
}

func TestRunner_PolitenessAndSingleInFlight(t *testing.T) {
	store := &memStore{
		shop: db.ShopRecord{ID: 1, Hostname: shopa.Hostname, AdapterKey: "shopa", Currency: "USD", Enabled: true, MinDelayMS: 40},
	}
	queue := &memQueue{
		page: db.PageRecord{ID: 100, ShopID: 1, URL: "https://shopa.example.com/p/1", Tier: 1},
	}
	reg := adapter.NewRegistry()
	require.NoError(t, reg.Register(shopa.New()))
	sel := frontier.NewSelector(nil)

	runner := crawler.NewRunner(
		store,
		queue,
		&fakeFetcher{body: []byte(`<h1 class="product-title">Radio</h1><span data-price-minor="1000" data-currency="USD" data-in-stock="true"></span>`)},
		reg,
		sel,
		crawler.Config{PollInterval: 5 * time.Millisecond},
		zerolog.Nop(),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	ownership := frontier.NewStaticOwnership([]frontier.Assignment{{ShopID: 1, Epoch: 1}})
	_ = runner.Run(ctx, ownership)

	require.LessOrEqual(t, store.maxInFlight.Load(), int32(1))
	require.GreaterOrEqual(t, store.recorded, 2)
}
