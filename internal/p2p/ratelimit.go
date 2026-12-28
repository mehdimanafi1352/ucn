package p2p

import (
	"sync"
	"time"
)

const (
	maxRateLimitBuckets = 4096
	rateLimitBucketTTL = 5 * time.Minute
)

type rateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	capacity float64
	refill   float64
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newRateLimiter(capacity, refillPerSec float64) *rateLimiter {
	return &rateLimiter{buckets: make(map[string]*bucket), capacity: capacity, refill: refillPerSec}
}

func (r *rateLimiter) allow(peer string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	b, ok := r.buckets[peer]
	if !ok {
		if len(r.buckets) >= maxRateLimitBuckets {
			for id, existing := range r.buckets {
				if now.Sub(existing.last) > rateLimitBucketTTL {
					delete(r.buckets, id)
				}
			}
			if len(r.buckets) >= maxRateLimitBuckets {
				return false
			}
		}
		b = &bucket{tokens: r.capacity, last: now}
		r.buckets[peer] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * r.refill
	if b.tokens > r.capacity {
		b.tokens = r.capacity
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (r *rateLimiter) drop(peer string) {
	r.mu.Lock()
	delete(r.buckets, peer)
	r.mu.Unlock()
}
