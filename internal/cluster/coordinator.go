package cluster

import (
	"fmt"
	"sync"
	"time"
)

type Coordinator struct {
	mu         sync.Mutex
	nodeID     string
	ring       *HashRing
	membership *Membership
	raft       *RaftNode
}

func NewCoordinator(nodeID string, ring *HashRing, membership *Membership, raft *RaftNode) *Coordinator {
	if ring == nil {
		ring = NewHashRing(128)
	}
	if membership == nil {
		membership = NewMembership()
	}
	if raft == nil {
		raft = NewRaftNode(nodeID, NewFSM())
	}
	return &Coordinator{
		nodeID:     nodeID,
		ring:       ring,
		membership: membership,
		raft:       raft,
	}
}

func (c *Coordinator) JoinNode(nodeID, rpcAddr, raftAddr string, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.membership.Upsert(nodeID, rpcAddr, raftAddr, now)
	c.ring.AddNode(nodeID)
}

func (c *Coordinator) EvictDeadNodes(now time.Time, suspectAfter, deadAfter time.Duration) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	dead := c.membership.Reap(now, suspectAfter, deadAfter)
	for _, id := range dead {
		c.ring.RemoveNode(id)
	}
	return dead
}

func (c *Coordinator) AssignShop(shopID int64, slug string, ttl time.Duration, now time.Time) (Lease, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.raft.IsLeader() {
		leader, _, _ := c.raft.State()
		return Lease{}, fmt.Errorf("not raft leader (current leader=%q)", leader)
	}

	key := fmt.Sprintf("shop:%d:%s", shopID, slug)
	replicas := c.ring.Replicas(key, 3)
	alive := make(map[string]bool)
	for _, m := range c.membership.AliveMembers() {
		alive[m.NodeID] = true
	}

	var candidate string
	for _, r := range replicas {
		if alive[r] {
			candidate = r
			break
		}
	}
	if candidate == "" {
		return Lease{}, fmt.Errorf("no alive owner for shop %d", shopID)
	}
	return c.raft.FSM().ClaimLease(shopID, slug, candidate, 0, ttl, now)
}
