package node

import (
	"context"

	"github.com/yadneshx17/grove-db/internal/coordinator"
	"github.com/yadneshx17/grove-db/internal/storage"
	"github.com/yadneshx17/grove-db/internal/types"
	"github.com/yadneshx17/grove-db/internal/vclock"
)

// Node is a GroveDB node: identity + local storage + coordinator.
type Node struct {
	ID    string
	Addr  string
	Store *storage.Storage
	Coord *coordinator.Coordinator
}

func NewNode(id, addr string, store *storage.Storage, coord *coordinator.Coordinator) *Node {
	return &Node{
		ID:    id,
		Addr:  addr,
		Store: store,
		Coord: coord,
	}
}

// Public client API.
func (n *Node) Put(ctx context.Context, key types.Key, value string, contextClock vclock.VClock) error {
	return n.Coord.Put(ctx, key, value, contextClock)
}

func (n *Node) Get(ctx context.Context, key types.Key) ([]types.Version, error) {
	return n.Coord.Get(ctx, key)
}

// Internal replica API. node-to-node replication
func (n *Node) ReplicaPut(ctx context.Context, key types.Key, version types.Version) error {
	return n.Coord.ReplicaPut(ctx, key, version)
}

func (n *Node) ReplicaGet(ctx context.Context, key types.Key) ([]types.Version, error) {
	return n.Coord.ReplicaGet(ctx, key)
}

// Coordinator entrypoints used for forwarding. 
func (n *Node) CoordinatePut(ctx context.Context, key types.Key, value string, contextClock vclock.VClock) error {
	return n.Coord.Put(ctx, key, value, contextClock)
}

func (n *Node) CoordinateGet(ctx context.Context, key types.Key) ([]types.Version, error) {
	return n.Coord.Get(ctx, key)
}
