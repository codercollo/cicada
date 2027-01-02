package cluster_test

import (
	"testing"

	"github.com/codercollo/cicada/internal/cluster"
	"github.com/stretchr/testify/require"
)

func TestHashRing_OwnerAndReplicas(t *testing.T) {
	ring := cluster.NewHashRing(64)
	_, ok := ring.Owner("shop:1")
	require.False(t, ok)

	ring.AddNode("node-a")
	ring.AddNode("node-b")
	ring.AddNode("node-c")

	owner, ok := ring.Owner("shop:1")
	require.True(t, ok)
	require.NotEmpty(t, owner)

	reps := ring.Replicas("shop:1", 2)
	require.Len(t, reps, 2)
	require.NotEqual(t, reps[0], reps[1])

	ring.RemoveNode(owner)
	nextOwner, ok := ring.Owner("shop:1")
	require.True(t, ok)
	require.NotEqual(t, owner, nextOwner)
}
