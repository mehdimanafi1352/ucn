package genesis

import (
	"testing"

	"github.com/ucn/ucn/internal/consensus"
)

func TestTestnetCheckpoint(t *testing.T) {
	b := BuildGenesis(Testnet)
	if HashHex(b) != TestnetGenesisHash {
		t.Fatalf("testnet hash mismatch: got %s, want %s", HashHex(b), TestnetGenesisHash)
	}
	if StateRootHex(b) != TestnetStateRoot {
		t.Fatalf("testnet state root mismatch: got %s, want %s", StateRootHex(b), TestnetStateRoot)
	}
}

func TestStagingCheckpoint(t *testing.T) {
	b := BuildGenesis(Staging)
	if HashHex(b) != StagingGenesisHash {
		t.Fatalf("staging hash mismatch: got %s, want %s", HashHex(b), StagingGenesisHash)
	}
	if StateRootHex(b) != StagingStateRoot {
		t.Fatalf("staging state root mismatch: got %s, want %s", StateRootHex(b), StagingStateRoot)
	}
}

func TestMainnetCheckpoint(t *testing.T) {
	b := BuildGenesis(Mainnet)
	if HashHex(b) != MainnetGenesisHash {
		t.Fatalf("mainnet hash mismatch: got %s, want %s", HashHex(b), MainnetGenesisHash)
	}
	if StateRootHex(b) != MainnetStateRoot {
		t.Fatalf("mainnet state root mismatch: got %s, want %s", StateRootHex(b), MainnetStateRoot)
	}
}

func TestDeterministic(t *testing.T) {
	a := BuildGenesis(Testnet)
	b := BuildGenesis(Testnet)
	if HashHex(a) != HashHex(b) {
		t.Fatal("genesis not deterministic")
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

func TestValidateGenesis(t *testing.T) {
	if err := ValidateGenesis(Testnet, BuildGenesis(Testnet)); err != nil {
		t.Fatal(err)
	}
	if err := ValidateGenesis(Staging, BuildGenesis(Staging)); err != nil {
		t.Fatal(err)
	}
	if err := ValidateGenesis(Mainnet, BuildGenesis(Mainnet)); err != nil {
		t.Fatal(err)
	}
}

func TestValidateGenesisRejectsTampered(t *testing.T) {
	b := BuildGenesis(Testnet)
	b.Hash[0] ^= 0xFF
	if err := ValidateGenesis(Testnet, b); err == nil {
		t.Fatal("tampered genesis accepted")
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
func TestGenesisIdentityBindsConsensusParameters(t *testing.T) {
	base := BuildGenesis(Testnet)
	mutations := []struct {
		name string
		edit func(*Network)
	}{
		{name: "block reward", edit: func(n *Network) { n.Params.BlockReward++ }},
		{name: "maximum dimension", edit: func(n *Network) { n.Params.MaxDim++ }},
		{name: "difficulty bits", edit: func(n *Network) { n.Params.DifficultyBits++ }},
		{name: "task capacity", edit: func(n *Network) { n.Params.MaxTasksPerBlk++ }},
		{name: "difficulty interval", edit: func(n *Network) { n.Params.DifficultyInterval++ }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			changed := Testnet
			tc.edit(&changed)
			if got := BuildGenesis(changed).Hash; got == base.Hash {
				t.Fatal("genesis identity did not change with consensus parameters")
			}
		})
	}
}

func TestDefaultTestnetParamsMatchGenesis(t *testing.T) {
	if consensus.DefaultTestnetParams != Testnet.Params {
		t.Fatal("default testnet consensus parameters drifted from the registered genesis")
	}
}
