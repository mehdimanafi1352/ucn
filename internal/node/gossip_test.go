package node

import "testing"

func TestMarkTxSeenLockedDeduplicatesAndBounds(t *testing.T) {
	n := &Node{}
	var first [32]byte
	first[0] = 1
	n.markTxSeenLocked(first)
	if _, ok := n.seenTx[first]; !ok {
		t.Fatal("first transaction hash was not recorded")
	}
	n.markTxSeenLocked(first)
	if got := len(n.seenTxOrder); got != 1 {
		t.Fatalf("duplicate hash added another queue entry: got %d, want 1", got)
	}

	for i := 0; i < 10000; i++ {
		var h [32]byte
		h[0] = byte(i >> 8)
		h[1] = byte(i)
		h[2] = 0xA5
		n.markTxSeenLocked(h)
	}
	if got := len(n.seenTx); got > 10000 {
		t.Fatalf("seen transaction cache exceeded bound: %d", got)
	}
	if got := len(n.seenTxOrder); got > 10000 {
		t.Fatalf("seen transaction order exceeded bound: %d", got)
	}
}
