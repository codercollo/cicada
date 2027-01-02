package cluster_test

import (
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/cluster"
	"github.com/stretchr/testify/require"
)

func TestCoordinator_FailoverAndFencing(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	ring := cluster.NewHashRing(64)
	mem := cluster.NewMembership()
	fsm := cluster.NewFSM()
	raft := cluster.NewRaftNode("node-1", fsm)
	coord := cluster.NewCoordinator("node-1", ring, mem, raft)

	coord.JoinNode("node-1", "10.0.0.1:9090", "10.0.0.1:7000", now)
	coord.JoinNode("node-2", "10.0.0.2:9090", "10.0.0.2:7000", now)

	raft.Campaign()
	lease1, err := coord.AssignShop(1, "shopa", 30*time.Second, now)
	require.NoError(t, err)
	require.Equal(t, uint64(1), lease1.Epoch)
	require.True(t, fsm.ValidateFencing(1, lease1.OwnerNodeID, lease1.Epoch, now.Add(5*time.Second)))

	// Simulate node death past deadAfter threshold.
	dead := coord.EvictDeadNodes(now.Add(40*time.Second), 10*time.Second, 30*time.Second)
	require.NotEmpty(t, dead)

	// Stale epoch is rejected once a newer lease is claimed.
	lease2, err := fsm.ClaimLease(1, "shopa", "node-2", 0, 30*time.Second, now.Add(41*time.Second))
	require.NoError(t, err)
	require.Equal(t, uint64(2), lease2.Epoch)
	require.False(t, fsm.ValidateFencing(1, lease1.OwnerNodeID, lease1.Epoch, now.Add(42*time.Second)))
	require.True(t, fsm.ValidateFencing(1, lease2.OwnerNodeID, lease2.Epoch, now.Add(42*time.Second)))
}
