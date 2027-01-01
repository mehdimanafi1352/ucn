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
			hash: "fe11a78da8e12aa6c0efd83f9e453a450c9ec35fc7374573cdc8f5a03e5d4875",
			stateRoot: "78598378a11cdcc47799c9f8bcfe115b9966e5713b942c84488d9e0fd7bd9183",
			merkleRoot: "f22fda29ba68db928ba81001525b220f6cd8025eea4d607123bb22bc2d5e9d0c",
		},
		{
			name: "staging", network: Staging,
			hash: "eb3134f74ad2c24bfee503a1bddfdf2db0bcfbc100eda3f9869038c4f05f9732",
			stateRoot: "ff63b4882c1d885785efb06667ec23b2a2eb2c7f80dc93d0eed8b4329a4390df",
			merkleRoot: "52e5a2251b001902123c08a25c7ae1d4350242d638ae5fad908530525bc6e5ec",
		},
		{
			name: "mainnet", network: Mainnet,
			hash: "0744633c43f27d617ada2a10f09358b5340b777526540e4a5c145508edf3e553",
			stateRoot: "900117da4e54645ea39c995214faecb4f3edfd587f9497fa0bd6696277b9a88e",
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
