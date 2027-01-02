package genesis

import (
	"encoding/hex"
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
		{"previous hash", func(b *consensus.Block) { b.PrevHash[0] = 1 }},
		{"timestamp", func(b *consensus.Block) { b.Timestamp++ }},
		{"producer", func(b *consensus.Block) { b.Producer = []byte("other") }},
		{"tasks", func(b *consensus.Block) { b.Tasks = append(b.Tasks, nil) }},
		{"dimension", func(b *consensus.Block) { b.Dim++ }},
		{"reward", func(b *consensus.Block) { b.Reward = 1 }},
		{"transactions", func(b *consensus.Block) { b.Transactions = append(b.Transactions, nil) }},
		{"transaction root", func(b *consensus.Block) { b.TxRoot[0] = 1 }},
		{"nonce", func(b *consensus.Block) { b.Nonce++ }},
		{"difficulty", func(b *consensus.Block) { b.DifficultyBits++ }},
		{"reward address", func(b *consensus.Block) { b.RewardAddress = []byte{1} }},
		{"signature", func(b *consensus.Block) { b.Signature = []byte{1} }},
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


func TestPinnedGenesisGoldenVectors(t *testing.T) {
	tests := []struct {
		name       string
		network    Network
		hash       string
		stateRoot  string
		merkleRoot string
	}{
		{
			name: "testnet", network: Testnet,
			hash: "ba366a1c135dcb010956ed12b5de99cf9a936b0d5903ecd368be61bc21700005",
			stateRoot: "afaf76b0d51b5f42ac3a29b09e3bff83d92c6963f999d8525d9de71f0e62100f",
			merkleRoot: "f22fda29ba68db928ba81001525b220f6cd8025eea4d607123bb22bc2d5e9d0c",
		},
		{
			name: "staging", network: Staging,
			hash: "227cd3bc8de9ff6be82ab7517e4b52f16026d143a84f02014014f45e59aad86b",
			stateRoot: "7db3fd6f2199c02ef4575541b2d237d292e513147c23041e7f4f8298f889ae2c",
			merkleRoot: "52e5a2251b001902123c08a25c7ae1d4350242d638ae5fad908530525bc6e5ec",
		},
		{
			name: "mainnet", network: Mainnet,
			hash: "0d36a25d9760f0cc8f4035cb5a873b335682e4517cc9a149640b133db1212d6a",
			stateRoot: "c47e2a7a7f6588b39cf882450a42299eafd4611a5e9d66bf1e0d221ad4a285d8",
			merkleRoot: "b38d3e49f33c6fc25ea2fdc1394726581f4251cb198aae30450b4638a1e40d36",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := BuildGenesis(tc.network)
			if got := HashHex(b); got != tc.hash {
				t.Fatalf("genesis hash = %s, want %s", got, tc.hash)
			}
			if got := StateRootHex(b); got != tc.stateRoot {
				t.Fatalf("state root = %s, want %s", got, tc.stateRoot)
			}
			if got := hex.EncodeToString(b.MerkleRoot[:]); got != tc.merkleRoot {
				t.Fatalf("merkle root = %s, want %s", got, tc.merkleRoot)
			}
		})
	}
}
