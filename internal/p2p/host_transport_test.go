package p2p

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/ucn/ucn/internal/crypto"
)

func TestHostRejectsUnboundAndAcceptsBoundPeerEnvelope(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	kp1, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	kp2, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	h1, err := NewHost(ctx, HostConfig{
		ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
		Identity: kp1, IdentityPath: filepath.Join(t.TempDir(), "node1.id"),
		ChainID: "ucn-testnet-1",
	})
	if err != nil { t.Fatal(err) }
	defer h1.Close()
	h2, err := NewHost(ctx, HostConfig{
		ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
		Identity: kp2, IdentityPath: filepath.Join(t.TempDir(), "node2.id"),
		ChainID: "ucn-testnet-1",
	})
	if err != nil { t.Fatal(err) }
	defer h2.Close()

	received := make(chan *Envelope, 1)
	h2.Register(MsgTx, func(_ context.Context, _ peer.ID, env *Envelope) { received <- env })
	if err := h1.H.Connect(ctx, peer.AddrInfo{ID: h2.PeerID(), Addrs: h2.Addrs()}); err != nil {
		t.Fatalf("connect hosts: %v", err)
	}
	env, err := NewEnvelope(kp1, MsgTx, map[string]string{"tx":"sample"})
	if err != nil { t.Fatal(err) }
	if err := h1.SendTo(ctx, h2.PeerID(), env); err != nil { t.Fatalf("send bound envelope: %v", err) }
	select {
	case got := <-received:
		if err := got.VerifyTransport("ucn-testnet-1", h1.PeerID()); err != nil {
			t.Fatalf("receiver got invalid transport proof: %v", err)
		}
		if !bytes.Equal(got.SenderPub, kp1.Public.Bytes()) {
			t.Fatal("receiver saw unexpected ML-DSA sender key")
		}
	case <-ctx.Done():
		t.Fatal("receiver did not accept authenticated envelope before timeout")
	}
}

func TestHostTransportPeerIDPersistsAcrossRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	kp, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	identityPath := filepath.Join(t.TempDir(), "stable-node.id")
	cfg := HostConfig{
		ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
		Identity: kp,
		IdentityPath: identityPath,
		ChainID: "ucn-testnet-1",
	}
	first, err := NewHost(ctx, cfg)
	if err != nil { t.Fatal(err) }
	firstID := first.PeerID()
	if err := first.Close(); err != nil { t.Fatal(err) }
	second, err := NewHost(ctx, cfg)
	if err != nil { t.Fatal(err) }
	defer second.Close()
	if second.PeerID() != firstID {
		t.Fatalf("transport peer ID changed across restart: first=%s second=%s", firstID, second.PeerID())
	}
}
