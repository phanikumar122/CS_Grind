package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllowsBurstThenRefills(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(2, time.Minute)
	l.now = func() time.Time { return now }
	l.lastSweep = now

	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("first two requests for key a were rejected")
	}
	if l.Allow("a") {
		t.Fatal("third immediate request for key a was allowed")
	}
	if !l.Allow("b") {
		t.Fatal("independent key b was rejected")
	}

	// Refill rate is one token every 30 seconds.
	now = now.Add(30 * time.Second)
	if !l.Allow("a") {
		t.Fatal("request after refill was rejected")
	}
	if l.Allow("a") {
		t.Fatal("request after single refill was allowed twice")
	}

	// A full minute restores the burst.
	now = now.Add(time.Minute)
	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("burst was not restored after a full period")
	}
}

func TestLimiterSweepsStaleEntries(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(1, time.Minute)
	l.now = func() time.Time { return now }
	l.lastSweep = now

	for i := 0; i < 1100; i++ {
		l.Allow(string(rune('a'+i%26)) + string(rune('a'+i/26)))
	}
	if len(l.entries) < 1024 {
		t.Fatalf("expected many entries, got %d", len(l.entries))
	}
	now = now.Add(2 * time.Minute)
	if !l.Allow("fresh") {
		t.Fatal("fresh key rejected")
	}
	l.mu.Lock()
	count := len(l.entries)
	l.mu.Unlock()
	if count > 5 {
		t.Fatalf("stale entries were not swept: %d remain", count)
	}
}
