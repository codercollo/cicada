package crawler

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/codercollo/cicada/internal/adapter"
	"github.com/codercollo/cicada/internal/db"
	"github.com/codercollo/cicada/internal/fetch"
	"github.com/codercollo/cicada/internal/frontier"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type PageQueue interface {
	DueCounts(ctx context.Context, shopID int64, now time.Time) (map[int16]int, error)
	PickNextDuePage(ctx context.Context, shopID int64, tier int16, now time.Time) (db.PageRecord, error)
}

type Config struct {
	LeaseDuration      time.Duration
	PollInterval       time.Duration
	Tier1Interval      time.Duration
	Tier2Interval      time.Duration
	Tier3Interval      time.Duration
	SuspectRetryDelay  time.Duration
	BaseFailureBackoff time.Duration
}

type Runner struct {
	store      db.Store
	queue      PageQueue
	fetcher    fetch.Fetcher
	registry   *adapter.Registry
	selector   *frontier.Selector
	politeness *frontier.Politeness
	cfg        Config
	log        zerolog.Logger

	mu      sync.Mutex
	cancels map[int64]context.CancelFunc
	wg      sync.WaitGroup
}

func NewRunner(
	store db.Store,
	queue PageQueue,
	fetcher fetch.Fetcher,
	registry *adapter.Registry,
	selector *frontier.Selector,
	cfg Config,
	log zerolog.Logger,
) *Runner {
	if cfg.LeaseDuration <= 0 {
		cfg.LeaseDuration = 15 * time.Second
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = time.Second
	}
	if cfg.Tier1Interval <= 0 {
		cfg.Tier1Interval = 30 * time.Minute
	}
	if cfg.Tier2Interval <= 0 {
		cfg.Tier2Interval = 2 * time.Hour
	}
	if cfg.Tier3Interval <= 0 {
		cfg.Tier3Interval = 12 * time.Hour
	}
	if cfg.SuspectRetryDelay <= 0 {
		cfg.SuspectRetryDelay = 5 * time.Minute
	}
	if cfg.BaseFailureBackoff <= 0 {
		cfg.BaseFailureBackoff = time.Minute
	}
	return &Runner{
		store:      store,
		queue:      queue,
		fetcher:    fetcher,
		registry:   registry,
		selector:   selector,
		politeness: frontier.NewPoliteness(cfg.LeaseDuration),
		cfg:        cfg,
		log:        log,
		cancels:    make(map[int64]context.CancelFunc),
	}
}

func (r *Runner) Run(ctx context.Context, ownership frontier.Ownership) error {
	defer r.stopAll()
	for {
		select {
		case <-ctx.Done():
			r.stopAll()
			r.wg.Wait()
			return ctx.Err()
		case assignments, ok := <-ownership.Owned():
			if !ok {
				r.stopAll()
				r.wg.Wait()
				return nil
			}
			r.syncOwners(ctx, assignments)
		}
	}
}

func (r *Runner) syncOwners(parent context.Context, assignments []frontier.Assignment) {
	desired := make(map[int64]frontier.Assignment, len(assignments))
	for _, a := range assignments {
		desired[a.ShopID] = a
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for shopID, cancel := range r.cancels {
		if _, ok := desired[shopID]; !ok {
			cancel()
			delete(r.cancels, shopID)
		}
	}

	for shopID, a := range desired {
		if oldCancel, exists := r.cancels[shopID]; exists {
			oldCancel()
		}
		shopCtx, cancel := context.WithCancel(parent)
		r.cancels[shopID] = cancel
		r.wg.Add(1)
		go func(assignment frontier.Assignment) {
			defer r.wg.Done()
			r.shopLoop(shopCtx, assignment)
		}(a)
	}
}

func (r *Runner) stopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, cancel := range r.cancels {
		cancel()
		delete(r.cancels, id)
	}
}

func (r *Runner) shopLoop(ctx context.Context, assignment frontier.Assignment) {
	leaseMS := int32(r.cfg.LeaseDuration / time.Millisecond)
	for {
		if ctx.Err() != nil {
			return
		}

		token := uuid.New()
		shop, err := r.store.ClaimShopSlot(ctx, assignment.ShopID, token, leaseMS, assignment.Epoch)
		if err != nil {
			if err := frontier.WaitOrDone(ctx, r.cfg.PollInterval); err != nil {
				return
			}
			continue
		}

		delayMS := shop.MinDelayMS
		if err := r.step(ctx, shop, token, assignment.Epoch); err != nil {
			r.log.Warn().Err(err).Int64("shop_id", shop.ID).Msg("crawl step failed")
		}
		if relErr := r.store.ReleaseShopSlot(ctx, shop.ID, delayMS, token); relErr != nil {
			r.log.Warn().Err(relErr).Int64("shop_id", shop.ID).Msg("release shop slot failed")
		}
	}
}

func (r *Runner) step(ctx context.Context, shop db.ShopRecord, token uuid.UUID, epoch int64) error {
	now := time.Now().UTC()
	due, err := r.queue.DueCounts(ctx, shop.ID, now)
	if err != nil {
		return fmt.Errorf("due counts: %w", err)
	}
	tier, err := r.selector.PickTier(due)
	if err != nil {
		if errors.Is(err, frontier.ErrNoDueTier) {
			return nil
		}
		return err
	}

	page, err := r.queue.PickNextDuePage(ctx, shop.ID, tier, now)
	if err != nil {
		return fmt.Errorf("pick page: %w", err)
	}

	adp, err := r.registry.Get(shop.AdapterKey)
	if err != nil {
		return err
	}

	start := time.Now()
	req := fetch.Request{URL: page.URL}
	if page.ETag != nil {
		req.ETag = *page.ETag
	}
	if page.LastModified != nil {
		req.LastModified = *page.LastModified
	}

	resp, fetchErr := r.fetcher.Fetch(ctx, req)
	elapsedMS := int32(time.Since(start) / time.Millisecond)

	var statusPtr *int32
	if resp.StatusCode > 0 {
		s := int32(resp.StatusCode)
		statusPtr = &s
	}

	if fetchErr != nil {
		if resp.StatusCode == 429 || resp.StatusCode == 503 {
			if retryAt, ok := frontier.ParseRetryAfter(resp.RetryAfter, now); ok {
				_ = r.store.BackoffShopSlot(ctx, shop.ID, retryAt, token)
			} else {
				backoff := r.cfg.BaseFailureBackoff * time.Duration(1<<minInt(int(page.FailCount), 4))
				_ = r.store.BackoffShopSlot(ctx, shop.ID, now.Add(backoff), token)
			}
		}
		_, err := r.store.RecordObservationTx(ctx, db.RecordObservationInput{
			ShopID:           shop.ID,
			PageID:           page.ID,
			SlotToken:        token,
			AssignmentEpoch:  epoch,
			HTTPStatus:       statusPtr,
			DurationMS:       elapsedMS,
			FetchError:       fetchErr.Error(),
			NextRetryCheckAt: r.failureNextCheck(now, page.FailCount),
			Now:              now,
		})
		return err
	}

	prod, parseErr := adp.ParseProduct(resp.Body)
	curr := prod.Currency
	if curr == "" {
		curr = shop.Currency
	}

	var etagPtr, lmPtr *string
	if resp.ETag != "" {
		v := resp.ETag
		etagPtr = &v
	}
	if resp.LastModified != "" {
		v := resp.LastModified
		lmPtr = &v
	}

	_, err = r.store.RecordObservationTx(ctx, db.RecordObservationInput{
		ShopID:             shop.ID,
		PageID:             page.ID,
		SlotToken:          token,
		AssignmentEpoch:    epoch,
		HTTPStatus:         statusPtr,
		DurationMS:         elapsedMS,
		ParseFailed:        parseErr != nil,
		Name:               prod.Name,
		PriceMinor:         prod.PriceMinor,
		Currency:           curr,
		InStock:            prod.InStock,
		ETag:               etagPtr,
		LastModified:       lmPtr,
		NextNormalCheckAt:  now.Add(r.intervalForTier(page.Tier)),
		NextSuspectCheckAt: now.Add(r.cfg.SuspectRetryDelay),
		NextRetryCheckAt:   r.failureNextCheck(now, page.FailCount),
		Now:                now,
	})
	return err
}

func (r *Runner) intervalForTier(tier int16) time.Duration {
	switch tier {
	case frontier.TierHot:
		return r.cfg.Tier1Interval
	case frontier.TierCold:
		return r.cfg.Tier3Interval
	default:
		return r.cfg.Tier2Interval
	}
}

func (r *Runner) failureNextCheck(now time.Time, failCount int32) time.Duration {
	schedule := []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute}
	idx := int(failCount)
	if idx >= len(schedule) {
		idx = len(schedule) - 1
	}
	return now.Add(schedule[idx])
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
