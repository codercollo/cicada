package cluster

import (
	"fmt"
	"sync"
	"time"
)

type Lease struct {
	ShopID      int64
	Slug        string
	OwnerNodeID string
	Epoch       uint64
	ExpiresAt   time.Time
}

type FSM struct {
	mu       sync.RWMutex
	term     uint64
	leaderID string
	leases   map[int64]Lease
}

func NewFSM() *FSM {
	return &FSM{leases: make(map[int64]Lease)}
}

func (f *FSM) SetLeader(term uint64, leaderID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if term >= f.term {
		f.term = term
		f.leaderID = leaderID
	}
}

func (f *FSM) Leader() (string, uint64) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.leaderID, f.term
}

func (f *FSM) ClaimLease(shopID int64, slug, candidate string, expectedEpoch uint64, ttl time.Duration, now time.Time) (Lease, error) {
	if candidate == "" {
		return Lease{}, fmt.Errorf("candidate node id required")
	}
	if ttl <= 0 {
		ttl = 30 * time.Second
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	cur, exists := f.leases[shopID]
	if exists && now.Before(cur.ExpiresAt) && cur.OwnerNodeID != candidate {
		return Lease{}, fmt.Errorf("shop %d leased by %s at epoch %d", shopID, cur.OwnerNodeID, cur.Epoch)
	}
	if exists && expectedEpoch != 0 && cur.Epoch != expectedEpoch {
		return Lease{}, fmt.Errorf("stale epoch %d for shop %d (current %d)", expectedEpoch, shopID, cur.Epoch)
	}

	nextEpoch := cur.Epoch + 1
	lease := Lease{
		ShopID:      shopID,
		Slug:        slug,
		OwnerNodeID: candidate,
		Epoch:       nextEpoch,
		ExpiresAt:   now.UTC().Add(ttl),
	}
	f.leases[shopID] = lease
	return lease, nil
}

func (f *FSM) ValidateFencing(shopID int64, ownerNodeID string, epoch uint64, now time.Time) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	cur, ok := f.leases[shopID]
	if !ok {
		return false
	}
	return cur.OwnerNodeID == ownerNodeID && cur.Epoch == epoch && now.Before(cur.ExpiresAt)
}

func (f *FSM) Leases() []Lease {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]Lease, 0, len(f.leases))
	for _, l := range f.leases {
		out = append(out, l)
	}
	return out
}
