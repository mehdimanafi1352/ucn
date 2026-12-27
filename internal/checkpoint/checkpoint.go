package checkpoint

import (
	"errors"
	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/crypto"
)

const Interval uint64 = 100

type Checkpoint struct {
	Height    uint64   `json:"height"`
	BlockHash [32]byte `json:"block_hash"`
	StateRoot [32]byte `json:"state_root"`
	PrevHash  [32]byte `json:"prev_hash"`
	ChainID   string   `json:"chain_id"`
	Timestamp int64    `json:"timestamp"`
}

func IsCheckpointHeight(h uint64) bool {
	return h != 0 && h%Interval == 0
}

func FromBlock(b *consensus.Block, chainID string, prev [32]byte) *Checkpoint {
	return &Checkpoint{
		Height:    b.Height,
		BlockHash: b.Hash,
		StateRoot: b.StateRoot,
		PrevHash:  prev,
		ChainID:   chainID,
		Timestamp: b.Timestamp,
	}
}

func (c *Checkpoint) Validate(chainID string, expectedPrev [32]byte) error {
	if c.ChainID != chainID {
		return errors.New("checkpoint: chain id mismatch")
	}
	if c.PrevHash != expectedPrev {
		return errors.New("checkpoint: prev hash mismatch")
	}
	return nil
}

func (c *Checkpoint) Hash() [32]byte {
	buf := make([]byte, 0, 8+32+32+32+len(c.ChainID)+8)
	buf = append(buf, crypto.Uint64ToBytes(c.Height)...)
	buf = append(buf, c.BlockHash[:]...)
	buf = append(buf, c.StateRoot[:]...)
	buf = append(buf, c.PrevHash[:]...)
	buf = append(buf, []byte(c.ChainID)...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(c.Timestamp))...)
	return crypto.SHA3_256(buf)
}
