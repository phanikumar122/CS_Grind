// Package ratelimit provides an in-memory, keyed token-bucket limiter.
package ratelimit

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type entry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// Limiter allows requests bursts per key according to a fixed refill rate.
type Limiter struct {
	mu        sync.Mutex
	entries   map[string]*entry
	limit     rate.Limit
	burst     int
	ttl       time.Duration
	now       func() time.Time
	lastSweep time.Time
}

// New allows requests per per-period for each key, with a burst equal to requests.
func New(requests int, per time.Duration) *Limiter {
	if requests < 1 {
		requests = 1
	}
	if per <= 0 {
		per = time.Minute
	}
	interval := per / time.Duration(requests)
	if interval <= 0 {
		interval = time.Nanosecond
	}
	now := time.Now
	return &Limiter{
		entries:   make(map[string]*entry),
		limit:     rate.Every(interval),
		burst:     requests,
		ttl:       per,
		now:       now,
		lastSweep: now(),
	}
}

// Allow reports whether one request for key may proceed now.
func (l *Limiter) Allow(key string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.entries) > 1024 && now.Sub(l.lastSweep) > time.Minute {
		for k, e := range l.entries {
			if now.Sub(e.lastSeen) > l.ttl {
				delete(l.entries, k)
			}
		}
		l.lastSweep = now
	}

	e, ok := l.entries[key]
	if !ok {
		e = &entry{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.entries[key] = e
	}
	e.lastSeen = now
	return e.limiter.AllowN(now, 1)
}
