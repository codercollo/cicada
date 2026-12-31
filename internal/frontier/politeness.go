package frontier

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type Assignment struct {
	ShopID int64
	Epoch  int64
}

type Ownership interface {
	Owned() <-chan []Assignment
}

type StaticOwnership struct {
	ch chan []Assignment
}

func NewStaticOwnership(assignments []Assignment) *StaticOwnership {
	ch := make(chan []Assignment, 1)
	cp := make([]Assignment, len(assignments))
	copy(cp, assignments)
	ch <- cp
	return &StaticOwnership{ch: ch}
}

func (s *StaticOwnership) Owned() <-chan []Assignment { return s.ch }

type SlotLease struct {
	ShopID     int64
	Epoch      int64
	Token      uuid.UUID
	MinDelayMS int32
}

type Politeness struct {
	LeaseDuration time.Duration
}

func NewPoliteness(lease time.Duration) *Politeness {
	if lease <= 0 {
		lease = 15 * time.Second
	}
	return &Politeness{LeaseDuration: lease}
}

func ParseRetryAfter(header string, now time.Time) (time.Time, bool) {
	if header == "" {
		return time.Time{}, false
	}
	if secs, err := strconv.Atoi(header); err == nil && secs > 0 {
		return now.Add(time.Duration(secs) * time.Second), true
	}
	if ts, err := time.Parse(time.RFC1123, header); err == nil && ts.After(now) {
		return ts, true
	}
	return time.Time{}, false
}

func WaitOrDone(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
