package auth

import (
	"net/netip"
	"sync"
	"time"
)

const (
	maxAttempts    = 10
	maxSaves       = 30
	attemptsWindow = 5 * time.Minute
)

type attempts struct {
	limit     int
	mu        sync.Mutex
	counts    map[netip.Prefix]int
	startedAt time.Time
}

func newAttempts(limit int) *attempts {
	return &attempts{limit: limit, counts: map[netip.Prefix]int{}, startedAt: time.Now()}
}

func (a *attempts) allow(address netip.Addr) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if time.Since(a.startedAt) > attemptsWindow {
		clear(a.counts)
		a.startedAt = time.Now()
	}
	a.counts[network(address)]++
	return a.counts[network(address)] <= a.limit
}

func (a *attempts) forget(address netip.Addr) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.counts, network(address))
}
