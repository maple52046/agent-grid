package httpapi

import (
	"sync"
	"time"
)

// limiter allows at most n events per key in each fixed window. It bounds
// password guessing and pairing spam; it is not a fairness mechanism.
type limiter struct {
	n      int
	window time.Duration
	now    func() time.Time

	mu      sync.Mutex
	start   time.Time
	counts  map[string]int
	maxKeys int
}

func newLimiter(n int, window time.Duration, now func() time.Time) *limiter {
	return &limiter{n: n, window: window, now: now, counts: make(map[string]int), maxKeys: 10000}
}

// allow records an event for key and reports whether it is within the limit.
func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if now.Sub(l.start) >= l.window || len(l.counts) >= l.maxKeys {
		l.start = now
		clear(l.counts)
	}
	l.counts[key]++
	return l.counts[key] <= l.n
}
