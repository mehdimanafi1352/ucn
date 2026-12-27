package p2p

import (
    "context"
    "testing"
    "time"

    libp2p "github.com/libp2p/go-libp2p"
    "github.com/libp2p/go-libp2p/core/host"
    "github.com/libp2p/go-libp2p/core/peer"
    "github.com/multiformats/go-multiaddr"
    "github.com/shurlinet/shurli/pkg/sdk/pqnoise"
)

func TestPQNoiseRealHandshake(t *testing.T) {
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    makeHost := func() (host.Host, error) {
        return libp2p.New(
            libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"),
            libp2p.Security(pqnoise.ID, pqnoise.New),
        )
    }

    h1, err := makeHost()
    if err != nil { t.Fatalf("host1: %v", err) }
    defer h1.Close()

    h2, err := makeHost()
    if err != nil { t.Fatalf("host2: %v", err) }
    defer h2.Close()

    addr := h2.Addrs()[0]
    info := peer.AddrInfo{ID: h2.ID(), Addrs: []multiaddr.Multiaddr{addr}}
    if err := h1.Connect(ctx, info); err != nil {
        t.Fatalf("pqnoise-only handshake failed: %v", err)
    }
    t.Logf("pqnoise-only handshake succeeded: %s -> %s", h1.ID(), h2.ID())
}
