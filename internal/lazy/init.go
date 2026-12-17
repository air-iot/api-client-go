package lazy

import (
	"net"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/singleflight"
)

// Initializer shares one attempt among concurrent callers and caches only success.
type Initializer struct {
	ready   atomic.Bool
	group   singleflight.Group
	mu      sync.Mutex
	stopped bool
}

func (i *Initializer) Do(init func() error) error {
	if i.ready.Load() {
		return nil
	}
	_, err, _ := i.group.Do("", func() (any, error) {
		i.mu.Lock()
		defer i.mu.Unlock()
		if i.stopped {
			return nil, net.ErrClosed
		}
		if i.ready.Load() {
			return nil, nil
		}
		if err := init(); err != nil {
			return nil, err
		}
		i.ready.Store(true)
		return nil, nil
	})
	return err
}

// Stop waits for an in-flight attempt before the owner closes its connection.
func (i *Initializer) Stop() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.stopped = true
	i.ready.Store(false)
}
