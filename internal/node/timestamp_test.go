package node

import (
	"testing"
	"time"

	"github.com/ucn/ucn/internal/consensus"
)

func TestValidateBlockTimestampUsesMedianTimePast(t *testing.T) {
	now := time.Unix(10_000, 0)
	recent := []*consensus.Block{
		{Timestamp: 100},
		{Timestamp: 300},
		{Timestamp: 200},
	}
	if err := validateBlockTimestamp(200, recent, now); err == nil {
		t.Fatal("timestamp equal to median-time-past was accepted")
	}
	if err := validateBlockTimestamp(201, recent, now); err != nil {
		t.Fatalf("timestamp above median-time-past rejected: %v", err)
	}
}

func TestValidateBlockTimestampRejectsExcessiveFutureDrift(t *testing.T) {
	now := time.Unix(10_000, 0)
	future := now.Add(maxFutureBlockDrift).Unix() + 1
	if err := validateBlockTimestamp(future, nil, now); err == nil {
		t.Fatal("excessively future-dated block accepted")
	}
	if err := validateBlockTimestamp(0, nil, now); err == nil {
		t.Fatal("zero block timestamp accepted")
	}
}
