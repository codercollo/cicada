package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type fakeTxQueries struct {
	shop     ShopRecord
	page     PageRecord
	attempts []InsertCrawlAttemptParams
	obs      []InsertPriceObservationParams
	outcomes []string
	broken   *bool
}

func (f *fakeTxQueries) GetShopForShare(context.Context, int64) (ShopRecord, error) {
	return f.shop, nil
}
func (f *fakeTxQueries) GetPageForUpdate(context.Context, int64) (PageRecord, error) {
	return f.page, nil
}
func (f *fakeTxQueries) InsertCrawlAttempt(_ context.Context, a InsertCrawlAttemptParams) (int64, error) {
	f.attempts = append(f.attempts, a)
	return int64(len(f.attempts)), nil
}
func (f *fakeTxQueries) InsertPriceObservation(_ context.Context, a InsertPriceObservationParams) (int64, error) {
	f.obs = append(f.obs, a)
	return int64(len(f.obs)), nil
}
func (f *fakeTxQueries) MarkPageUnchanged(_ context.Context, a MarkPageUnchangedParams) error {
	f.page.NextCheckAt = a.NextCheckAt
	return nil
}
func (f *fakeTxQueries) MarkPageChanged(_ context.Context, a MarkPageChangedParams) error {
	f.page.Name = &a.Name
	f.page.PriceMinor = a.PriceMinor
	f.page.Currency = &a.Currency
	f.page.InStock = &a.InStock
	f.page.ContentHash = a.ContentHash
	f.page.NextCheckAt = a.NextCheckAt
	return nil
}
func (f *fakeTxQueries) RecordSuspectHash(_ context.Context, a RecordSuspectHashParams) error {
	f.page.SuspectHash = a.SuspectHash
	f.page.NextCheckAt = a.NextCheckAt
	return nil
}
func (f *fakeTxQueries) RecordPageFailure(_ context.Context, a RecordPageFailureParams) error {
	f.page.FailCount++
	f.page.NextCheckAt = a.NextCheckAt
	return nil
}
func (f *fakeTxQueries) ListRecentParseOutcomes(context.Context, int64, int32) ([]string, error) {
	return f.outcomes, nil
}
func (f *fakeTxQueries) SetShopParserBroken(_ context.Context, _ int64, broken bool) error {
	f.broken = &broken
	return nil
}

func TestRecordObservationTx_FencingAndAppendOnly(t *testing.T) {
	token := uuid.New()
	staleToken := uuid.New()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	price := int64(1999)

	fq := &fakeTxQueries{
		shop: ShopRecord{ID: 1, AssignmentEpoch: 2, SlotToken: &token},
		page: PageRecord{ID: 10, ShopID: 1},
	}
	store := &PgStore{
		txFn: func(ctx context.Context, fn func(TxQueries) error) error { return fn(fq) },
	}

	_, err := store.RecordObservationTx(context.Background(), RecordObservationInput{
		ShopID: 1, PageID: 10, SlotToken: staleToken, AssignmentEpoch: 2, Now: now,
	})
	require.ErrorIs(t, err, ErrStaleOwner)
	require.Empty(t, fq.obs)

	res, err := store.RecordObservationTx(context.Background(), RecordObservationInput{
		ShopID: 1, PageID: 10, SlotToken: token, AssignmentEpoch: 2,
		Name: "Widget", PriceMinor: &price, Currency: "USD", InStock: true,
		NextNormalCheckAt: now.Add(30 * time.Minute), Now: now,
	})
	require.NoError(t, err)
	require.True(t, res.Changed)
	require.Len(t, fq.obs, 1)

	// Second identical fetch is unchanged and appends no observation.
	res2, err := store.RecordObservationTx(context.Background(), RecordObservationInput{
		ShopID: 1, PageID: 10, SlotToken: token, AssignmentEpoch: 2,
		Name: "Widget", PriceMinor: &price, Currency: "USD", InStock: true,
		NextNormalCheckAt: now.Add(30 * time.Minute), Now: now,
	})
	require.NoError(t, err)
	require.False(t, res2.Changed)
	require.Len(t, fq.obs, 1)

	// >50% drop is suspect first, then confirmed on second identical result.
	drop := int64(500)
	res3, err := store.RecordObservationTx(context.Background(), RecordObservationInput{
		ShopID: 1, PageID: 10, SlotToken: token, AssignmentEpoch: 2,
		Name: "Widget", PriceMinor: &drop, Currency: "USD", InStock: true,
		NextSuspectCheckAt: now.Add(5 * time.Minute), Now: now,
	})
	require.NoError(t, err)
	require.True(t, res3.Suspect)
	require.Len(t, fq.obs, 1)

	res4, err := store.RecordObservationTx(context.Background(), RecordObservationInput{
		ShopID: 1, PageID: 10, SlotToken: token, AssignmentEpoch: 2,
		Name: "Widget", PriceMinor: &drop, Currency: "USD", InStock: true,
		NextNormalCheckAt: now.Add(30 * time.Minute), Now: now,
	})
	require.NoError(t, err)
	require.True(t, res4.Changed)
	require.Len(t, fq.obs, 2)
	require.False(t, errors.Is(err, ErrStaleOwner))
}
