package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

var ErrStaleOwner = errors.New("stale shop ownership fence")

type InsertCrawlAttemptParams struct {
	ShopID     int64
	PageID     *int64
	HTTPStatus *int32
	Outcome    string
	DurationMS int32
	Error      *string
}

type InsertPriceObservationParams struct {
	PageID      int64
	Name        string
	PriceMinor  *int64
	Currency    string
	InStock     bool
	ContentHash []byte
}

type MarkPageUnchangedParams struct {
	ID           int64
	NextCheckAt  time.Time
	ETag         *string
	LastModified *string
}

type MarkPageChangedParams struct {
	ID           int64
	Name         string
	PriceMinor   *int64
	Currency     string
	InStock      bool
	ContentHash  []byte
	ETag         *string
	LastModified *string
	NextCheckAt  time.Time
}

type RecordSuspectHashParams struct {
	ID          int64
	SuspectHash []byte
	NextCheckAt time.Time
}

type RecordPageFailureParams struct {
	ID            int64
	GoneThreshold int32
	NextCheckAt   time.Time
}

type RecordObservationInput struct {
	ShopID          int64
	PageID          int64
	SlotToken       uuid.UUID
	AssignmentEpoch int64
	HTTPStatus      *int32
	DurationMS      int32
	FetchError      string
	ParseFailed     bool

	Name         string
	PriceMinor   *int64
	Currency     string
	InStock      bool
	ETag         *string
	LastModified *string

	NextNormalCheckAt  time.Time
	NextSuspectCheckAt time.Time
	NextRetryCheckAt   time.Time
	Now                time.Time
}

type RecordObservationResult struct {
	Outcome       string
	ObservationID int64
	Changed       bool
	Suspect       bool
}

func ComputeContentHash(name string, priceMinor *int64, currency string, inStock bool) []byte {
	h := sha256.New()
	_, _ = h.Write([]byte(name))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(currency))
	_, _ = h.Write([]byte{0})
	if inStock {
		_, _ = h.Write([]byte{1})
	} else {
		_, _ = h.Write([]byte{0})
	}
	if priceMinor == nil {
		_, _ = h.Write([]byte{0})
	} else {
		_, _ = h.Write([]byte{1})
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], uint64(*priceMinor))
		_, _ = h.Write(buf[:])
	}
	return h.Sum(nil)
}

func (s *PgStore) RecordObservationTx(ctx context.Context, in RecordObservationInput) (RecordObservationResult, error) {
	var res RecordObservationResult
	err := s.txFn(ctx, func(q TxQueries) error {
		shop, err := q.GetShopForShare(ctx, in.ShopID)
		if err != nil {
			return fmt.Errorf("lock shop %d: %w", in.ShopID, err)
		}
		if shop.AssignmentEpoch != in.AssignmentEpoch || shop.SlotToken == nil || *shop.SlotToken != in.SlotToken {
			return ErrStaleOwner
		}

		page, err := q.GetPageForUpdate(ctx, in.PageID)
		if err != nil {
			return fmt.Errorf("lock page %d: %w", in.PageID, err)
		}

		if in.FetchError != "" || in.ParseFailed {
			outcome := "fetch_error"
			if in.ParseFailed {
				outcome = "parse_error"
			}
			errMsg := in.FetchError
			if errMsg == "" {
				errMsg = "parse failed"
			}
			if _, err := q.InsertCrawlAttempt(ctx, InsertCrawlAttemptParams{
				ShopID:     in.ShopID,
				PageID:     &in.PageID,
				HTTPStatus: in.HTTPStatus,
				Outcome:    outcome,
				DurationMS: in.DurationMS,
				Error:      &errMsg,
			}); err != nil {
				return err
			}
			goneThreshold := int32(0)
			if in.HTTPStatus != nil && (*in.HTTPStatus == 404 || *in.HTTPStatus == 410) {
				goneThreshold = 3
			}
			if err := q.RecordPageFailure(ctx, RecordPageFailureParams{
				ID:            in.PageID,
				GoneThreshold: goneThreshold,
				NextCheckAt:   in.NextRetryCheckAt,
			}); err != nil {
				return err
			}
			res.Outcome = outcome
			return maybeUpdateParserHealth(ctx, q, in.ShopID)
		}

		hash := ComputeContentHash(in.Name, in.PriceMinor, in.Currency, in.InStock)

		if len(page.ContentHash) > 0 && bytes.Equal(page.ContentHash, hash) {
			if _, err := q.InsertCrawlAttempt(ctx, InsertCrawlAttemptParams{
				ShopID:     in.ShopID,
				PageID:     &in.PageID,
				HTTPStatus: in.HTTPStatus,
				Outcome:    "unchanged",
				DurationMS: in.DurationMS,
			}); err != nil {
				return err
			}
			if err := q.MarkPageUnchanged(ctx, MarkPageUnchangedParams{
				ID:           in.PageID,
				NextCheckAt:  in.NextNormalCheckAt,
				ETag:         in.ETag,
				LastModified: in.LastModified,
			}); err != nil {
				return err
			}
			res.Outcome = "unchanged"
			return maybeUpdateParserHealth(ctx, q, in.ShopID)
		}

		if isSuspectMove(page, in.PriceMinor, in.Currency, hash) {
			if _, err := q.InsertCrawlAttempt(ctx, InsertCrawlAttemptParams{
				ShopID:     in.ShopID,
				PageID:     &in.PageID,
				HTTPStatus: in.HTTPStatus,
				Outcome:    "suspect",
				DurationMS: in.DurationMS,
			}); err != nil {
				return err
			}
			if err := q.RecordSuspectHash(ctx, RecordSuspectHashParams{
				ID:          in.PageID,
				SuspectHash: hash,
				NextCheckAt: in.NextSuspectCheckAt,
			}); err != nil {
				return err
			}
			res.Outcome = "suspect"
			res.Suspect = true
			return maybeUpdateParserHealth(ctx, q, in.ShopID)
		}

		obsID, err := q.InsertPriceObservation(ctx, InsertPriceObservationParams{
			PageID:      in.PageID,
			Name:        in.Name,
			PriceMinor:  in.PriceMinor,
			Currency:    in.Currency,
			InStock:     in.InStock,
			ContentHash: hash,
		})
		if err != nil {
			return err
		}
		if _, err := q.InsertCrawlAttempt(ctx, InsertCrawlAttemptParams{
			ShopID:     in.ShopID,
			PageID:     &in.PageID,
			HTTPStatus: in.HTTPStatus,
			Outcome:    "changed",
			DurationMS: in.DurationMS,
		}); err != nil {
			return err
		}
		if err := q.MarkPageChanged(ctx, MarkPageChangedParams{
			ID:           in.PageID,
			Name:         in.Name,
			PriceMinor:   in.PriceMinor,
			Currency:     in.Currency,
			InStock:      in.InStock,
			ContentHash:  hash,
			ETag:         in.ETag,
			LastModified: in.LastModified,
			NextCheckAt:  in.NextNormalCheckAt,
		}); err != nil {
			return err
		}

		res.Outcome = "changed"
		res.ObservationID = obsID
		res.Changed = true
		if evaluator, ok := q.(interface {
			EvaluateAlerts(context.Context, int64, int64, *int64, string, bool) error
		}); ok {
			if err := evaluator.EvaluateAlerts(ctx, in.PageID, obsID, in.PriceMinor, in.Currency, in.InStock); err != nil {
				return err
			}
		}
		return maybeUpdateParserHealth(ctx, q, in.ShopID)
	})
	return res, err
}

func isSuspectMove(page PageRecord, newPrice *int64, newCurrency string, hash []byte) bool {
	if len(page.ContentHash) == 0 {
		return false
	}
	if len(page.SuspectHash) > 0 && bytes.Equal(page.SuspectHash, hash) {
		return false
	}
	if page.Currency != nil && *page.Currency != "" && *page.Currency != newCurrency {
		return true
	}
	if page.PriceMinor != nil && newPrice != nil && *page.PriceMinor > 0 {
		prev := float64(*page.PriceMinor)
		curr := float64(*newPrice)
		if math.Abs(curr-prev)/prev > 0.50 {
			return true
		}
	}
	return false
}

func maybeUpdateParserHealth(ctx context.Context, q TxQueries, shopID int64) error {
	outcomes, err := q.ListRecentParseOutcomes(ctx, shopID, 50)
	if err != nil || len(outcomes) < 10 {
		return err
	}
	var failures int
	for _, o := range outcomes {
		if o == "parse_error" {
			failures++
		}
	}
	broken := float64(failures)/float64(len(outcomes)) > 0.30
	return q.SetShopParserBroken(ctx, shopID, broken)
}
