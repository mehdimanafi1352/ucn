package p2p

import (
	"context"
	"testing"

	"github.com/libp2p/go-libp2p/core/peer"
)

func TestSendToRejectsOversizedMessageBeforeOpeningStream(t *testing.T) {
	h := &Host{}
	err := h.sendTo(context.Background(), peer.ID("peer"), make([]byte, MaxP2PMessageBytes+1))
	if err == nil {
		t.Fatal("oversized message was accepted")
	}
}
