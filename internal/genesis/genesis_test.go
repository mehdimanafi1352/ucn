package genesis

import (
	"testing"

	"github.com/ucn/ucn/internal/consensus"
)

func TestTestnetCheckpoint(t *testing.T) {
	b := BuildGenesis(Testnet)
	if err := ValidateGenesis(Testnet, b); err != nil {
		t.Fatal(err)
	}
}

func TestStagingCheckpoint(t *testing.T) {
	b := BuildGenesis(Staging)
	if err := ValidateGenesis(Staging, b); err != nil {
		t.Fatal(err)
	}
}

func TestMainnetCheckpoint(t *testing.T) {
	b := BuildGenesis(Mainnet)
	if err := ValidateGenesis(Mainnet, b); err != nil {
		t.Fatal(err)
	}
}

func TestDeterministic(t *testing.T) {
	a := BuildGenesis(Testnet)
	b := BuildGenesis(Testnet)
	if HashHex(a) != HashHex(b) {
		t.Fatal("pinned genesis changed between calls")
	}
}

func TestNetworksDifferent(t *testing.T) {
	tg := BuildGenesis(Testnet)
	sg := BuildGenesis(Staging)
	mg := BuildGenesis(Mainnet)
	if HashHex(tg) == HashHex(sg) || HashHex(sg) == HashHex(mg) || HashHex(tg) == HashHex(mg) {
		t.Fatal("network genesis must differ")
	}
}

func TestValidateGenesisRejectsTampering(t *testing.T) {
	tests := []struct {
		name string
		edit func(*consensus.Block)
	}{
		{"block hash", func(b *consensus.Block) { b.Hash[0] ^= 0xff }},
		{"state root", func(b *consensus.Block) { b.StateRoot[0] ^= 0xff }},
		{"merkle root", func(b *consensus.Block) { b.MerkleRoot[0] ^= 0xff }},
		{"height", func(b *consensus.Block) { b.Height = 1 }},
		{"reward", func(b *consensus.Block) { b.Reward = 1 }},
		{"tasks", func(b *consensus.Block) { b.Tasks = append(b.Tasks, nil) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := BuildGenesis(Testnet)
			tc.edit(b)
			if err := ValidateGenesis(Testnet, b); err == nil {
				t.Fatal("tampered genesis accepted")
			}
		})
	}
}

func TestNoPremine(t *testing.T) {
	for _, net := range []Network{Testnet, Staging, Mainnet} {
		b := BuildGenesis(net)
		if b.Reward != 0 {
			t.Fatalf("%s genesis reward must be 0, got %d", net.ChainID, b.Reward)
		}
		if len(b.Tasks) != 0 {
			t.Fatalf("%s genesis must have zero tasks", net.ChainID)
		}
	}
}

// The genesis block is pinned independently of runtime configuration.
// Node.New separately rejects consensus parameters that differ from the
// registered network parameters, so changing parameters cannot silently
// manufacture a different genesis identity.
func TestGenesisIsPinned(t *testing.T) {
	base := BuildGenesis(Testnet)
	changed := Testnet
	changed.Params.BlockReward++
	changed.Params.MaxDim++
	changed.Params.DifficultyBits++
	pinned := BuildGenesis(changed)
	if pinned.Hash != base.Hash || pinned.StateRoot != base.StateRoot || pinned.MerkleRoot != base.MerkleRoot {
		t.Fatal("runtime parameter changes must not recalculate pinned genesis")
	}
}

func TestDefaultTestnetParamsMatchGenesis(t *testing.T) {
	if consensus.DefaultTestnetParams != Testnet.Params {
		t.Fatal("default testnet consensus parameters drifted from the registered genesis")
	}
}
