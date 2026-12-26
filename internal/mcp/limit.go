package mcp

import (
	"sync"
	"time"
)

const (
	perMinute = 120
	burst     = 30
	// Full buckets are dropped when there are this many, because they say nothing.
	manyBuckets = 1000
)

// limiter gives each credential a bucket that refills steadily. It protects the station
// from an agent in a loop, not from an attacker: those have no credential.
type limiter struct {
	mu      sync.Mutex
	buckets map[string]bucket
}

type bucket struct {
	left float64
	at   time.Time
}

func newLimiter() *limiter { return &limiter{buckets: map[string]bucket{}} }

func (b bucket) refilled(now time.Time) bucket {
	return bucket{min(burst, b.left+now.Sub(b.at).Minutes()*perMinute), now}
}

func (l *limiter) allow(who string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.buckets) >= manyBuckets {
		for id, b := range l.buckets {
			if b.refilled(now).left >= burst {
				delete(l.buckets, id)
			}
		}
	}
	b, known := l.buckets[who]
	if !known {
		b = bucket{burst, now}
	}
	b = b.refilled(now)
	ok := b.left >= 1
	if ok {
		b.left--
	}
	l.buckets[who] = b
	return ok
}
