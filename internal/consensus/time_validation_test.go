package consensus

import (
	"errors"
	"testing"
	"time"
)

func TestMedianTimePastUsesLatestElevenBlocks(t *testing.T) {
	blocks := make([]*Block, 12)
	for i := range blocks {
		blocks[i] = &Block{Timestamp: int64(i + 1)}
	}
	if got := MedianTimePast(blocks); got != 7 {
		t.Fatalf("got median time %d, want 7", got)
	}
}

func TestValidateBlockRejectsTimestampAtMedianTimePast(t *testing.T) {
	params := Params{MedianTimePast: 100}
	block := &Block{Height: 1, PrevHash: [32]byte{1}, Timestamp: 100}
	err := ValidateBlock(params, block, block.PrevHash, 1, nil, "ucn-testnet-1")
	if !errors.Is(err, ErrInvalidTimestamp) {
		t.Fatalf("got %v, want ErrInvalidTimestamp", err)
	}
}

func TestValidateBlockRejectsTimestampTooFarAhead(t *testing.T) {
	params := Params{}
	block := &Block{
		Height:    1,
		PrevHash:  [32]byte{1},
		Timestamp: time.Now().Add(MaxFutureDrift + time.Minute).Unix(),
	}
	err := ValidateBlock(params, block, block.PrevHash, 1, nil, "ucn-testnet-1")
	if !errors.Is(err, ErrFutureTimestamp) {
		t.Fatalf("got %v, want ErrFutureTimestamp", err)
	}
}
