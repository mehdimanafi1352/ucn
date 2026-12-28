package genesis

import (
	"crypto/sha3"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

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
	TestnetGenesisHash = "fe11a78da8e12aa6c0efd83f9e453a450c9ec35fc7374573cdc8f5a03e5d4875"
	TestnetStateRoot   = "78598378a11cdcc47799c9f8bcfe115b9966e5713b942c84488d9e0fd7bd9183"
	StagingGenesisHash = "eb3134f74ad2c24bfee503a1bddfdf2db0bcfbc100eda3f9869038c4f05f9732"
	StagingStateRoot   = "ff63b4882c1d885785efb06667ec23b2a2eb2c7f80dc93d0eed8b4329a4390df"
	MainnetGenesisHash = "0744633c43f27d617ada2a10f09358b5340b777526540e4a5c145508edf3e553"
	MainnetStateRoot   = "900117da4e54645ea39c995214faecb4f3edfd587f9497fa0bd6696277b9a88e"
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
	type consensusIdentity struct {
		ProtocolVersion            uint32
		BlockTimeSec               int64
		MatrixDimBase              int
		SpotChecks                 int
		MaxTasksPerBlk             int
		BlockReward                uint64
		RewardPerTask              uint64
		HalvingInterval            uint64
		DifficultyInterval         uint64
		MinDim                     int
		MaxDim                     int
		DifficultyBits             uint8
		MaxBlockBytes              int
		MaxTransactionsPerBlock    int
		MaxCommitmentNonceBytes    int
		MedianTimePastWindow       int
		MaxFutureDriftSeconds      int64
	}
	identity := consensusIdentity{
		ProtocolVersion:         consensus.ConsensusProtocolVersion,
		BlockTimeSec:            net.Params.BlockTimeSec,
		MatrixDimBase:           net.Params.MatrixDimBase,
		SpotChecks:              net.Params.SpotChecks,
		MaxTasksPerBlk:          net.Params.MaxTasksPerBlk,
		BlockReward:             net.Params.BlockReward,
		RewardPerTask:           net.Params.RewardPerTask,
		HalvingInterval:         net.Params.HalvingInterval,
		DifficultyInterval:      net.Params.DifficultyInterval,
		MinDim:                  net.Params.MinDim,
		MaxDim:                  net.Params.MaxDim,
		DifficultyBits:          net.Params.DifficultyBits,
		MaxBlockBytes:           consensus.MaxBlockBytes,
		MaxTransactionsPerBlock: consensus.MaxTransactionsPerBlock,
		MaxCommitmentNonceBytes: crypto.MaxCommitmentNonceBytes,
		MedianTimePastWindow:    consensus.MedianTimePastWindow,
		MaxFutureDriftSeconds:   int64(consensus.MaxFutureDrift / time.Second),
	}
	paramsJSON, _ := json.Marshal(identity)
	seedInput := fmt.Sprintf("UCN/genesis/v2|%s|%s|%d|%s", net.ChainID, net.Seed, net.Timestamp, paramsJSON)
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
