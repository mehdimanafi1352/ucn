package consensus

import (
	"errors"
	"testing"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/task"
)

func TestValidateBlockRejectsUnauthenticatedProducerBeforeTaskWork(t *testing.T) {
	kp, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	params := Params{
		BlockReward:     10,
		RewardPerTask:   1,
		HalvingInterval: 1000,
		MaxTasksPerBlk:  100,
		MinDim:          64,
		MaxDim:          1024,
		DifficultyBits:  0,
	}
	prev := [32]byte{9, 8, 7}
	block := &Block{
		Height:         1,
		PrevHash:       prev,
		Timestamp:      1,
		Producer:       kp.Public.Bytes(),
		Tasks:          []*task.Task{{ID: [32]byte{1}, Type: task.TaskType(255), Status: task.StatusVerified}},
		Dim:            128,
		Reward:         RewardAt(params, 1, 1),
		DifficultyBits: 0,
		RewardAddress:  kp.Public.Bytes(),
	}
	block.MerkleRoot = merkleRoot(block.Tasks)
	block.TxRoot = transactionRoot(nil)
	block.StateRoot = stateRoot(block.Tasks, block.TxRoot)
	block.Hash = HashBlock(block)
	block.Signature = []byte{1}

	err = ValidateBlock(params, block, prev, 1, kp.Public.Bytes(), "ucn-testnet-1")
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("got %v, want ErrInvalidSignature before invalid task is evaluated", err)
	}
}
