package miner

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/ledger"
)

func TestMineOneCreatesNoSyntheticUsefulComputeTask(t *testing.T) {
	kp, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	params := consensus.DefaultTestnetParams
	params.DifficultyBits = 1
	floor := time.Now().Unix() + 5
	m := &Miner{KP: kp, ChainID: "ucn-testnet-1", Params: params, TimestampFloor: floor}
	tx := &ledger.Transaction{Amount: big.NewInt(1), Fee: big.NewInt(0)}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	block, err := m.MineOne(ctx, 1, [32]byte{1}, params.MinDim, tx)
	if err != nil { t.Fatal(err) }
	if block.Timestamp != floor {
		t.Fatalf("block timestamp=%d want floor %d", block.Timestamp, floor)
	}
	if len(block.Tasks) != 0 { t.Fatalf("transaction-only block contains %d synthetic tasks", len(block.Tasks)) }
	if len(block.Transactions) != 1 { t.Fatalf("transaction count=%d want 1", len(block.Transactions)) }
}
