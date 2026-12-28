package consensus

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/task"
	"github.com/ucn/ucn/internal/verify"
)

const (
	ConsensusProtocolVersion uint32 = 2
	MaxBlockBytes = 4 << 20
	MaxBlockSignatureBytes = 8 << 10
	MaxTransactionsPerBlock = 1000
	MedianTimePastWindow = 11
)

type Params struct {
	BlockTimeSec       int64
	MatrixDimBase      int
	SpotChecks         int
	MaxTasksPerBlk     int
	BlockReward        uint64
	RewardPerTask      uint64
	HalvingInterval    uint64
	DifficultyInterval uint64
	MinDim             int
	MaxDim             int
	DifficultyBits     uint8
	MedianTimePast     int64
}

var DefaultTestnetParams = Params{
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
}

func ValidateParams(p Params) error {
	if p.BlockTimeSec <= 0 {
		return errors.New("consensus: block time must be positive")
	}
	if p.HalvingInterval == 0 {
		return errors.New("consensus: halving interval must be positive")
	}
	if p.DifficultyInterval == 0 {
		return errors.New("consensus: difficulty interval must be positive")
	}
	if p.MinDim <= 0 || p.MaxDim < p.MinDim {
		return errors.New("consensus: invalid dimension bounds")
	}
	if p.MatrixDimBase < p.MinDim || p.MatrixDimBase > p.MaxDim {
		return errors.New("consensus: base dimension is outside configured bounds")
	}
	if p.MaxTasksPerBlk < 0 || p.SpotChecks < 0 {
		return errors.New("consensus: negative task or spot-check limit")
	}
	return nil
}

type Block struct {
	Height         uint64
	PrevHash       [32]byte
	Timestamp      int64
	Producer       []byte
	Tasks          []*task.Task
	MerkleRoot     [32]byte
	StateRoot      [32]byte
	Dim            int
	Reward         uint64
	Transactions   []*ledger.Transaction `json:"transactions,omitempty"`
	TxRoot         [32]byte
	Nonce          uint64
	DifficultyBits uint8
	RewardAddress  []byte `json:"reward_address,omitempty"`
	Hash           [32]byte
	Signature      []byte
}

type Proposal struct {
	Producer      []byte
	Tasks         []*task.Task
	Dim           int
	Transactions  []*ledger.Transaction
	RewardAddress []byte
}

var (
	ErrNoValidTasks       = errors.New("consensus: no valid tasks")
	ErrWrongPrevHash      = errors.New("consensus: wrong prev hash")
	ErrHeightMismatch     = errors.New("consensus: height mismatch")
	ErrInvalidSignature   = errors.New("consensus: invalid producer signature")
	ErrTaskNotVerified    = errors.New("consensus: task not verified")
	ErrInvalidProofOfWork = errors.New("consensus: invalid proof of work")
	ErrInvalidTimestamp  = errors.New("consensus: invalid block timestamp")
	ErrFutureTimestamp   = errors.New("consensus: block timestamp too far in the future")
	ErrBlockTooLarge     = errors.New("consensus: block exceeds maximum encoded size")
	ErrExpiredTaskInBlock = errors.New("consensus: block includes a task after its deadline")
	ErrInvalidTransaction = errors.New("consensus: invalid transaction")
)

func RewardAt(p Params, height uint64, taskCount int) uint64 {
	if p.HalvingInterval == 0 {
		return 0
	}
	halvings := height / p.HalvingInterval
	if halvings >= 64 {
		return 0
	}
	base := p.BlockReward + p.RewardPerTask*uint64(taskCount)
	return base >> halvings
}

func NextDifficultyDim(p Params, height uint64, recentBlocks []*Block, prevDim int) int {
	if prevDim == 0 {
		prevDim = p.MatrixDimBase
	}
	if height == 0 || height%p.DifficultyInterval != 0 || len(recentBlocks) < 2 {
		return prevDim
	}
	n := len(recentBlocks)
	if n > int(p.DifficultyInterval) {
		n = int(p.DifficultyInterval)
	}
	span := recentBlocks[len(recentBlocks)-1].Timestamp - recentBlocks[len(recentBlocks)-n].Timestamp
	if span <= 0 {
		return prevDim
	}
	avg := float64(span) / float64(n-1)
	ratio := avg / float64(p.BlockTimeSec)
	newDim := int(math.Round(float64(prevDim) * math.Sqrt(ratio)))
	if newDim < p.MinDim {
		newDim = p.MinDim
	}
	if newDim > p.MaxDim {
		newDim = p.MaxDim
	}
	return newDim
}

// NextDifficultyBits retargets PoW difficulty once per adjustment window.
// It changes by at most one bit per window to avoid abrupt difficulty swings.
// recentBlocks must be the canonical chain ending at the parent of height.
func NextDifficultyBits(p Params, height uint64, recentBlocks []*Block) uint8 {
	previous := p.DifficultyBits
	if len(recentBlocks) > 0 && recentBlocks[len(recentBlocks)-1] != nil &&
		recentBlocks[len(recentBlocks)-1].DifficultyBits != 0 {
		previous = recentBlocks[len(recentBlocks)-1].DifficultyBits
	}
	if p.DifficultyInterval < 2 || height == 0 || height%p.DifficultyInterval != 0 {
		return previous
	}
	window := int(p.DifficultyInterval)
	if len(recentBlocks) < window {
		return previous
	}
	start := recentBlocks[len(recentBlocks)-window]
	end := recentBlocks[len(recentBlocks)-1]
	if start == nil || end == nil || end.Timestamp <= start.Timestamp {
		return previous
	}
	target := float64(p.BlockTimeSec) * float64(window-1)
	actual := float64(end.Timestamp - start.Timestamp)
	// Use a dead band to avoid oscillation from normal timestamp variance.
	if actual < target*0.75 && previous < 240 {
		return previous + 1
	}
	if actual > target*1.50 && previous > 1 {
		return previous - 1
	}
	return previous
}

// MaxFutureDrift bounds how far a block timestamp may be ahead of a
// validating node's clock. Median-time-past is deterministic across peers.
const MaxFutureDrift = 2 * time.Hour

// MedianTimePast returns the median timestamp of the most recent 11 blocks.
func MedianTimePast(recentBlocks []*Block) int64 {
	if len(recentBlocks) == 0 {
		return 0
	}
	start := len(recentBlocks) - MedianTimePastWindow
	if start < 0 {
		start = 0
	}
	timestamps := make([]int64, 0, len(recentBlocks)-start)
	for _, b := range recentBlocks[start:] {
		if b != nil {
			timestamps = append(timestamps, b.Timestamp)
		}
	}
	if len(timestamps) == 0 {
		return 0
	}
	sort.Slice(timestamps, func(i, j int) bool { return timestamps[i] < timestamps[j] })
	return timestamps[len(timestamps)/2]
}

func BuildBlock(p Params, height uint64, prevHash [32]byte, timestamp int64, dim int, pr Proposal) (*Block, error) {
	if err := ValidateParams(p); err != nil {
		return nil, err
	}
	if len(pr.Tasks) == 0 && len(pr.Transactions) == 0 {
		return nil, ErrNoValidTasks
	}
	for i, tx := range pr.Transactions {
		if tx == nil {
			return nil, fmt.Errorf("nil transaction at index %d", i)
		}
	}
	if len(pr.Tasks) > p.MaxTasksPerBlk {
		return nil, fmt.Errorf("too many tasks")
	}
	tasks := make([]*task.Task, len(pr.Tasks))
	for i, t := range pr.Tasks {
		if t == nil {
			return nil, fmt.Errorf("nil task at index %d", i)
		}
		if t.Status != task.StatusVerified {
			return nil, fmt.Errorf("%w: %x", ErrTaskNotVerified, t.ID[:4])
		}
		tasks[i] = t
	}
	sort.Slice(tasks, func(i, j int) bool {
		for k := 0; k < 32; k++ {
			if tasks[i].ID[k] != tasks[j].ID[k] {
				return tasks[i].ID[k] < tasks[j].ID[k]
			}
		}
		return false
	})
	allTxs := append([]*ledger.Transaction(nil), pr.Transactions...)
	if len(allTxs) > MaxTransactionsPerBlock {
		allTxs = allTxs[:MaxTransactionsPerBlock]
	}
	b := &Block{
		Height: height, PrevHash: prevHash, Timestamp: timestamp,
		Producer: append([]byte(nil), pr.Producer...), Dim: dim,
		DifficultyBits: p.DifficultyBits, RewardAddress: append([]byte(nil), pr.RewardAddress...),
	}
	buildCandidate := func(candidateTasks []*task.Task, candidateTxs []*ledger.Transaction) (bool, error) {
		b.Tasks = candidateTasks
		b.Transactions = candidateTxs
		b.Reward = RewardAt(p, height, len(candidateTasks))
		b.MerkleRoot = merkleRoot(candidateTasks)
		b.TxRoot = transactionRoot(candidateTxs)
		b.StateRoot = stateRoot(candidateTasks, b.TxRoot)
		b.Hash = blockHash(b)
		encoded, err := json.Marshal(b)
		if err != nil {
			return false, fmt.Errorf("encode block: %w", err)
		}
		return len(encoded)+MaxBlockSignatureBytes <= MaxBlockBytes, nil
	}
	fitTransactions := func(candidateTasks []*task.Task) ([]*ledger.Transaction, bool, error) {
		lo, hi := 0, len(allTxs)
		for lo < hi {
			mid := lo + (hi-lo+1)/2
			fits, err := buildCandidate(candidateTasks, allTxs[:mid])
			if err != nil {
				return nil, false, err
			}
			if fits {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		selected := allTxs[:lo]
		fits, err := buildCandidate(candidateTasks, selected)
		return selected, fits, err
	}

	// Preserve all tasks first, then include the largest transaction prefix.
	txs, fits, err := fitTransactions(tasks)
	if err != nil {
		return nil, err
	}
	if !fits {
		// If tasks alone exceed the budget, keep the largest deterministic
		// task prefix that fits, then refill the remaining space with txs.
		lo, hi := 0, len(tasks)
		for lo < hi {
			mid := lo + (hi-lo+1)/2
			fits, err := buildCandidate(tasks[:mid], nil)
			if err != nil {
				return nil, err
			}
			if fits {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		tasks = tasks[:lo]
		txs, fits, err = fitTransactions(tasks)
		if err != nil {
			return nil, err
		}
	}
	if !fits || (len(tasks) == 0 && len(txs) == 0) {
		return nil, ErrBlockTooLarge
	}
	if _, err := buildCandidate(tasks, txs); err != nil {
		return nil, err
	}
	return b, nil
}

func SignBlock(kp *crypto.MLDSAKeyPair, b *Block) error {
	sig, err := crypto.MLDSA65Sign(kp, b.Hash[:], "ucn/block/v2")
	if err != nil {
		return err
	}
	b.Signature = sig
	encoded, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("encode signed block: %w", err)
	}
	if len(encoded) > MaxBlockBytes {
		return ErrBlockTooLarge
	}
	return nil
}

func ValidateBlock(p Params, b *Block, expectedPrev [32]byte, expectedHeight uint64, producerPub []byte, chainID string) error {
	if b.Height != expectedHeight {
		return ErrHeightMismatch
	}
	if b.PrevHash != expectedPrev {
		return ErrWrongPrevHash
	}
	if b.Timestamp <= 0 || b.Timestamp <= p.MedianTimePast {
		return fmt.Errorf("%w: timestamp=%d median_time_past=%d", ErrInvalidTimestamp, b.Timestamp, p.MedianTimePast)
	}
	if b.Timestamp > time.Now().Add(MaxFutureDrift).Unix() {
		return fmt.Errorf("%w: timestamp=%d", ErrFutureTimestamp, b.Timestamp)
	}
	if b.DifficultyBits != p.DifficultyBits {
		return fmt.Errorf("unexpected difficulty: got %d want %d", b.DifficultyBits, p.DifficultyBits)
	}
	if len(b.Transactions) > MaxTransactionsPerBlock {
		return fmt.Errorf("too many transactions: got %d maximum %d", len(b.Transactions), MaxTransactionsPerBlock)
	}
	encodedBlock, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("encode block: %w", err)
	}
	if len(encodedBlock) > MaxBlockBytes {
		return ErrBlockTooLarge
	}
	if len(b.Transactions) > 1000 {
		return fmt.Errorf("too many transactions")
	}
	for i, tx := range b.Transactions {
		if tx == nil {
			return fmt.Errorf("%w: nil transaction at index %d", ErrInvalidTransaction, i)
		}
	}
	seenTasks := make(map[[32]byte]bool, len(b.Tasks))
	for _, t := range b.Tasks {
		if t == nil {
			return fmt.Errorf("nil task in block")
		}
		if seenTasks[t.ID] {
			return fmt.Errorf("duplicate task %x in block", t.ID[:4])
		}
		seenTasks[t.ID] = true
	}
	if len(b.Tasks) > p.MaxTasksPerBlk {
		return fmt.Errorf("too many tasks")
	}
	if b.Dim < p.MinDim || b.Dim > p.MaxDim {
		return fmt.Errorf("matrix dimension %d outside consensus bounds [%d,%d]", b.Dim, p.MinDim, p.MaxDim)
	}
	if len(b.Tasks) == 0 && len(b.Transactions) == 0 {
		return ErrNoValidTasks
	}
	if b.MerkleRoot != merkleRoot(b.Tasks) {
		return fmt.Errorf("task merkle root mismatch")
	}
	txRoot := transactionRoot(b.Transactions)
	if b.TxRoot != txRoot {
		return fmt.Errorf("transaction root mismatch")
	}
	if b.StateRoot != stateRoot(b.Tasks, txRoot) {
		return fmt.Errorf("state root mismatch")
	}
	if b.Reward != RewardAt(p, b.Height, len(b.Tasks)) {
		return fmt.Errorf("invalid block reward")
	}
	if b.Hash != blockHash(b) {
		return fmt.Errorf("block hash mismatch")
	}
	if !MeetsDifficulty(b.Hash, b.DifficultyBits) {
		return ErrInvalidProofOfWork
	}
	// Authenticate the producer before performing expensive task verification.
	if len(b.Signature) == 0 || !bytesEqual(b.Producer, producerPub) {
		return ErrInvalidSignature
	}
	pub, err := crypto.MLDSA65PublicKeyFromBytes(producerPub)
	if err != nil {
		return fmt.Errorf("producer pubkey: %w", err)
	}
	if err := crypto.MLDSA65Verify(pub, b.Hash[:], b.Signature, "ucn/block/v2"); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}
	if len(b.RewardAddress) == 0 {
		return fmt.Errorf("missing reward address")
	}
	if _, err := crypto.MLDSA65PublicKeyFromBytes(b.RewardAddress); err != nil {
		return fmt.Errorf("invalid reward address: %w", err)
	}
	for i, tx := range b.Transactions {
		if err := ledger.ValidateTransaction(tx, chainID); err != nil {
			return fmt.Errorf("%w at index %d: %v", ErrInvalidTransaction, i, err)
		}
	}
	for _, t := range b.Tasks {
		if t.Deadline > 0 && b.Timestamp >= t.Deadline {
			return fmt.Errorf("%w: task %x deadline=%d block_time=%d", ErrExpiredTaskInBlock, t.ID[:4], t.Deadline, b.Timestamp)
		}
		if err := verify.VerifyTask(t); err != nil {
			return fmt.Errorf("task %x: %w", t.ID[:4], err)
		}
	}
	return nil
}

func MeetsDifficulty(hash [32]byte, bits uint8) bool {
	full := int(bits / 8)
	rem := bits % 8
	for i := 0; i < full; i++ {
		if hash[i] != 0 {
			return false
		}
	}
	if rem != 0 && (hash[full]>>(8-rem)) != 0 {
		return false
	}
	return true
}

func VerifyBlockCommitments(b *Block) error {
	if b == nil {
		return errors.New("consensus: nil block")
	}
	if merkleRoot(b.Tasks) != b.MerkleRoot {
		return errors.New("consensus: stored task merkle root mismatch")
	}
	if transactionRoot(b.Transactions) != b.TxRoot {
		return errors.New("consensus: stored transaction root mismatch")
	}
	if stateRoot(b.Tasks, b.TxRoot) != b.StateRoot {
		return errors.New("consensus: stored state root mismatch")
	}
	if blockHash(b) != b.Hash {
		return errors.New("consensus: stored block hash mismatch")
	}
	if len(b.Signature) == 0 {
		return errors.New("consensus: stored block producer signature is missing")
	}
	pub, err := crypto.MLDSA65PublicKeyFromBytes(b.Producer)
	if err != nil {
		return fmt.Errorf("consensus: stored block producer key is invalid: %w", err)
	}
	if err := crypto.MLDSA65Verify(pub, b.Hash[:], b.Signature, "ucn/block/v2"); err != nil {
		return fmt.Errorf("consensus: stored block producer signature is invalid: %w", err)
	}
	for _, tk := range b.Tasks {
		if tk != nil && tk.Deadline > 0 && b.Timestamp >= tk.Deadline {
			return fmt.Errorf("%w: stored task %x", ErrExpiredTaskInBlock, tk.ID[:4])
		}
		if err := tk.VerifyIdentity(); err != nil {
			return fmt.Errorf("consensus: stored task identity: %w", err)
		}
	}
	return nil
}

func HashBlock(b *Block) [32]byte { return blockHash(b) }

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func blockHash(b *Block) [32]byte {
	buf := make([]byte, 0, 256)
	buf = append(buf, crypto.Uint64ToBytes(b.Height)...)
	buf = append(buf, b.PrevHash[:]...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(b.Timestamp))...)
	buf = append(buf, b.Producer...)
	buf = append(buf, b.MerkleRoot[:]...)
	buf = append(buf, b.StateRoot[:]...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(b.Dim))...)
	buf = append(buf, crypto.Uint64ToBytes(b.Reward)...)
	buf = append(buf, b.TxRoot[:]...)
	buf = append(buf, crypto.Uint64ToBytes(b.Nonce)...)
	buf = append(buf, byte(b.DifficultyBits))
	buf = append(buf, b.RewardAddress...)
	return crypto.SHA3_256(buf)
}

func merkleRootHashes(hashes [][32]byte) [32]byte {
	if len(hashes) == 0 {
		return [32]byte{}
	}
	level := make([][32]byte, len(hashes))
	copy(level, hashes)
	for len(level) > 1 {
		next := make([][32]byte, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			if i+1 == len(level) {
				next = append(next, crypto.SHA3_256(append(level[i][:], level[i][:]...)))
			} else {
				next = append(next, crypto.SHA3_256(append(level[i][:], level[i+1][:]...)))
			}
		}
		level = next
	}
	return level[0]
}

func taskLeafHash(t *task.Task) [32]byte {
	if t == nil {
		return crypto.SHA3_256([]byte("UCN/task-leaf/v2/nil"))
	}
	buf := make([]byte, 0, len("UCN/task-leaf/v2")+64)
	buf = append(buf, []byte("UCN/task-leaf/v2")...)
	buf = append(buf, t.ID[:]...)
	buf = append(buf, t.ResultHash[:]...)
	return crypto.SHA3_256(buf)
}

func merkleRoot(tasks []*task.Task) [32]byte {
	if len(tasks) == 0 {
		return [32]byte{}
	}
	level := make([][32]byte, len(tasks))
	for i, t := range tasks {
		level[i] = taskLeafHash(t)
	}
	return merkleRootHashes(level)
}

func transactionLeafHash(tx *ledger.Transaction) [32]byte {
	if tx == nil {
		return crypto.SHA3_256([]byte("UCN/tx-leaf/v2/nil"))
	}
	txHash := ledger.TxHash(tx)
	buf := make([]byte, 0, len("UCN/tx-leaf/v2")+32+len(tx.PubKey)+len(tx.Signature)+16)
	buf = append(buf, []byte("UCN/tx-leaf/v2")...)
	buf = append(buf, txHash[:]...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(len(tx.PubKey)))...)
	buf = append(buf, tx.PubKey...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(len(tx.Signature)))...)
	buf = append(buf, tx.Signature...)
	return crypto.SHA3_256(buf)
}

func transactionRoot(txs []*ledger.Transaction) [32]byte {
	hashes := make([][32]byte, 0, len(txs))
	for _, tx := range txs {
		hashes = append(hashes, transactionLeafHash(tx))
	}
	// Preserve transaction order: execution order is consensus-critical.
	return merkleRootHashes(hashes)
}

func stateRoot(tasks []*task.Task, txRoot [32]byte) [32]byte {
	buf := make([]byte, 0, len(tasks)*32+64)
	buf = append(buf, []byte("UCN/state-root/v2")...)
	for _, t := range tasks {
		leaf := taskLeafHash(t)
		buf = append(buf, leaf[:]...)
	}
	buf = append(buf, txRoot[:]...)
	return crypto.SHA3_256(buf)
}

// FinalityDepth is the number of blocks that must be built on top of a block
// before it is considered final. A fork below this depth is rejected.
const FinalityDepth uint64 = 6

// IsFinalized returns true if blockHeight is buried under at least FinalityDepth blocks.
func IsFinalized(blockHeight, currentHeight uint64) bool {
	return currentHeight >= blockHeight && currentHeight-blockHeight >= FinalityDepth
}

// CheckFinality enforces that a block at depth >= FinalityDepth cannot be reorged.
func CheckFinality(blockHeight, currentHeight uint64) error {
	if IsFinalized(blockHeight, currentHeight) {
		return fmt.Errorf("block at height %d is finalized (current=%d, depth=%d)", blockHeight, currentHeight, currentHeight-blockHeight)
	}
	return nil
}
