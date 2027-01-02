package cluster

import (
	"fmt"
	"hash/fnv"
	"sort"
	"sync"
)

type vnode struct {
	hash   uint32
	nodeID string
}

type HashRing struct {
	mu       sync.RWMutex
	replicas int
	nodes    map[string]bool
	ring     []vnode
}

func NewHashRing(replicas int) *HashRing {
	if replicas <= 0 {
		replicas = 128
	}
	return &HashRing{
		replicas: replicas,
		nodes:    make(map[string]bool),
	}
}

func hashKey(key string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return h.Sum32()
}

func (r *HashRing) AddNode(nodeID string) {
	if nodeID == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.nodes[nodeID] {
		return
	}
	r.nodes[nodeID] = true
	for i := 0; i < r.replicas; i++ {
		h := hashKey(fmt.Sprintf("%s#%d", nodeID, i))
		r.ring = append(r.ring, vnode{hash: h, nodeID: nodeID})
	}
	sort.Slice(r.ring, func(i, j int) bool {
		if r.ring[i].hash == r.ring[j].hash {
			return r.ring[i].nodeID < r.ring[j].nodeID
		}
		return r.ring[i].hash < r.ring[j].hash
	})
}

func (r *HashRing) RemoveNode(nodeID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.nodes[nodeID] {
		return
	}
	delete(r.nodes, nodeID)
	filtered := r.ring[:0]
	for _, v := range r.ring {
		if v.nodeID != nodeID {
			filtered = append(filtered, v)
		}
	}
	r.ring = filtered
}

func (r *HashRing) Owner(key string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.ring) == 0 {
		return "", false
	}
	h := hashKey(key)
	idx := sort.Search(len(r.ring), func(i int) bool {
		return r.ring[i].hash >= h
	})
	if idx == len(r.ring) {
		idx = 0
	}
	return r.ring[idx].nodeID, true
}

func (r *HashRing) Replicas(key string, n int) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.ring) == 0 || n <= 0 {
		return nil
	}
	if n > len(r.nodes) {
		n = len(r.nodes)
	}
	h := hashKey(key)
	start := sort.Search(len(r.ring), func(i int) bool {
		return r.ring[i].hash >= h
	})
	if start == len(r.ring) {
		start = 0
	}
	seen := make(map[string]bool, n)
	out := make([]string, 0, n)
	for offset := 0; offset < len(r.ring) && len(out) < n; offset++ {
		vn := r.ring[(start+offset)%len(r.ring)]
		if !seen[vn.nodeID] {
			seen[vn.nodeID] = true
			out = append(out, vn.nodeID)
		}
	}
	return out
}
