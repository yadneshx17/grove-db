package coordinator_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/yadneshx17/grove-db/internal/ring"

	"github.com/yadneshx17/grove-db/internal/coordinator"
	"github.com/yadneshx17/grove-db/internal/storage"
	"github.com/yadneshx17/grove-db/internal/types"
	"github.com/yadneshx17/grove-db/internal/vclock"
)

type testNode struct {
	id    string
	store *storage.Storage
	coord *coordinator.Coordinator
}

func (n *testNode) CoordinatePut(ctx context.Context, key types.Key, value string, contextClock vclock.VClock) error {
	return n.coord.Put(ctx, key, value, contextClock)
}
func (n *testNode) CoordinateGet(ctx context.Context, key types.Key) ([]types.Version, error) {
	return n.coord.Get(ctx, key)
}
func (n *testNode) ReplicaPut(ctx context.Context, key types.Key, version types.Version) error {
	return n.coord.ReplicaPut(ctx, key, version)
}
func (n *testNode) ReplicaGet(ctx context.Context, key types.Key) ([]types.Version, error) {
	return n.coord.ReplicaGet(ctx, key)
}

func newCluster(t *testing.T, ids []string, q, n, r, w int) map[string]*testNode {
	t.Helper()
	rg, err := ring.New(ids, q, n)
	if err != nil {
		t.Fatalf("ring.New: %v", err)
	}

	nodes := make(map[string]*testNode, len(ids))
	peers := make(map[string]coordinator.Peer, len(ids))
	// create shells first so peers map can reference them
	for _, id := range ids {
		nodes[id] = &testNode{id: id, store: storage.NewStorage()}
	}
	for _, id := range ids {
		peers[id] = nodes[id]
	}
	for _, id := range ids {
		c, err := coordinator.New(id, rg, nodes[id].store, peers, coordinator.Config{N: n, R: r, W: w})
		if err != nil {
			t.Fatalf("coordinator.New(%s): %v", id, err)
		}
		nodes[id].coord = c
	}
	return nodes
}

func TestSingleNodePutGet(t *testing.T) {
	nodes := newCluster(t, []string{"n1"}, 8, 1, 1, 1)
	ctx := context.Background()

	if err := nodes["n1"].coord.Put(ctx, "k1", "v1", nil); err != nil {
		t.Fatalf("Put: %v", err)
	}
	versions, err := nodes["n1"].coord.Get(ctx, "k1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(versions) != 1 || versions[0].Value != "v1" {
		t.Fatalf("Get = %+v, want single version v1", versions)
	}
}

func TestThreeNodeReplicationAndQuorum(t *testing.T) {
	ids := []string{"n1", "n2", "n3"}
	nodes := newCluster(t, ids, 12, 3, 2, 2)
	ctx := context.Background()

	// Send request to n1 (may coordinate or forward depending on key).
	if err := nodes["n1"].coord.Put(ctx, "user:1", "hello", nil); err != nil {
		t.Fatalf("Put: %v", err)
	}

	versions, err := nodes["n1"].coord.Get(ctx, "user:1")

	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(versions) != 1 {
		t.Fatalf("len(versions)=%d want 1: %+v", len(versions), versions)
	}
	if versions[0].Value != "hello" {
		t.Fatalf("value=%q want hello", versions[0].Value)
	}
}

func TestForwardingWhenNodeNotInPreferenceList(t *testing.T) {
	// Q=3,S=3,N=1 => each partition owned by exactly 1 node.
	ids := []string{"n1", "n2", "n3"}
	nodes := newCluster(t, ids, 3, 1, 1, 1)
	ctx := context.Background()

	// Find a key whose preference list does NOT include n1.
	var key types.Key
	found := false
	for i := 0; i < 10000; i++ {
		k := types.Key("k-" + itoa(i))
		rg, _ := ring.New(ids, 3, 1)
		pref, _ := rg.PreferenceList(k)
		if len(pref) == 1 && pref[0] != "n1" {
			key = k
			found = true
			break
		}
	}
	if !found {
		t.Skip("could not find key not owned by n1")
	}

	// Send to n1; n1 should forward to pref[0].
	if err := nodes["n1"].coord.Put(ctx, key, "forwarded", nil); err != nil {
		t.Fatalf("Put via forwarding: %v", err)
	}
	versions, err := nodes["n1"].coord.Get(ctx, key)
	// request gets forwarded to `n2`.
	fmt.Print(versions) // [{forwarded map[n2:1]}]
	if err != nil {
		t.Fatalf("Get via forwarding: %v", err)
	}
	if len(versions) != 1 || versions[0].Value != "forwarded" {
		t.Fatalf("Get = %+v, want forwarded", versions)
	}
}

func TestQuorumFailure(t *testing.T) {
	ids := []string{"n1", "n2", "n3"}
	nodes := newCluster(t, ids, 12, 3, 2, 2)
	ctx := context.Background()

	// Make n2 and n3 fail replica puts/gets by wrapping with failing peers.
	fail := &failingPeer{err: errors.New("down")}
	nodes["n1"].coord = mustCoord(t, "n1", ids, 12, 3, 2, 2, map[string]coordinator.Peer{
		"n1": nodes["n1"],
		"n2": fail,
		"n3": fail,
	})

	err := nodes["n1"].coord.Put(ctx, "user:1", "hello", nil)
	if err == nil {
		t.Fatalf("expected quorum failure error")
	}
}

func TestConcurrentSiblingsReturned(t *testing.T) {
	ids := []string{"n1", "n2", "n3"}
	nodes := newCluster(t, ids, 12, 3, 2, 2)
	ctx := context.Background()
	key := types.Key("cart:1")

	// Write initial version.
	if err := nodes["n1"].coord.Put(ctx, key, "milk", nil); err != nil {
		t.Fatalf("Put initial: %v", err)
	}
	v1, err := nodes["n1"].coord.Get(ctx, key)
	if err != nil || len(v1) != 1 {
		t.Fatalf("Get initial: err=%v versions=%+v", err, v1)
	}

	// Simulate two concurrent writes from different coordinators using same context.
	ctxClock := v1[0].Clock
	if err := nodes["n1"].coord.Put(ctx, key, "milk,flour", ctxClock); err != nil {
		t.Fatalf("Put concurrent 1: %v", err)
	}
	if err := nodes["n2"].coord.Put(ctx, key, "milk,eggs", ctxClock); err != nil {
		t.Fatalf("Put concurrent 2: %v", err)
	}

	versions, err := nodes["n1"].coord.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get siblings: %v", err)
	}
	if len(versions) < 2 {
		t.Fatalf("expected siblings >=2, got %+v", versions)
	}
	fmt.Print(versions)

	values := map[string]bool{}
	for _, v := range versions {
		values[v.Value] = true
	}
	if !values["milk,flour"] || !values["milk,eggs"] {
		t.Fatalf("expected both concurrent values, got %+v", versions)
	}
}

// Failure Simulation
type failingPeer struct{ err error }

func (f *failingPeer) CoordinatePut(context.Context, types.Key, string, vclock.VClock) error {
	return f.err
}
func (f *failingPeer) CoordinateGet(context.Context, types.Key) ([]types.Version, error) {
	return nil, f.err
}
func (f *failingPeer) ReplicaPut(context.Context, types.Key, types.Version) error { return f.err }
func (f *failingPeer) ReplicaGet(context.Context, types.Key) ([]types.Version, error) {
	return nil, f.err
}

func mustCoord(t *testing.T, self string, ids []string, q, n, r, w int, peers map[string]coordinator.Peer) *coordinator.Coordinator {
	t.Helper()
	rg, err := ring.New(ids, q, n)
	if err != nil {
		t.Fatalf("ring.New: %v", err)
	}
	// build a local store only for self; peers already carry their own stores
	// In this helper we don't know self store; caller sets coord on existing node.
	// So find store from peers if it's a testNode.
	var store *storage.Storage
	if tn, ok := peers[self].(*testNode); ok {
		store = tn.store
	} else {
		store = storage.NewStorage()
	}
	c, err := coordinator.New(self, rg, store, peers, coordinator.Config{N: n, R: r, W: w})
	if err != nil {
		t.Fatalf("coordinator.New: %v", err)
	}
	return c
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}
