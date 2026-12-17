package ai

import (
	"net"
	"testing"
	"time"

	"github.com/air-iot/api-client-go/v4/config"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc"
)

func TestConcurrentDiscoveryTimeout(t *testing.T) {
	// 只监听端口，不响应 etcd 握手。
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer lis.Close()
	kv, err := clientv3.New(clientv3.Config{Endpoints: []string{lis.Addr().String()}})
	if err != nil {
		t.Fatal(err)
	}
	defer kv.Close()
	cfg := config.Config{ConnectTimeout: 1, Timeout: 10}
	c, cleanup, err := NewClient(cfg, etcd.New(kv), grpc.EmptyDialOption{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	start := time.Now()
	results := make(chan error, 10)
	for range cap(results) / 2 {
		go func() {
			_, err := c.GetBigModelServiceClient()
			results <- err
		}()
		go func() {
			_, err := c.GetRestClient()
			results <- err
		}()
	}
	for range cap(results) {
		if err := <-results; err == nil {
			t.Error("expected discovery failure")
		}
	}
	if elapsed := time.Since(start); elapsed < 900*time.Millisecond || elapsed >= 2*time.Second {
		t.Fatalf("expected one shared timeout per protocol, got %v", elapsed)
	}
}

func TestConcurrentClientReuse(t *testing.T) {
	c, cleanup, err := NewClient(config.Config{GatewayGrpc: "passthrough:///127.0.0.1:1"}, nil, grpc.EmptyDialOption{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	results := make(chan BigModelServiceClient, 10)
	for range cap(results) {
		go func() {
			client, err := c.GetBigModelServiceClient()
			if err != nil {
				t.Error(err)
			}
			results <- client
		}()
	}
	first := <-results
	for range cap(results) - 1 {
		if next := <-results; next == nil || next != first {
			t.Error("expected a single shared client")
		}
	}
}
