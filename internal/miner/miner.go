package miner

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math"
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
}

func nextBlockTimestamp(p consensus.Params) int64 {
	now := time.Now().Unix()
	if now <= p.MedianTimePast {
		return p.MedianTimePast + 1
	}
	return now
}

func (m *Miner) MineOne(ctx context.Context, height uint64, prevHash [32]byte, dim int, txs ...*ledger.Transaction) (*consensus.Block, error) {
	n := dim
	a := make([]uint32, n*n)
	b := make([]uint32, n*n)
	buf := make([]byte, n*n*4)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	for i := 0; i < n*n; i++ {
		a[i] = uint32(buf[i*4])<<24 | uint32(buf[i*4+1])<<16 | uint32(buf[i*4+2])<<8 | uint32(buf[i*4+3])
	}
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	for i := 0; i < n*n; i++ {
		b[i] = uint32(buf[i*4])<<24 | uint32(buf[i*4+1])<<16 | uint32(buf[i*4+2])<<8 | uint32(buf[i*4+3])
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	mt, err := verify.NewMatMulTask(n, a, b)
	if err != nil {
		return nil, err
	}
	c := mt.Compute()
	resultHash := verify.HashResult(c)

	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	meta := []byte(`{"kind":"matmul","auto":true}`)
	payloadJSON, _ := json.Marshal(struct {
		A []uint32 `json:"a"`
		B []uint32 `json:"b"`
	}{a, b})
	tk, err := task.NewTask(task.TaskTypeMatMul, m.KP.Public.Bytes(), nonce, payloadJSON, meta, string(payloadJSON), "", "", time.Minute)
	if err != nil {
		return nil, err
	}
	if err := tk.Assign(m.KP.Public.Bytes()); err != nil {
		return nil, err
	}
	if err := tk.Complete(resultHash, "", nil); err != nil {
		return nil, err
	}
	if err := tk.Verify(); err != nil {
		return nil, err
	}

	rewardPub := m.RewardPub
	if len(rewardPub) == 0 {
		rewardPub = m.KP.Public.Bytes()
	}
	pr := consensus.Proposal{Producer: m.KP.Public.Bytes(), Tasks: []*task.Task{tk}, Dim: n, Transactions: txs, RewardAddress: rewardPub}
	blk, err := consensus.BuildBlock(m.Params, height, prevHash, nextBlockTimestamp(m.Params), n, pr)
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
	log.Printf("[miner] produced block height=%d dim=%d reward=%d", blk.Height, blk.Dim, blk.Reward)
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
		return nil, fmt.Errorf("task expired before computation")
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
		return nil, fmt.Errorf("task expired during computation")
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
	blk, err := consensus.BuildBlock(m.Params, height, prevHash, nextBlockTimestamp(m.Params), dim, pr)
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
