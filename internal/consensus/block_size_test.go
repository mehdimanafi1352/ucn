package consensus

import (
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/task"
)

func blockSizeTestTx(chainID string, nonce uint64) *ledger.Transaction {
	return &ledger.Transaction{
		ChainID: chainID,
		Amount: big.NewInt(1),
		Fee: big.NewInt(1),
		Nonce: nonce,
		PubKey: []byte("public-key"),
		Signature: []byte("signature"),
	}
}

func TestBuildBlockTrimsTransactionsToEncodedSize(t *testing.T) {
	params := Params{
		BlockTimeSec: 10, MatrixDimBase: 128, SpotChecks: 16,
		BlockReward: 10, RewardPerTask: 1, HalvingInterval: 1000, DifficultyInterval: 100,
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
	params := Params{
		BlockTimeSec: 10, MatrixDimBase: 64, SpotChecks: 1,
		BlockReward: 1, HalvingInterval: 1000, DifficultyInterval: 100,
		MaxTasksPerBlk: 10, MinDim: 64, MaxDim: 64, DifficultyBits: 0,
	}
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

func TestVerifyBlockCommitmentsDetectsMutatedTaskPayload(t *testing.T) {
	kp, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("{\"a\":[1],\"b\":[2]}")
	tk, err := task.NewTask(
		task.TaskTypeMatMul, kp.Public.Bytes(), []byte("0123456789abcdef"),
		payload, []byte("meta"), string(payload), "model", "input", time.Hour,
	)
	if err != nil {
		t.Fatal(err)
	}
	tk.Status = task.StatusVerified
	block := &Block{
		Height: 1, PrevHash: [32]byte{1}, Timestamp: 2,
		Producer: kp.Public.Bytes(), Tasks: []*task.Task{tk}, Dim: 64,
		Reward: 1, DifficultyBits: 0, RewardAddress: kp.Public.Bytes(),
	}
	block.MerkleRoot = merkleRoot(block.Tasks)
	block.TxRoot = transactionRoot(nil)
	block.StateRoot = stateRoot(block.Tasks, block.TxRoot)
	block.Hash = blockHash(block)
	if err := SignBlock(kp, block); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBlockCommitments(block); err != nil {
		t.Fatalf("valid stored block commitments rejected: %v", err)
	}
	tk.PayloadRef += " "
	if err := VerifyBlockCommitments(block); err == nil {
		t.Fatal("mutated task payload passed stored block integrity verification")
	}
	tk.PayloadRef = string(payload)
	tk.ResultHash[0] ^= 0xff
	if err := VerifyBlockCommitments(block); err == nil {
		t.Fatal("mutated task result hash passed stored block integrity verification")
	}
}

func TestVerifyBlockCommitmentsDetectsMutatedTransactionSignature(t *testing.T) {
	kp, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	tx := blockSizeTestTx("ucn-testnet-1", 1)
	block := &Block{
		Height: 1, PrevHash: [32]byte{1}, Timestamp: 2,
		Producer: kp.Public.Bytes(), Transactions: []*ledger.Transaction{tx},
		Dim: 64, Reward: 1, DifficultyBits: 0, RewardAddress: kp.Public.Bytes(),
	}
	block.MerkleRoot = merkleRoot(nil)
	block.TxRoot = transactionRoot(block.Transactions)
	block.StateRoot = stateRoot(nil, block.TxRoot)
	block.Hash = blockHash(block)
	if err := SignBlock(kp, block); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBlockCommitments(block); err != nil {
		t.Fatalf("valid stored transaction commitment rejected: %v", err)
	}

	tx.Signature[0] ^= 0xff
	if err := VerifyBlockCommitments(block); err == nil {
		t.Fatal("mutated transaction signature passed stored block integrity verification")
	}
}

func TestBuildBlockCapsTransactionsWithoutRejectingLargerMempool(t *testing.T) {
	params := Params{
		BlockTimeSec: 10, MatrixDimBase: 64, SpotChecks: 1,
		BlockReward: 10, HalvingInterval: 1000, DifficultyInterval: 100,
		MaxTasksPerBlk: 10, MinDim: 64, MaxDim: 1024, DifficultyBits: 0,
	}
	txs := make([]*ledger.Transaction, MaxTransactionsPerBlock+1)
	for i := range txs {
		txs[i] = blockSizeTestTx("ucn-testnet-1", uint64(i+1))
	}
	block, err := BuildBlock(params, 1, [32]byte{1}, 1, 64, Proposal{Transactions: txs})
	if err != nil {
		t.Fatal(err)
	}
	if len(block.Transactions) != MaxTransactionsPerBlock {
		t.Fatalf("included %d transactions, want %d", len(block.Transactions), MaxTransactionsPerBlock)
	}
}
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
