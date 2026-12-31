package node

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/genesis"
	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/miner"
	"github.com/ucn/ucn/internal/p2p"
	"github.com/ucn/ucn/internal/task"
)

func makeSyncTestTask(t *testing.T, creator *crypto.MLDSAKeyPair, nonce byte) *task.Task {
	t.Helper()
	const dim = 64
	payload, err := json.Marshal(struct {
		A []uint32 `json:"a"`
		B []uint32 `json:"b"`
	}{A: make([]uint32, dim*dim), B: make([]uint32, dim*dim)})
	if err != nil { t.Fatal(err) }
	nonceBytes := make([]byte, 32)
	for i := range nonceBytes { nonceBytes[i] = nonce }
	tk, err := task.NewTask(task.TaskTypeMatMul, creator.Public.Bytes(), nonceBytes, payload, []byte("sync-test"), string(payload), "", "", time.Hour)
	if err != nil { t.Fatal(err) }
	if err := tk.Assign(creator.Public.Bytes()); err != nil { t.Fatal(err) }
	return tk
}

func TestPeerSyncDownloadsBoundedBlockBatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dir := t.TempDir()
	producer, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	receiver, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	idlePeerKey, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }

	newNode := func(name string, kp *crypto.MLDSAKeyPair) *Node {
		t.Helper()
		n, err := New(ctx, Config{
			ChainID: genesis.Testnet.ChainID,
			ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
			Identity: kp,
			IdentityPath: filepath.Join(dir, name+".id"),
			DBPath: filepath.Join(dir, name+".db"),
			Params: genesis.Testnet.Params,
		})
		if err != nil { t.Fatalf("create %s: %v", name, err) }
		t.Cleanup(func(){ _ = n.Host().Close(); _ = n.db.Close() })
		return n
	}
	source := newNode("source", producer)
	target := newNode("target", receiver)
	idlePeer := newNode("idle-peer", idlePeerKey)

	pendingTask := makeSyncTestTask(t, producer, 9)
	pendingTask.Status = task.StatusPending
	pendingTask.Worker = nil
	if err := source.store.PutTask(pendingTask); err != nil { t.Fatal(err) }
	source.pool.Add(pendingTask)

	m := &miner.Miner{KP: producer, ChainID: genesis.Testnet.ChainID, Params: genesis.Testnet.Params, RewardPub: producer.Public.Bytes()}

	for height := uint64(1); height <= 3; height++ {
		if height > 1 {
			parent, err := source.store.GetBlock(height - 1)
			if err != nil { t.Fatal(err) }
			for time.Now().Unix() <= parent.Timestamp {
				select { case <-ctx.Done(): t.Fatal("wait for median-time-past timestamp"); case <-time.After(10 * time.Millisecond): }
			}
		}
		m.Params = source.paramsForHeight(height)
		tk := makeSyncTestTask(t, producer, byte(height))
		block, err := m.MineWithTask(ctx, height, source.Prev(), tk)
		if err != nil { t.Fatalf("mine block %d: %v", height, err) }
		if err := source.SubmitBlock(ctx, block); err != nil { t.Fatalf("submit block %d: %v", height, err) }
	}

	// One connected peer has no blocks and will not answer the requested
	// height. The target must still catch up from the other peer.
	if err := target.Host().H.Connect(ctx, peer.AddrInfo{ID: idlePeer.Host().PeerID(), Addrs: idlePeer.Host().Addrs()}); err != nil {
		t.Fatalf("connect target to idle peer: %v", err)
	}
	if err := target.Host().H.Connect(ctx, peer.AddrInfo{ID: source.Host().PeerID(), Addrs: source.Host().Addrs()}); err != nil {
		t.Fatalf("connect target to source: %v", err)
	}
	taskEnvelope, err := p2p.NewEnvelope(producer, p2p.MsgTask, pendingTask)
	if err != nil { t.Fatal(err) }
	source.Host().Broadcast(ctx, taskEnvelope)
	for target.pool.Size() == 0 {
		select {
		case <-ctx.Done(): t.Fatal("pending task was not gossiped to target")
		case <-time.After(50 * time.Millisecond):
		}
	}
	if _, err := target.store.GetTask(pendingTask.ID); err != nil {
		t.Fatalf("gossiped task was not persisted: %v", err)
	}
	claimed, err := target.pool.Claim(task.TaskTypeMatMul, receiver.Public.Bytes())
	if err != nil { t.Fatalf("claim gossiped task: %v", err) }
	if err := target.store.PutTask(claimed); err != nil { t.Fatal(err) }
	// Replaying the same pending announcement must not reset the claimed state.
	source.Host().Broadcast(ctx, taskEnvelope)
	time.Sleep(150 * time.Millisecond)
	persisted, err := target.store.GetTask(pendingTask.ID)
	if err != nil { t.Fatal(err) }
	if persisted.Status != task.StatusAssigned {
		t.Fatalf("duplicate task gossip reset status to %d", persisted.Status)
	}
	target.SyncFromPeers(ctx)
	for target.Height() < 3 {
		select {
		case <-ctx.Done(): t.Fatalf("sync timeout: target height=%d", target.Height())
		case <-time.After(50 * time.Millisecond):
		}
	}
	for height := uint64(1); height <= 3; height++ {
		got, err := target.store.GetBlock(height)
		if err != nil { t.Fatalf("target missing block %d: %v", height, err) }
		if got.Height != height { t.Fatalf("stored block height=%d want %d", got.Height, height) }
	}
	sourceBalance, err := source.Ledger().GetBalance(ledger.AddressFromPubKey(producer.Public.Bytes()), ledger.NativeTokenID)
	if err != nil { t.Fatal(err) }
	targetBalance, err := target.Ledger().GetBalance(ledger.AddressFromPubKey(producer.Public.Bytes()), ledger.NativeTokenID)
	if err != nil { t.Fatal(err) }
	if sourceBalance.Cmp(targetBalance) != 0 {
		t.Fatalf("ledger reward mismatch after batch sync: source=%s target=%s", sourceBalance, targetBalance)
	}

	// Simulate a process restart and verify the canonical tip, ledger balances,
	// and in-flight task recovery are reconstructed from persistent storage.
	if err := target.Host().Close(); err != nil { t.Fatal(err) }
	if err := target.db.Close(); err != nil { t.Fatal(err) }
	restarted := newNode("target", receiver)
	if restarted.Height() != 3 { t.Fatalf("restarted height=%d want 3", restarted.Height()) }
	restartedBalance, err := restarted.Ledger().GetBalance(ledger.AddressFromPubKey(producer.Public.Bytes()), ledger.NativeTokenID)
	if err != nil { t.Fatal(err) }
	if restartedBalance.Cmp(sourceBalance) != 0 {
		t.Fatalf("restarted ledger balance=%s want %s", restartedBalance, sourceBalance)
	}
	if restarted.pool.Size() == 0 {
		t.Fatal("assigned task was not recovered as claimable after restart")
	}
}
