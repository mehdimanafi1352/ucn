package p2p

import (
    "context"
    "testing"
    "time"

    libp2p "github.com/libp2p/go-libp2p"
    "github.com/libp2p/go-libp2p/core/peer"
    "github.com/shurlinet/shurli/pkg/sdk/pqnoise"
)

// TestPQNoiseTransportRegistered verifies that pqnoise can be injected
// into a libp2p host as an additional security transport.
func TestPQNoiseTransportRegistered(t *testing.T) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    _ = ctx // reserved: libp2p.New does not accept a context in this version

    h, err := libp2p.New(
        libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"),
        libp2p.ChainOptions(
            libp2p.DefaultSecurity,
            libp2p.Security(pqnoise.ID, pqnoise.New),
        ),
    )
    if err != nil {
        t.Fatalf("failed to create host with pqnoise: %v", err)
    }
    defer h.Close()

    if pqnoise.ID != "/pq-noise/1" {
        t.Fatalf("unexpected pqnoise protocol ID: %s", pqnoise.ID)
    }
    if h.ID() == "" {
        t.Fatal("host has empty peer ID")
    }
    if len(h.Addrs()) == 0 {
        t.Fatal("host has no listen addresses")
    }
    t.Logf("pqnoise registered successfully. PeerID=%s Addrs=%v", h.ID().String(), h.Addrs())
}

// TestPQNoiseFallbackToClassical ensures that a host with only
// DefaultSecurity still works (no regression to existing setup).
func TestPQNoiseFallbackToClassical(t *testing.T) {
    h, err := libp2p.New(
        libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"),
        libp2p.DefaultSecurity,
    )
    if err != nil {
        t.Fatalf("classical-only host failed: %v", err)
    }
    defer h.Close()

    if h.ID() == "" {
        t.Fatal("classical host has empty peer ID")
    }
}

// TestPQNoiseProtocolIDStable guards against accidental ID changes.
func TestPQNoiseProtocolIDStable(t *testing.T) {
    expected := "/pq-noise/1"
    if pqnoise.ID != expected {
        t.Fatalf("pqnoise protocol ID changed: got %s want %s", pqnoise.ID, expected)
    }
}

var _ = peer.ID("")
