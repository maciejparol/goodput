package auth

import (
	"net/netip"
	"sync"
	"time"
)

const (
	maxAttempts    = 10
	attemptsWindow = 5 * time.Minute
)

type attempts struct {
	mu        sync.Mutex
	counts    map[netip.Prefix]int
	startedAt time.Time
}

func newAttempts() *attempts {
	return &attempts{counts: map[netip.Prefix]int{}, startedAt: time.Now()}
}

func (a *attempts) allow(address netip.Addr) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if time.Since(a.startedAt) > attemptsWindow {
		clear(a.counts)
		a.startedAt = time.Now()
	}
	a.counts[network(address)]++
	return a.counts[network(address)] <= maxAttempts
}

func (a *attempts) forget(address netip.Addr) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.counts, network(address))
}
