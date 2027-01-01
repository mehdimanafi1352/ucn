package node

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/genesis"
	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/miner"
)

// TestThreeNodeTestnetLiveGossipAndLedgerAgreement exercises a real three-node
// libp2p topology. A block mined by node A must be validated, committed, and
// relayed by B to C without relying on the periodic block-sync fallback.
func TestThreeNodeTestnetLiveGossipAndLedgerAgreement(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	root := t.TempDir()
	params := genesis.Testnet.Params

	newTestnetNode := func(name string) (*Node, *crypto.MLDSAKeyPair) {
		t.Helper()
		kp, err := crypto.GenerateMLDSA65KeyPair()
		if err != nil {
			t.Fatalf("generate %s identity: %v", name, err)
		}
		n, err := New(ctx, Config{
			ChainID:      genesis.Testnet.ChainID,
			ListenAddrs:  []string{"/ip4/127.0.0.1/tcp/0"},
			Identity:     kp,
			IdentityPath: filepath.Join(root, name+".transport"),
			Params:       params,
			DBPath:       filepath.Join(root, name+".db"),
		})
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		t.Cleanup(func() {
			_ = n.Host().Close()
			_ = n.db.Close()
		})
		return n, kp
	}

	nodeA, producerKey := newTestnetNode("node-a")
	nodeB, _ := newTestnetNode("node-b")
	nodeC, _ := newTestnetNode("node-c")

	connect := func(target, source *Node) {
		t.Helper()
		err := target.Host().H.Connect(ctx, peer.AddrInfo{
			ID:    source.Host().PeerID(),
			Addrs: source.Host().Addrs(),
		})
		if err != nil {
			t.Fatalf("connect %s to %s: %v", target.Host().PeerID(), source.Host().PeerID(), err)
		}
	}

	// Deliberately use a line topology: A <-> B <-> C. C has no direct
	// connection to A, so receiving the block proves relay propagation.
	connect(nodeB, nodeA)
	connect(nodeC, nodeB)

	waitFor := func(label string, condition func() bool) {
		t.Helper()
		ticker := time.NewTicker(25 * time.Millisecond)
		defer ticker.Stop()
		for {
			if condition() {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatalf("timeout waiting for %s", label)
			case <-ticker.C:
			}
		}
	}
	// B is the relay and must retain both A and C connections; C connects only
	// to B. Checking the exact topology prevents a false-positive mesh.
	waitFor("node B connections to A and C", func() bool { return len(nodeB.Host().Peers()) == 2 })
	waitFor("node C connection to B", func() bool { return len(nodeC.Host().Peers()) == 1 })

	work := makeSyncTestTask(t, producerKey, 42)
	m := &miner.Miner{
		KP:        producerKey,
		ChainID:   genesis.Testnet.ChainID,
		Params:    params,
		RewardPub: producerKey.Public.Bytes(),
	}
	block, err := m.MineWithTask(ctx, 1, nodeA.Prev(), work)
	if err != nil {
		t.Fatalf("mine testnet block: %v", err)
	}
	if err := nodeA.SubmitBlock(ctx, block); err != nil {
		t.Fatalf("submit block on node A: %v", err)
	}

	waitFor("live block relay to node B", func() bool { return nodeB.Height() == 1 })
	waitFor("relayed block propagation to node C", func() bool { return nodeC.Height() == 1 })

	expectedHash := block.Hash
	expectedReward := new(big.Int).SetUint64(block.Reward)
	expectedReward.Mul(expectedReward, big.NewInt(100_000_000))
	producerAddress := ledger.AddressFromPubKey(producerKey.Public.Bytes())

	for name, n := range map[string]*Node{"A": nodeA, "B": nodeB, "C": nodeC} {
		if n.Height() != 1 {
			t.Fatalf("node %s height=%d, want 1", name, n.Height())
		}
		if n.Prev() != expectedHash {
			t.Fatalf("node %s canonical tip differs from producer block", name)
		}
		balance, err := n.Ledger().GetBalance(producerAddress, ledger.NativeTokenID)
		if err != nil {
			t.Fatalf("read node %s producer balance: %v", name, err)
		}
		if balance.Cmp(expectedReward) != 0 {
			t.Fatalf("node %s producer balance=%s, want %s", name, balance, expectedReward)
		}
	}
}
