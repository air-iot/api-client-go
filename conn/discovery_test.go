package conn

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/air-iot/api-client-go/v4/config"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/http"
)

func TestTimeouts(t *testing.T) {
	for _, tc := range []struct {
		cfg              config.Config
		connect, request time.Duration
	}{
		{config.Config{}, time.Minute, time.Minute},
		{config.Config{Timeout: 3}, 3 * time.Second, 3 * time.Second},
		{config.Config{Timeout: 30, ConnectTimeout: 2}, 2 * time.Second, 30 * time.Second},
	} {
		if c, r := timeouts(tc.cfg); c != tc.connect || r != tc.request {
			t.Errorf("got %v/%v, want %v/%v", c, r, tc.connect, tc.request)
		}
	}
}

type testDiscovery struct {
	registry.Discovery
	ctx     context.Context
	cancel  context.CancelFunc
	updates chan []*registry.ServiceInstance
}

func (d *testDiscovery) Watch(ctx context.Context, _ string) (registry.Watcher, error) {
	d.ctx, d.cancel = context.WithCancel(ctx)
	return d, nil
}

func (d *testDiscovery) Next() ([]*registry.ServiceInstance, error) {
	select {
	case update := <-d.updates:
		return update, nil
	case <-d.ctx.Done():
		return nil, d.ctx.Err()
	}
}

func (d *testDiscovery) Stop() error {
	d.cancel()
	return nil
}

func TestHTTPDiscoveryTimeout(t *testing.T) {
	d := &testDiscovery{}
	_, err := newHTTPClient(100*time.Millisecond, http.WithDiscovery(d), http.WithEndpoint("discovery:///test"), http.WithBlock())
	if !errors.Is(err, context.DeadlineExceeded) || d.ctx.Err() == nil {
		t.Fatalf("expected timeout and watcher cancellation, got %v", err)
	}
}

func TestHTTPWatcherSurvivesInitialization(t *testing.T) {
	d := &testDiscovery{updates: make(chan []*registry.ServiceInstance, 1)}
	d.updates <- []*registry.ServiceInstance{{Name: "test", Endpoints: []string{"http://127.0.0.1:8080"}}}
	cli, err := newHTTPClient(100*time.Millisecond, http.WithDiscovery(d), http.WithEndpoint("discovery:///test"), http.WithBlock())
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if err := d.ctx.Err(); err != nil {
		t.Fatalf("watcher stopped early: %v", err)
	}
	if err := cli.Close(); err != nil || d.ctx.Err() == nil {
		t.Fatalf("expected Close to stop watcher, got %v", err)
	}
}
