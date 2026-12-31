package consensus

import (
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ucn/ucn/internal/ledger"
)

func blockSizeTestTx(chainID string, nonce uint64) *ledger.Transaction {
	return &ledger.Transaction{
		ChainID: chainID,
		Amount:  big.NewInt(1),
		Fee:     big.NewInt(1),
		Nonce:   nonce,
		PubKey:  []byte("public-key"),
		Signature: []byte("signature"),
	}
}

func TestBuildBlockTrimsTransactionsToEncodedSize(t *testing.T) {
	params := Params{
		BlockReward: 10, RewardPerTask: 1, HalvingInterval: 1000,
		MaxTasksPerBlk: 100, MinDim: 64, MaxDim: 1024, DifficultyBits: 0,
	}
	txs := make([]*ledger.Transaction, 1000)
	for i := range txs {
		txs[i] = blockSizeTestTx(strings.Repeat("c", 8<<10), uint64(i+1))
	}
	block, err := BuildBlock(params, 1, [32]byte{1}, 1, 128, Proposal{
		Producer: []byte("producer"), RewardAddress: []byte("reward"), Transactions: txs,
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(block)
	if err != nil {
		t.Fatal(err)
	}
	if len(block.Transactions) == 0 || len(block.Transactions) >= len(txs) {
		t.Fatalf("transaction count after size fitting = %d, want between 1 and %d", len(block.Transactions), len(txs)-1)
	}
	if len(encoded)+MaxBlockSignatureBytes > MaxBlockBytes {
		t.Fatalf("unsigned block plus signature reserve exceeds limit: %d + %d > %d", len(encoded), MaxBlockSignatureBytes, MaxBlockBytes)
	}
}

func TestBuildBlockRejectsSingleOversizedTransaction(t *testing.T) {
	params := Params{MaxTasksPerBlk: 10, DifficultyBits: 0}
	_, err := BuildBlock(params, 1, [32]byte{1}, 1, 64, Proposal{
		Transactions: []*ledger.Transaction{blockSizeTestTx(strings.Repeat("x", MaxBlockBytes+1), 1)},
	})
	if !errors.Is(err, ErrBlockTooLarge) {
		t.Fatalf("got %v, want ErrBlockTooLarge", err)
	}
}

func TestValidateBlockRejectsOversizedEncodedBlock(t *testing.T) {
	params := Params{DifficultyBits: 0}
	block := &Block{
		Height: 1, PrevHash: [32]byte{1}, Timestamp: 1, DifficultyBits: 0,
		Transactions: []*ledger.Transaction{blockSizeTestTx(strings.Repeat("x", MaxBlockBytes+1), 1)},
	}
	err := ValidateBlock(params, block, block.PrevHash, 1, nil, "ucn-testnet-1")
	if !errors.Is(err, ErrBlockTooLarge) {
		t.Fatalf("got %v, want ErrBlockTooLarge", err)
	}
}
