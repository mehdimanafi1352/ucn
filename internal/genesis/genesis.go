package genesis

import (
	"encoding/hex"
	"fmt"

	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/task"
)

const (
	TestnetGenesisSeed = "UCN/v1/testnet-genesis-2026-11-04"
	StagingGenesisSeed = "UCN/v1/staging-genesis-2026-11-04"
	MainnetGenesisSeed = "UCN/v1/mainnet-genesis-2026-11-04"
	GenesisTimestamp   = int64(1762300000)
)

const (
	TestnetGenesisHash       = "fe11a78da8e12aa6c0efd83f9e453a450c9ec35fc7374573cdc8f5a03e5d4875"
	TestnetStateRoot         = "78598378a11cdcc47799c9f8bcfe115b9966e5713b942c84488d9e0fd7bd9183"
	TestnetMerkleRoot        = "f22fda29ba68db928ba81001525b220f6cd8025eea4d607123bb22bc2d5e9d0c"
	StagingGenesisHash       = "eb3134f74ad2c24bfee503a1bddfdf2db0bcfbc100eda3f9869038c4f05f9732"
	StagingStateRoot         = "ff63b4882c1d885785efb06667ec23b2a2eb2c7f80dc93d0eed8b4329a4390df"
	StagingMerkleRoot        = "52e5a2251b001902123c08a25c7ae1d4350242d638ae5fad908530525bc6e5ec"
	MainnetGenesisHash       = "0744633c43f27d617ada2a10f09358b5340b777526540e4a5c145508edf3e553"
	MainnetStateRoot         = "900117da4e54645ea39c995214faecb4f3edfd587f9497fa0bd6696277b9a88e"
	MainnetMerkleRoot        = "b38d3e49f33c6fc25ea2fdc1394726581f4251cb198aae30450b4638a1e40d36"
)

type Network struct {
	ChainID           string
	Timestamp         int64
	Seed              string // retained as legacy metadata; never used to derive genesis
	ExpectedHash      string
	ExpectedStateRoot string
	ExpectedMerkleRoot string
	Params            consensus.Params
	Purpose           string
}

var (
	Testnet = Network{
		ChainID: "ucn-testnet-1",
		Timestamp: GenesisTimestamp,
		Seed: TestnetGenesisSeed,
		ExpectedHash: TestnetGenesisHash,
		ExpectedStateRoot: TestnetStateRoot,
		ExpectedMerkleRoot: TestnetMerkleRoot,
		Purpose: "technical testing only; no real data",
		Params: consensus.Params{
			BlockTimeSec: 10, MatrixDimBase: 128, SpotChecks: 16,
			MaxTasksPerBlk: 100, BlockReward: 10, RewardPerTask: 1,
			HalvingInterval: 1000, DifficultyInterval: 100,
			MinDim: 64, MaxDim: 1024, DifficultyBits: 8,
		},
	}
	Staging = Network{
		ChainID: "ucn-staging-1",
		Timestamp: GenesisTimestamp,
		Seed: StagingGenesisSeed,
		ExpectedHash: StagingGenesisHash,
		ExpectedStateRoot: StagingStateRoot,
		ExpectedMerkleRoot: StagingMerkleRoot,
		Purpose: "pre-mainnet testing with realistic data; may be reset",
		Params: consensus.Params{
			BlockTimeSec: 10, MatrixDimBase: 512, SpotChecks: 32,
			MaxTasksPerBlk: 500, BlockReward: 50, RewardPerTask: 1,
			HalvingInterval: 210000, DifficultyInterval: 2016,
			MinDim: 128, MaxDim: 4096, DifficultyBits: 12,
		},
	}
	Mainnet = Network{
		ChainID: "ucn-mainnet-1",
		Timestamp: 1793832000,
		Seed: MainnetGenesisSeed,
		ExpectedHash: MainnetGenesisHash,
		ExpectedStateRoot: MainnetStateRoot,
		ExpectedMerkleRoot: MainnetMerkleRoot,
		Purpose: "production; permanent",
		Params: consensus.Params{
			BlockTimeSec: 10, MatrixDimBase: 512, SpotChecks: 32,
			MaxTasksPerBlk: 500, BlockReward: 50, RewardPerTask: 1,
			HalvingInterval: 210000, DifficultyInterval: 2016,
			MinDim: 128, MaxDim: 4096, DifficultyBits: 12,
		},
	}
)

// BuildGenesis returns the pinned genesis block. It deliberately performs no
// seed-based or parameter-based genesis calculation at node startup.
func BuildGenesis(net Network) *consensus.Block {
	return &consensus.Block{
		Height:     0,
		PrevHash:   [32]byte{},
		Timestamp:  net.Timestamp,
		Producer:   []byte("genesis"),
		Tasks:      []*task.Task{},
		Dim:        net.Params.MatrixDimBase,
		Reward:     0,
		MerkleRoot: mustDecodeHash(net.ExpectedMerkleRoot),
		StateRoot:  mustDecodeHash(net.ExpectedStateRoot),
		Hash:       mustDecodeHash(net.ExpectedHash),
	}
}

func mustDecodeHash(value string) [32]byte {
	raw, err := hex.DecodeString(value)
	if err != nil || len(raw) != 32 {
		panic("invalid pinned genesis hash constant")
	}
	var out [32]byte
	copy(out[:], raw)
	return out
}

func HashHex(b *consensus.Block) string      { return hex.EncodeToString(b.Hash[:]) }
func StateRootHex(b *consensus.Block) string { return hex.EncodeToString(b.StateRoot[:]) }

func ValidateGenesis(net Network, b *consensus.Block) error {
	if b == nil {
		return fmt.Errorf("genesis block is nil")
	}
	if HashHex(b) != net.ExpectedHash {
		return fmt.Errorf("genesis hash mismatch: got %s, want %s", HashHex(b), net.ExpectedHash)
	}
	if StateRootHex(b) != net.ExpectedStateRoot {
		return fmt.Errorf("genesis state root mismatch: got %s, want %s", StateRootHex(b), net.ExpectedStateRoot)
	}
	if hex.EncodeToString(b.MerkleRoot[:]) != net.ExpectedMerkleRoot {
		return fmt.Errorf("genesis merkle root mismatch")
	}
	if b.Height != 0 || b.PrevHash != ([32]byte{}) ||
		b.Timestamp != net.Timestamp || string(b.Producer) != "genesis" ||
		len(b.Tasks) != 0 || b.Dim != net.Params.MatrixDimBase ||
		b.Reward != 0 || len(b.Transactions) != 0 ||
		b.TxRoot != ([32]byte{}) || b.Nonce != 0 ||
		b.DifficultyBits != 0 || len(b.RewardAddress) != 0 ||
		len(b.Signature) != 0 {
		return fmt.Errorf("invalid pinned genesis contents")
	}
	return nil
}

func NetworkByChainID(chainID string) (Network, error) {
	switch chainID {
	case Testnet.ChainID:
		return Testnet, nil
	case Staging.ChainID:
		return Staging, nil
	case Mainnet.ChainID:
		return Mainnet, nil
	default:
		return Network{}, fmt.Errorf("unknown chain id: %s", chainID)
	}
}
