package consensus

import "testing"

func TestMeetsDifficulty(t *testing.T) {
	var h [32]byte
	if !MeetsDifficulty(h, 12) {
		t.Fatal("zero hash must satisfy 12 leading zero bits")
	}
	h[0] = 0x0f
	if !MeetsDifficulty(h, 4) {
		t.Fatal("0x0f must satisfy four leading zero bits")
	}
	if MeetsDifficulty(h, 5) {
		t.Fatal("0x0f must not satisfy five leading zero bits")
	}
	h[0] = 0x10
	if MeetsDifficulty(h, 4) {
		t.Fatal("0x10 must not satisfy four leading zero bits")
	}
}

func TestNextDifficultyBitsRetargetsWithinBounds(t *testing.T) {
	p := Params{BlockTimeSec: 10, DifficultyInterval: 4, DifficultyBits: 8}
	blocks := []*Block{
		{Timestamp: 100, DifficultyBits: 8},
		{Timestamp: 105, DifficultyBits: 8},
		{Timestamp: 110, DifficultyBits: 8},
		{Timestamp: 115, DifficultyBits: 8},
	}
	if got := NextDifficultyBits(p, 4, blocks); got != 9 {
		t.Fatalf("fast chain: got %d bits, want 9", got)
	}
	for i := range blocks {
		blocks[i].Timestamp = int64(100 + i*30)
	}
	if got := NextDifficultyBits(p, 4, blocks); got != 7 {
		t.Fatalf("slow chain: got %d bits, want 7", got)
	}
	if got := NextDifficultyBits(p, 3, blocks); got != 8 {
		t.Fatalf("non-boundary height: got %d bits, want 8", got)
	}
}

func TestValidateParamsRejectsInvalidConsensusIntervals(t *testing.T) {
	params := DefaultTestnetParams
	params.HalvingInterval = 0
	if err := ValidateParams(params); err == nil {
		t.Fatal("zero halving interval was accepted")
	}
	params = DefaultTestnetParams
	params.DifficultyInterval = 0
	if err := ValidateParams(params); err == nil {
		t.Fatal("zero difficulty interval was accepted")
	}
}
