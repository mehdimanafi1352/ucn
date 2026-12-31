package miner

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"log"
	"time"

	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/task"
	"github.com/ucn/ucn/internal/verify"
)

type Miner struct {
	KP        *crypto.MLDSAKeyPair
	ChainID   string
	Params    consensus.Params
	RewardPub []byte
	TimestampFloor int64
}

func (m *Miner) blockTimestamp() int64 {
	ts := time.Now().Unix()
	if ts < m.TimestampFloor { ts = m.TimestampFloor }
	return ts
}

// MineOne creates a transaction-only block. It never invents synthetic
// matrix tasks; useful-compute rewards are reserved for real client work.
func (m *Miner) MineOne(ctx context.Context, height uint64, prevHash [32]byte, dim int, txs ...*ledger.Transaction) (*consensus.Block, error) {
	if len(txs) == 0 { return nil, consensus.ErrNoValidTasks }
	if dim < m.Params.MinDim { dim = m.Params.MinDim }
	if dim > m.Params.MaxDim { dim = m.Params.MaxDim }
	rewardPub := m.RewardPub
	if len(rewardPub) == 0 { rewardPub = m.KP.Public.Bytes() }
	pr := consensus.Proposal{Producer: m.KP.Public.Bytes(), Dim: dim, Transactions: txs, RewardAddress: rewardPub}
	blk, err := consensus.BuildBlock(m.Params, height, prevHash, m.blockTimestamp(), dim, pr)
	if err != nil { return nil, err }
	for nonce := uint64(0); ; nonce++ {
		select { case <-ctx.Done(): return nil, ctx.Err(); default: }
		blk.Nonce = nonce
		blk.Hash = consensus.HashBlock(blk)
		if consensus.MeetsDifficulty(blk.Hash, blk.DifficultyBits) { break }
		if nonce == ^uint64(0) { return nil, fmt.Errorf("nonce space exhausted") }
	}
	if err := consensus.SignBlock(m.KP, blk); err != nil { return nil, err }
	log.Printf("[miner] produced transaction block height=%d dim=%d reward=%d txs=%d", blk.Height, blk.Dim, blk.Reward, len(blk.Transactions))
	return blk, nil
}

func (m *Miner) MineWithTask(ctx context.Context, height uint64, prevHash [32]byte, tk *task.Task, txs ...*ledger.Transaction) (*consensus.Block, error) {
	if tk == nil {
		return nil, fmt.Errorf("nil task")
	}
	if tk.Status != task.StatusAssigned {
		return nil, fmt.Errorf("task status %d, want assigned", tk.Status)
	}
	if tk.Deadline > 0 && tk.Deadline <= time.Now().Unix() {
		return nil, task.ErrTaskExpired
	}
	var p struct {
		A []uint32 `json:"a"`
		B []uint32 `json:"b"`
	}
	if err := json.Unmarshal([]byte(tk.PayloadRef), &p); err != nil {
		return nil, fmt.Errorf("parse payload: %w", err)
	}
	if len(p.A) == 0 || len(p.A) != len(p.B) {
		return nil, fmt.Errorf("bad payload")
	}
	dim := int(math.Sqrt(float64(len(p.A))))
	if dim*dim != len(p.A) {
		return nil, fmt.Errorf("payload matrix not square")
	}
	mt, err := verify.NewMatMulTask(dim, p.A, p.B)
	if err != nil {
		return nil, err
	}
	c := mt.Compute()
	if tk.Deadline > 0 && tk.Deadline <= time.Now().Unix() {
		return nil, task.ErrTaskExpired
	}
	resultHash := verify.HashResult(c)
	if err := tk.Complete(resultHash, "", nil); err != nil {
		return nil, err
	}
	if err := tk.Verify(); err != nil {
		return nil, err
	}
	pr := consensus.Proposal{
		Producer:      m.KP.Public.Bytes(),
		Tasks:         []*task.Task{tk},
		Dim:           dim,
		Transactions:  txs,
		RewardAddress: m.RewardPub,
	}
	blk, err := consensus.BuildBlock(m.Params, height, prevHash, m.blockTimestamp(), dim, pr)
	if err != nil {
		return nil, err
	}
	for nonce := uint64(0); ; nonce++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		blk.Nonce = nonce
		blk.Hash = consensus.HashBlock(blk)
		if consensus.MeetsDifficulty(blk.Hash, blk.DifficultyBits) {
			break
		}
		if nonce == ^uint64(0) {
			return nil, fmt.Errorf("nonce space exhausted")
		}
	}
	if err := consensus.SignBlock(m.KP, blk); err != nil {
		return nil, err
	}
	log.Printf("[miner] produced block height=%d dim=%d reward=%d (client task %x)", blk.Height, blk.Dim, blk.Reward, tk.ID[:4])
	return blk, nil
}
