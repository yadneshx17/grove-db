package transport_test

import (
	"context"
	"testing"
	"time"

	"github.com/yadneshx17/grove-db/internal/transport"
	"github.com/yadneshx17/grove-db/proto/grovedbpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestClusterPutGetOverGRPC(t *testing.T) {
	ids := []string{"n1", "n2", "n3"}
	cluster, err := transport.StartCluster(ids, 12, 3, 2, 2)
	if err != nil {
		t.Fatalf("StartCluster: %v", err)
	}
	defer cluster.Close()

	// Call node n1 (public gRPC API). Coordinator may forward internally if needed.
	c1 := newPublicClient(t, cluster.Nodes["n1"].Addr)
	defer c1.conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err = c1.client.Put(ctx, &grovedbpb.PutRequest{Key: "user:1", Value: "hello"})
	if err != nil {
		t.Fatalf("Put: %v", err)
	}

	// Read from a different node's public API to prove replication over real gRPC.
	c2 := newPublicClient(t, cluster.Nodes["n2"].Addr)
	defer c2.conn.Close()

	resp, err := c2.client.Get(ctx, &grovedbpb.GetRequest{Key: "user:1"})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(resp.GetVersions()) != 1 {
		t.Fatalf("versions=%v want 1 version", resp.GetVersions())
	}
	if resp.GetVersions()[0].GetValue() != "hello" {
		t.Fatalf("value=%q want hello", resp.GetVersions()[0].GetValue())
	}
}

type publicClient struct {
	conn   *grpc.ClientConn
	client grovedbpb.GroveDBClient
}

func newPublicClient(t *testing.T, addr string) publicClient {
	t.Helper()
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient(%s): %v", addr, err)
	}
	return publicClient{conn: conn, client: grovedbpb.NewGroveDBClient(conn)}
}
