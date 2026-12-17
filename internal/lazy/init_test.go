package lazy

import (
	"errors"
	"net"
	"sync/atomic"
	"testing"
)

func TestRetryAndStop(t *testing.T) {
	var init Initializer
	var calls atomic.Int32
	failure := errors.New("offline")
	if err := init.Do(func() error { calls.Add(1); return failure }); err != failure {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("got %d attempts, want 1", calls.Load())
	}
	for range 2 {
		if err := init.Do(func() error { calls.Add(1); return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 2 {
		t.Fatal("expected one successful retry")
	}
	init.Stop()
	if err := init.Do(nil); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("expected closed, got %v", err)
	}
}
