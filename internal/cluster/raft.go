package cluster

import (
	"sync"
	"time"
)

type RaftNode struct {
	mu       sync.RWMutex
	nodeID   string
	leaderID string
	term     uint64
	isLeader bool
	fsm      *FSM
}

func NewRaftNode(nodeID string, fsm *FSM) *RaftNode {
	if fsm == nil {
		fsm = NewFSM()
	}
	return &RaftNode{
		nodeID: nodeID,
		fsm:    fsm,
	}
}

func (r *RaftNode) Campaign() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.term++
	r.leaderID = r.nodeID
	r.isLeader = true
	r.fsm.SetLeader(r.term, r.nodeID)
	return r.term
}

func (r *RaftNode) StepDown(term uint64, leaderID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if term >= r.term {
		r.term = term
		r.leaderID = leaderID
		r.isLeader = leaderID == r.nodeID
		r.fsm.SetLeader(term, leaderID)
	}
}

func (r *RaftNode) IsLeader() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.isLeader
}

func (r *RaftNode) State() (leaderID string, term uint64, isLeader bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.leaderID, r.term, r.isLeader
}

func (r *RaftNode) ApplyLeaseClaim(shopID int64, slug, candidate string, expectedEpoch uint64, ttl, now time.Duration) (Lease, error) {
	return r.fsm.ClaimLease(shopID, slug, candidate, expectedEpoch, ttl, time.Unix(0, int64(now)))
}

func (r *RaftNode) FSM() *FSM {
	return r.fsm
}
