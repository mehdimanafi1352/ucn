package p2p

import (
	"fmt"
	"testing"
	"time"
)

func TestRateLimiterEvictsStalePeerBucketsAtCapacity(t *testing.T) {
	r := newRateLimiter(1, 1)
	for i := 0; i < maxRateLimitBuckets; i++ {
		if !r.allow(fmt.Sprintf("peer-%d", i)) {
			t.Fatalf("initial peer %d was unexpectedly denied", i)
		}
	}
	r.mu.Lock()
	for _, b := range r.buckets {
		b.last = time.Now().Add(-rateLimitBucketTTL - time.Second)
	}
	r.mu.Unlock()

	if !r.allow("new-peer") {
		t.Fatal("new peer was denied after stale buckets became eligible for eviction")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.buckets) != 1 {
		t.Fatalf("got %d buckets after eviction, want 1", len(r.buckets))
	}
}

func TestRateLimiterCapsActivePeerBuckets(t *testing.T) {
	r := newRateLimiter(1, 1)
	for i := 0; i < maxRateLimitBuckets; i++ {
		if !r.allow(fmt.Sprintf("peer-%d", i)) {
			t.Fatalf("initial peer %d was unexpectedly denied", i)
		}
	}
	if r.allow("overflow-peer") {
		t.Fatal("new peer admitted after active bucket limit was reached")
	}
	if got := len(r.buckets); got != maxRateLimitBuckets {
		t.Fatalf("got %d buckets, want cap %d", got, maxRateLimitBuckets)
	}
}
