package node

import (
	"context"
	"encoding/json"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/genesis"
	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/task"
	"github.com/ucn/ucn/internal/wallet"
)

func TestSingleNodeMiningCreditsAndPersistsWalletReward(t *testing.T) {
	root := t.TempDir()
	nodeKey, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	walletPath := filepath.Join(root, "wallets", "miner.wallet")
	minerWallet, err := wallet.Create(walletPath, "integration-test-passphrase")
	if err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(root, "node-db")
	identityPath := filepath.Join(root, "node-transport.id")
	params := genesis.Testnet.Params
	ctx, cancel := context.WithCancel(context.Background())
	n, err := New(ctx, Config{
		ChainID: "ucn-testnet-1",
		ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
		Identity: nodeKey,
		IdentityPath: identityPath,
		Params: params,
		DBPath: dbPath,
	})
	if err != nil {
		cancel()
		t.Fatal(err)
	}

	const dim = 64
	a := make([]uint32, dim*dim)
	b := make([]uint32, dim*dim)
	for i := range a {
		a[i] = uint32(i%dim + 1)
		b[i] = uint32(i/dim + 1)
	}
	payload, err := json.Marshal(struct {
		A []uint32
		B []uint32
	}{A: a, B: b})
	if err != nil {
		cancel()
		_ = n.Start(ctx)
		t.Fatal(err)
	}
	nonce := make([]byte, 32)
	for i := range nonce {
		nonce[i] = byte(i + 1)
	}
	work, err := task.NewTask(
		task.TaskTypeMatMul,
		minerWallet.KeyPair.Public.Bytes(),
		nonce,
		payload,
		nil,
		string(payload),
		"",
		"",
		5*time.Minute,
	)
	if err != nil {
		cancel()
		_ = n.Start(ctx)
		t.Fatal(err)
	}
	if err := n.pool.Add(work); err != nil {
		cancel()
		_ = n.Start(ctx)
		t.Fatal(err)
	}
	if err := n.store.PutTask(work); err != nil {
		cancel()
		_ = n.Start(ctx)
		t.Fatal(err)
	}

	n.StartMining(ctx, minerWallet.KeyPair.Public.Bytes(), dim)
	deadline := time.Now().Add(30 * time.Second)
	for n.Height() == 0 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if n.Height() == 0 {
		cancel()
		_ = n.Start(ctx)
		t.Fatal("single-node miner did not produce a block from the pending useful-compute task")
	}

	expected := new(big.Int).Mul(new(big.Int).SetUint64(params.BlockReward+params.RewardPerTask), big.NewInt(100_000_000))
	balance, err := n.Ledger().GetBalance(minerWallet.Address(), ledger.NativeTokenID)
	if err != nil {
		cancel()
		_ = n.Start(ctx)
		t.Fatal(err)
	}
	if balance.Cmp(expected) != 0 {
		cancel()
		_ = n.Start(ctx)
		t.Fatalf("wallet reward=%s, want %s", balance, expected)
	}

	cancel()
	if err := n.Start(ctx); err != nil {
		t.Fatalf("stop first node: %v", err)
	}

	reloadedWallet, err := wallet.Load(walletPath, "integration-test-passphrase")
	if err != nil {
		t.Fatalf("reload persisted wallet: %v", err)
	}
	if reloadedWallet.Address() != minerWallet.Address() {
		t.Fatal("reloaded wallet address changed")
	}

	ctx2, cancel2 := context.WithCancel(context.Background())
	n2, err := New(ctx2, Config{
		ChainID: "ucn-testnet-1",
		ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
		Identity: nodeKey,
		IdentityPath: identityPath,
		Params: params,
		DBPath: dbPath,
	})
	if err != nil {
		cancel2()
		t.Fatalf("restart node from persisted database: %v", err)
	}
	persisted, err := n2.Ledger().GetBalance(reloadedWallet.Address(), ledger.NativeTokenID)
	if err != nil {
		cancel2()
		_ = n2.Start(ctx2)
		t.Fatal(err)
	}
	if persisted.Cmp(expected) != 0 {
		cancel2()
		_ = n2.Start(ctx2)
		t.Fatalf("persisted wallet balance=%s, want %s", persisted, expected)
	}
	cancel2()
	if err := n2.Start(ctx2); err != nil {
		t.Fatalf("stop restarted node: %v", err)
	}
}
