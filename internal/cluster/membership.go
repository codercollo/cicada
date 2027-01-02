package cluster

import (
	"sync"
	"time"
)

type NodeStatus string

const (
	StatusAlive   NodeStatus = "alive"
	StatusSuspect NodeStatus = "suspect"
	StatusDead    NodeStatus = "dead"
)

type Member struct {
	NodeID   string
	RPCAddr  string
	RaftAddr string
	Status   NodeStatus
	LastSeen time.Time
}

type Membership struct {
	mu      sync.RWMutex
	members map[string]Member
}

func NewMembership() *Membership {
	return &Membership{members: make(map[string]Member)}
}

func (m *Membership) Upsert(nodeID, rpcAddr, raftAddr string, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.members[nodeID] = Member{
		NodeID:   nodeID,
		RPCAddr:  rpcAddr,
		RaftAddr: raftAddr,
		Status:   StatusAlive,
		LastSeen: now.UTC(),
	}
}

func (m *Membership) MarkDead(nodeID string, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur, ok := m.members[nodeID]
	if !ok {
		return
	}
	cur.Status = StatusDead
	cur.LastSeen = now.UTC()
	m.members[nodeID] = cur
}

func (m *Membership) Reap(now time.Time, suspectAfter, deadAfter time.Duration) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var dead []string
	for id, cur := range m.members {
		if cur.Status == StatusDead {
			continue
		}
		age := now.Sub(cur.LastSeen)
		if age >= deadAfter {
			cur.Status = StatusDead
			m.members[id] = cur
			dead = append(dead, id)
		} else if age >= suspectAfter {
			cur.Status = StatusSuspect
			m.members[id] = cur
		}
	}
	return dead
}

func (m *Membership) AliveMembers() []Member {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Member, 0, len(m.members))
	for _, mem := range m.members {
		if mem.Status == StatusAlive {
			out = append(out, mem)
		}
	}
	return out
}
