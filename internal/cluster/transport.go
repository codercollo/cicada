package cluster

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type PeerTransport interface {
	SendHeartbeat(ctx context.Context, peerNodeID string, term uint64, now time.Time) (uint64, string, error)
}

type InMemoryTransport struct {
	mu    sync.RWMutex
	peers map[string]*RaftNode
}

func NewInMemoryTransport() *InMemoryTransport {
	return &InMemoryTransport{peers: make(map[string]*RaftNode)}
}

func (t *InMemoryTransport) Register(nodeID string, node *RaftNode) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.peers[nodeID] = node
}

func (t *InMemoryTransport) SendHeartbeat(_ context.Context, peerNodeID string, term uint64, _ time.Time) (uint64, string, error) {
	t.mu.RLock()
	peer, ok := t.peers[peerNodeID]
	t.mu.RUnlock()
	if !ok {
		return 0, "", fmt.Errorf("unknown peer %s", peerNodeID)
	}
	leaderID, curTerm, _ := peer.State()
	if term > curTerm {
		peer.StepDown(term, leaderID)
		return term, leaderID, nil
	}
	return curTerm, leaderID, nil
}
