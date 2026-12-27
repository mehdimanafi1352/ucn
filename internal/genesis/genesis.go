package genesis

import (
	"crypto/sha3"
	"encoding/hex"
	"fmt"

	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/task"
)

const (
	TestnetGenesisSeed = "UCN/v1/testnet-genesis-2026-11-04"
	StagingGenesisSeed = "UCN/v1/staging-genesis-2026-11-04"
	MainnetGenesisSeed = "UCN/v1/mainnet-genesis-2026-11-04"
	GenesisTimestamp   = int64(1762300000)
)

const (
	TestnetGenesisHash = "ece2ce9bff27763150e237307977d036067f1afc1d78b7f04a56a0ed07fecbbe"
	TestnetStateRoot   = "a0162aa520e71e72344bed4193a5e07ad074e5c1c01926ea0230078e5d3549c4"
	StagingGenesisHash = "25449a9ee41a6f8860acb074c999dde6d7332bebff21c997936957b13868e908"
	StagingStateRoot   = "9b26a728f40fff0f1809245dd33f38603707f83dce057c1e442a72842b5a5bf5"
	MainnetGenesisHash = "30b12d2bec212acd9f789b3b6ea00c8793229589e9d6c52feff0c6dbd36f6fc0"
	MainnetStateRoot   = "b9633ffbfc584552dbe903685eacc692f7a863a7d0db8148a783c64a793808f8"
)

type Network struct {
	ChainID           string
	Timestamp         int64
	Seed              string
	ExpectedHash      string
	ExpectedStateRoot string
	Params            consensus.Params
	Purpose           string
}

var (
	Testnet = Network{
		ChainID:           "ucn-testnet-1",
		Timestamp:         1762300000,
		Seed:              TestnetGenesisSeed,
		ExpectedHash:      TestnetGenesisHash,
		ExpectedStateRoot: TestnetStateRoot,
		Purpose:           "technical testing only; no real data",
		Params: consensus.Params{
			BlockTimeSec:       10,
			MatrixDimBase:      128,
			SpotChecks:         16,
			MaxTasksPerBlk:     100,
			BlockReward:        10,
			RewardPerTask:      1,
			HalvingInterval:    1000,
			DifficultyInterval: 100,
			MinDim:             64,
			MaxDim:             1024,
			DifficultyBits:     8,
		},
	}
	Staging = Network{
		ChainID:           "ucn-staging-1",
		Timestamp:         1762300000,
		Seed:              StagingGenesisSeed,
		ExpectedHash:      StagingGenesisHash,
		ExpectedStateRoot: StagingStateRoot,
		Purpose:           "pre-mainnet testing with realistic data; may be reset",
		Params: consensus.Params{
			BlockTimeSec:       10,
			MatrixDimBase:      512,
			SpotChecks:         32,
			MaxTasksPerBlk:     500,
			BlockReward:        50,
			RewardPerTask:      1,
			HalvingInterval:    210000,
			DifficultyInterval: 2016,
			MinDim:             128,
			MaxDim:             4096,
			DifficultyBits:     12,
		},
	}
	Mainnet = Network{
		ChainID:           "ucn-mainnet-1",
		Timestamp:         1793832000,
		Seed:              MainnetGenesisSeed,
		ExpectedHash:      MainnetGenesisHash,
		ExpectedStateRoot: MainnetStateRoot,
		Purpose:           "production; permanent",
		Params: consensus.Params{
			BlockTimeSec:       10,
			MatrixDimBase:      512,
			SpotChecks:         32,
			MaxTasksPerBlk:     500,
			BlockReward:        50,
			RewardPerTask:      1,
			HalvingInterval:    210000,
			DifficultyInterval: 2016,
			MinDim:             128,
			MaxDim:             4096,
			DifficultyBits:     12,
		},
	}
)

func BuildGenesis(net Network) *consensus.Block {
	seedInput := fmt.Sprintf("%s|%s|%d|%d", net.ChainID, net.Seed, net.Params.MatrixDimBase, net.Timestamp)
	h := sha3.Sum256([]byte(seedInput))
	b := &consensus.Block{
		Height:    0,
		PrevHash:  [32]byte{},
		Timestamp: net.Timestamp,
		Producer:  []byte("genesis"),
		Tasks:     []*task.Task{},
		Dim:       net.Params.MatrixDimBase,
		Reward:    0,
	}
	b.MerkleRoot = crypto.SHA3_256([]byte("genesis-merkle|" + net.ChainID))
	b.StateRoot = h
	b.Hash = crypto.SHA3_256(append(append([]byte(net.ChainID), h[:]...), crypto.Uint64ToBytes(uint64(net.Timestamp))...))
	return b
}

func HashHex(b *consensus.Block) string      { return hex.EncodeToString(b.Hash[:]) }
func StateRootHex(b *consensus.Block) string { return hex.EncodeToString(b.StateRoot[:]) }

func ValidateGenesis(net Network, b *consensus.Block) error {
	if HashHex(b) != net.ExpectedHash {
		return fmt.Errorf("genesis hash mismatch: got %s, want %s", HashHex(b), net.ExpectedHash)
	}
	if StateRootHex(b) != net.ExpectedStateRoot {
		return fmt.Errorf("genesis state root mismatch: got %s, want %s", StateRootHex(b), net.ExpectedStateRoot)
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
