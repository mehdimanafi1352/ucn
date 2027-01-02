package genesis

import (
	"encoding/hex"
	"fmt"

	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/task"
)

// GenesisSeed is the declared 256-bit all-ones input. Network IDs, timestamps,
// and consensus parameters domain-separate the three resulting genesis hashes.
const (
	GenesisSeed        = "1111111111111111111111111111111111111111111111111111111111111111"
	TestnetGenesisSeed = GenesisSeed
	StagingGenesisSeed = GenesisSeed
	MainnetGenesisSeed = GenesisSeed
	GenesisTimestamp   = int64(1762300000)
)

const (
	TestnetGenesisHash       = "ba366a1c135dcb010956ed12b5de99cf9a936b0d5903ecd368be61bc21700005"
	TestnetStateRoot         = "afaf76b0d51b5f42ac3a29b09e3bff83d92c6963f999d8525d9de71f0e62100f"
	TestnetMerkleRoot        = "f22fda29ba68db928ba81001525b220f6cd8025eea4d607123bb22bc2d5e9d0c"
	StagingGenesisHash       = "227cd3bc8de9ff6be82ab7517e4b52f16026d143a84f02014014f45e59aad86b"
	StagingStateRoot         = "7db3fd6f2199c02ef4575541b2d237d292e513147c23041e7f4f8298f889ae2c"
	StagingMerkleRoot        = "52e5a2251b001902123c08a25c7ae1d4350242d638ae5fad908530525bc6e5ec"
	MainnetGenesisHash       = "0d36a25d9760f0cc8f4035cb5a873b335682e4517cc9a149640b133db1212d6a"
	MainnetStateRoot         = "c47e2a7a7f6588b39cf882450a42299eafd4611a5e9d66bf1e0d221ad4a285d8"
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
