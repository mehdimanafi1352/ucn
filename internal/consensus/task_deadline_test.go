package consensus

import (
	"errors"
	"testing"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/task"
)

func TestValidateBlockRejectsTaskPastItsCommittedDeadline(t *testing.T) {
	kp, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	params := Params{
		BlockReward: 10, RewardPerTask: 1, HalvingInterval: 1000,
		MaxTasksPerBlk: 100, MinDim: 64, MaxDim: 1024, DifficultyBits: 0,
	}
	prev := [32]byte{4, 5, 6}
	tk := &task.Task{
		ID: [32]byte{1}, Type: task.TaskTypeMatMul, Status: task.StatusVerified,
		CreatedAt: 1, Deadline: 100,
	}
	block := &Block{
		Height: 1, PrevHash: prev, Timestamp: 100,
		Producer: kp.Public.Bytes(), Tasks: []*task.Task{tk}, Dim: 128,
		Reward: RewardAt(params, 1, 1), DifficultyBits: 0,
		RewardAddress: kp.Public.Bytes(),
	}
	block.MerkleRoot = merkleRoot(block.Tasks)
	block.TxRoot = transactionRoot(nil)
	block.StateRoot = stateRoot(block.Tasks, block.TxRoot)
	block.Hash = HashBlock(block)
	if err := SignBlock(kp, block); err != nil {
		t.Fatal(err)
	}

	err = ValidateBlock(params, block, prev, 1, kp.Public.Bytes(), "ucn-testnet-1")
	if !errors.Is(err, ErrExpiredTaskInBlock) {
		t.Fatalf("got %v, want ErrExpiredTaskInBlock", err)
	}
}
