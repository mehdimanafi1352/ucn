package node

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"sort"
	"sync"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/ucn/ucn/internal/checkpoint"
	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/genesis"
	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/p2p"
	"github.com/ucn/ucn/internal/state"
	"github.com/ucn/ucn/internal/taskpool"
	"github.com/ucn/ucn/internal/task"
)

const (
	DefaultMaxMempoolTransactions = 10000
	DefaultMaxMempoolBytes = int64(64 << 20)
)

var (
	ErrMempoolFull = errors.New("node: mempool capacity exceeded")
	ErrMempoolNonceConflict = errors.New("node: sender nonce already exists in mempool")
)

type Config struct {
	ChainID      string
	ListenAddrs  []string
	Identity     *crypto.MLDSAKeyPair
	Params       consensus.Params
	DBPath       string
	IdentityPath string // path to Ed25519 identity file // ← جدید
}

type Node struct {
	cfg     Config
	host    *p2p.Host
	ledger  *ledger.Ledger
	pool    *taskpool.Pool
	db      *badger.DB
	store   *state.Store
	cpStore *checkpoint.Store

	mempool      []*ledger.Transaction
	mempoolBytes int64
	mempoolMaxTxs int
	mempoolMaxBytes int64
	seenTx       map[[32]byte]struct{}
	seenTxOrder  [][32]byte
	seenTasks    map[[32]byte]struct{}
	seenTaskOrder [][32]byte
	mu           sync.Mutex
	syncMu       sync.Mutex
	syncLoopStarted bool
	blocks       []*consensus.Block
	height       uint64
	prev         [32]byte
	currentDim   int
	futureBlocks map[uint64]*consensus.Block

	// Fork tree (M1): all blocks indexed by hash for fork handling.
	forkBlocks map[[32]byte]*consensus.Block
	children   map[[32]byte][][32]byte
	byHeight   map[uint64][][32]byte
	totalDiff  map[[32]byte]uint64
	head       [32]byte
}

func New(ctx context.Context, cfg Config) (*Node, error) {
	if cfg.Params.DifficultyBits == 0 {
		return nil, fmt.Errorf("invalid proof-of-work difficulty: %d bits", cfg.Params.DifficultyBits)
	}
	if cfg.Params.HalvingInterval == 0 || cfg.Params.MaxTasksPerBlk <= 0 || cfg.Params.BlockTimeSec <= 0 {
		return nil, fmt.Errorf("invalid consensus parameters")
	}
	host, err := p2p.NewHost(ctx, p2p.HostConfig{ListenAddrs: cfg.ListenAddrs, Identity: cfg.Identity, IdentityPath: cfg.IdentityPath, ChainID: cfg.ChainID})
	if err != nil {
		return nil, err
	}

	dbPath := cfg.DBPath
	if dbPath == "" {
		dbPath = "node.db"
	}
	if err := sanitizeBadgerDir(dbPath); err != nil {
		_ = host.Close()
		return nil, fmt.Errorf("database integrity preflight failed; refusing to start: %w", err)
	}
	db, err := badger.Open(badger.DefaultOptions(dbPath).WithLogger(nil).WithSyncWrites(true))
	if err != nil {
		_ = host.Close()
		return nil, fmt.Errorf("open state database %q: %w; automatic empty-database recovery is disabled", dbPath, err)
	}
	store := state.NewStore(db)
	cpStore := checkpoint.NewStore(db)

	l := ledger.New(cfg.ChainID, db)
	_ = l.RegisterToken(ledger.TokenMeta{
		ID: ledger.NativeTokenID, Symbol: "UCN", Name: "UCN", Decimals: 8, Supply: ledger.MaxSupply.String(),
	})

	n := &Node{
		cfg:          cfg,
		host:         host,
		ledger:       l,
		pool:         taskpool.New(),
		db:           db,
		store:        store,
		cpStore:      cpStore,
		currentDim:   cfg.Params.MatrixDimBase,
		futureBlocks: make(map[uint64]*consensus.Block),
		seenTx:       make(map[[32]byte]struct{}),
		seenTasks:    make(map[[32]byte]struct{}),
		forkBlocks:   make(map[[32]byte]*consensus.Block),
		children:     make(map[[32]byte][][32]byte),
		byHeight:     make(map[uint64][][32]byte),
		totalDiff:    make(map[[32]byte]uint64),
		mempoolMaxTxs: DefaultMaxMempoolTransactions,
		mempoolMaxBytes: DefaultMaxMempoolBytes,
	}
	// Restore persisted task orders after restart. In-flight work is made
	// claimable again; expired and terminal tasks are not re-enqueued.
	if savedTasks, err := store.ListTasks(); err != nil {
		log.Printf("[taskpool] restore failed: %v", err)
	} else {
		now := time.Now().Unix()
		for _, tk := range savedTasks {
			if tk == nil {
				continue
			}
			n.markTaskSeenLocked(tk.ID)
			if tk.Deadline > 0 && tk.Deadline <= now {
				tk.Status = task.StatusExpired
				_ = store.PutTask(tk)
				continue
			}
			switch tk.Status {
			case task.StatusPending:
				n.pool.Add(tk)
			case task.StatusAssigned, task.StatusCompleted:
				tk.Status = task.StatusPending
				tk.Worker = nil
				tk.ResultHash = [32]byte{}
				tk.ResultRef = ""
				tk.Proof = nil
				if err := store.PutTask(tk); err != nil {
					log.Printf("[taskpool] reset task %x: %v", tk.ID[:4], err)
					continue
				}
				n.pool.Add(tk)
			}
		}
		log.Printf("[taskpool] restored %d pending orders", n.pool.Size())
	}

	host.Register(p2p.MsgTx, n.onTx)
	host.Register(p2p.MsgBlock, n.onBlock)
	host.Register(p2p.MsgGetBlk, n.onGetBlk)
	host.Register(p2p.MsgBlkResp, n.onBlkResp)
	host.Register(p2p.MsgTask, n.onTask)

	gen, err := genesis.NetworkByChainID(cfg.ChainID)
	if err != nil {
		_ = db.Close()
		_ = host.Close()
		return nil, err
	}
	providedParams := cfg.Params
	providedParams.MedianTimePast = 0
	if providedParams != gen.Params {
		_ = db.Close()
		_ = host.Close()
		return nil, fmt.Errorf("node consensus parameters do not match the selected genesis network")
	}
	cfg.Params = gen.Params
	if err := consensus.ValidateParams(cfg.Params); err != nil {
		_ = db.Close()
		_ = host.Close()
		return nil, fmt.Errorf("invalid network consensus parameters: %w", err)
	}
	genBlock := genesis.BuildGenesis(gen)
	if err := genesis.ValidateGenesis(gen, genBlock); err != nil {
		return nil, fmt.Errorf("genesis validation failed: %w", err)
	}

	// ─── Load blocks from disk ───
	if _, err := n.store.GetBlock(0); err != nil {
		if !errors.Is(err, state.ErrNotFound) {
			return nil, fmt.Errorf("read genesis block: %w", err)
		}
		if _, metaErr := n.store.GetMeta("chain-height"); metaErr == nil {
			return nil, fmt.Errorf("chain height index exists but genesis block is missing")
		} else if !errors.Is(metaErr, state.ErrNotFound) {
			return nil, fmt.Errorf("read chain height metadata: %w", metaErr)
		}
		if _, nextErr := n.store.GetBlock(1); nextErr == nil {
			return nil, fmt.Errorf("non-genesis block exists while genesis block is missing")
		} else if !errors.Is(nextErr, state.ErrNotFound) {
			return nil, fmt.Errorf("inspect first non-genesis block: %w", nextErr)
		}
		if err := db.Update(func(txn *badger.Txn) error {
			if err := n.store.PutBlockTxn(txn, genBlock); err != nil { return err }
			return n.store.SetMetaTxn(txn, "chain-height", crypto.Uint64ToBytes(0))
		}); err != nil {
			return nil, fmt.Errorf("persist genesis block: %w", err)
		}
	}

	var lastHeight uint64
	heightMeta, metaErr := n.store.GetMeta("chain-height")
	switch {
	case metaErr == nil:
		if len(heightMeta) != 8 { return nil, fmt.Errorf("invalid persisted chain height metadata") }
		lastHeight = binary.BigEndian.Uint64(heightMeta)
		if _, err := n.store.GetBlock(lastHeight); err != nil {
			return nil, fmt.Errorf("chain height metadata points to missing block %d: %w", lastHeight, err)
		}
	case errors.Is(metaErr, state.ErrNotFound):
		// Upgrade legacy databases without a height index. Scan until the first
		// missing canonical height; there is deliberately no fixed chain cap.
		for h := uint64(0); ; h++ {
			if _, err := n.store.GetBlock(h); err != nil {
				if !errors.Is(err, state.ErrNotFound) { return nil, fmt.Errorf("scan block height %d: %w", h, err) }
				break
			}
			lastHeight = h
			if h == ^uint64(0) { return nil, fmt.Errorf("chain height exhausted") }
		}
		if err := n.store.SetMeta("chain-height", crypto.Uint64ToBytes(lastHeight)); err != nil {
			return nil, fmt.Errorf("persist chain height index: %w", err)
		}
	default:
		return nil, fmt.Errorf("read chain height metadata: %w", metaErr)
	}
	canonicalHeight, err := n.store.LatestCanonicalHeight()
	if err != nil {
		return nil, fmt.Errorf("verify canonical block sequence: %w", err)
	}
	if canonicalHeight != lastHeight {
		return nil, fmt.Errorf("canonical height index mismatch: metadata=%d blocks=%d", lastHeight, canonicalHeight)
	}

	startH := uint64(0)
	// Keep enough canonical history to calculate the next difficulty window
	// after a restart. The retarget at height H needs the preceding
	// DifficultyInterval blocks, including the parent at H-1.
	historyWindow := cfg.Params.DifficultyInterval
	if historyWindow < 1000 {
		historyWindow = 1000
	}
	if lastHeight+1 > historyWindow {
		startH = lastHeight - historyWindow + 1
	}
	var previousHash [32]byte
	for h := uint64(0); ; h++ {
		b, err := n.store.GetBlock(h)
		if err != nil {
			return nil, fmt.Errorf("load canonical block %d: %w", h, err)
		}
		if b.Height != h {
			return nil, fmt.Errorf("canonical block key/height mismatch: key=%d value=%d", h, b.Height)
		}
		if h == 0 {
			if err := genesis.ValidateGenesis(gen, b); err != nil {
				return nil, fmt.Errorf("persisted genesis mismatch: %w", err)
			}
		} else {
			if b.PrevHash != previousHash {
				return nil, fmt.Errorf("canonical block %d does not link to previous block", h)
			}
			if err := consensus.VerifyBlockCommitments(b); err != nil {
				return nil, fmt.Errorf("canonical block %d commitment check: %w", h, err)
			}
		}
		previousHash = b.Hash
		if h >= startH {
			n.blocks = append(n.blocks, b)
		}
		if h == lastHeight {
			break
		}
	}

	if lastHeight > 0 {
		lastBlock, err := n.store.GetBlock(lastHeight)
		if err != nil { return nil, fmt.Errorf("load canonical tip %d: %w", lastHeight, err) }
		n.height = lastHeight
		n.prev = lastBlock.Hash
		n.currentDim = lastBlock.Dim
		log.Printf("[chain] loaded %d blocks from disk, height=%d", len(n.blocks), n.height)
	} else {
		n.blocks = []*consensus.Block{genBlock}
		n.height = 0
		n.prev = genBlock.Hash
		n.currentDim = genBlock.Dim
		log.Printf("[chain] starting from genesis (height=0)")
	}

	log.Printf("[chain] genesis hash=%s chain=%s (validated)", genesis.HashHex(genBlock), cfg.ChainID)
	return n, nil
}

func (n *Node) Start(ctx context.Context) error {
	<-ctx.Done()
	if n.db != nil {
		n.db.Close()
	}
	return n.host.Close()
}

func (n *Node) Host() *p2p.Host        { return n.host }
func (n *Node) Ledger() *ledger.Ledger { return n.ledger }

func (n *Node) Height() uint64 {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.height
}
func (n *Node) MempoolSize() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.mempool)
}
func (n *Node) Prev() [32]byte {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.prev
}
func (n *Node) Dim() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.currentDim
}

func (n *Node) paramsForHeight(height uint64) consensus.Params {
	n.mu.Lock()
	recent := append([]*consensus.Block(nil), n.blocks...)
	n.mu.Unlock()
	p := n.cfg.Params
	p.DifficultyBits = consensus.NextDifficultyBits(p, height, recent)
	return p
}


const maxFutureBlockDrift = 2 * time.Hour

func medianTimePast(recent []*consensus.Block) int64 {
	const medianWindow = 11
	if len(recent) == 0 { return 0 }
	start := len(recent) - medianWindow
	if start < 0 { start = 0 }
	times := make([]int64, 0, len(recent)-start)
	for _, b := range recent[start:] {
		if b != nil { times = append(times, b.Timestamp) }
	}
	if len(times) == 0 { return 0 }
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	return times[len(times)/2]
}

func validateBlockTimestamp(timestamp int64, recent []*consensus.Block, now time.Time) error {
	if timestamp <= 0 { return fmt.Errorf("invalid block timestamp") }
	if timestamp > now.Add(maxFutureBlockDrift).Unix() {
		return fmt.Errorf("block timestamp exceeds allowed future drift")
	}
	median := medianTimePast(recent)
	if timestamp <= median {
		return fmt.Errorf("block timestamp %d is not greater than median-time-past %d", timestamp, median)
	}
	return nil
}

func (n *Node) nextBlockTimestamp() int64 {
	n.mu.Lock()
	recent := append([]*consensus.Block(nil), n.blocks...)
	n.mu.Unlock()
	ts := time.Now().Unix()
	if ts <= medianTimePast(recent) { ts = medianTimePast(recent) + 1 }
	return ts
}

func (n *Node) validateBlock(b *consensus.Block, expectedPrev [32]byte, expectedHeight uint64) error {
	n.mu.Lock()
	recent := append([]*consensus.Block(nil), n.blocks...)
	n.mu.Unlock()
	if b == nil { return fmt.Errorf("nil block") }
	if err := validateBlockTimestamp(b.Timestamp, recent, time.Now()); err != nil { return err }
	p := n.cfg.Params
	p.DifficultyBits = consensus.NextDifficultyBits(p, expectedHeight, recent)
	return consensus.ValidateBlock(p, b, expectedPrev, expectedHeight, b.Producer, n.cfg.ChainID)
}

func cloneTransaction(tx *ledger.Transaction) *ledger.Transaction {
	if tx == nil { return nil }
	out := *tx
	if tx.Amount != nil { out.Amount = new(big.Int).Set(tx.Amount) }
	if tx.Fee != nil { out.Fee = new(big.Int).Set(tx.Fee) }
	out.PubKey = append([]byte(nil), tx.PubKey...)
	out.Signature = append([]byte(nil), tx.Signature...)
	return &out
}

func transactionMemorySize(tx *ledger.Transaction) int64 {
	if tx == nil { return 0 }
	size := int64(len(tx.ChainID)+len(tx.PubKey)+len(tx.Signature)+len(tx.TokenID)+128)
	if tx.Amount != nil { size += int64(len(tx.Amount.Bytes())) }
	if tx.Fee != nil { size += int64(len(tx.Fee.Bytes())) }
	return size
}

// addMempoolTransaction stores an isolated transaction copy with bounded count,
// byte usage, duplicate protection, and one transaction per sender nonce.
func (n *Node) addMempoolTransaction(tx *ledger.Transaction) (bool, error) {
	if tx == nil { return false, errors.New("node: nil transaction") }
	copyTx := cloneTransaction(tx)
	hash := ledger.TxHash(copyTx)
	size := transactionMemorySize(copyTx)
	n.mu.Lock()
	defer n.mu.Unlock()
	if _, seen := n.seenTx[hash]; seen { return false, nil }
	maxTxs, maxBytes := n.mempoolMaxTxs, n.mempoolMaxBytes
	if maxTxs <= 0 { maxTxs = DefaultMaxMempoolTransactions }
	if maxBytes <= 0 { maxBytes = DefaultMaxMempoolBytes }
	for _, existing := range n.mempool {
		if existing == nil { continue }
		if ledger.TxHash(existing) == hash { return false, nil }
		if existing.From == copyTx.From && existing.Nonce == copyTx.Nonce {
			return false, ErrMempoolNonceConflict
		}
	}
	if len(n.mempool) >= maxTxs || size > maxBytes-n.mempoolBytes {
		return false, ErrMempoolFull
	}
	n.mempool = append(n.mempool, copyTx)
	n.mempoolBytes += size
	n.markTxSeenLocked(hash)
	return true, nil
}

func (n *Node) SubmitTransaction(ctx context.Context, tx *ledger.Transaction) error {
	if err := ledger.ValidateTransaction(tx, n.cfg.ChainID); err != nil {
		return fmt.Errorf("invalid tx: %w", err)
	}
	accepted, err := n.addMempoolTransaction(tx)
	if err != nil { return err }
	if !accepted { return nil }
	log.Printf("[mempool] accepted tx from %x nonce=%d amount=%s", tx.From[:4], tx.Nonce, tx.Amount.String())
	env, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgTx, cloneTransaction(tx))
	if err != nil { return err }
	n.host.Broadcast(ctx, env)
	return nil
}

func (n *Node) SubmitBlock(ctx context.Context, b *consensus.Block) error {
	n.mu.Lock()
	expectedH := n.height + 1
	expectedPrev := n.prev
	n.mu.Unlock()
	if b.Height != expectedH {
		return fmt.Errorf("height %d, expected %d", b.Height, expectedH)
	}
	if b.PrevHash != expectedPrev {
		return fmt.Errorf("prevhash mismatch")
	}
	if err := n.validateBlock(b, expectedPrev, expectedH); err != nil {
		return err
	}
	if err := n.applyBlock(b); err != nil {
		return err
	}
	env, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgBlock, b)
	if err != nil {
		return err
	}
	n.host.Broadcast(ctx, env)
	return nil
}

// blockPersistence builds the non-ledger writes that must commit atomically
// with the ledger effects for a canonical block.
func (n *Node) blockPersistence(b *consensus.Block) (func(*badger.Txn) error, error) {
	var cp *checkpoint.Checkpoint
	if checkpoint.IsCheckpointHeight(b.Height) {
		prev := [32]byte{}
		if last, err := n.cpStore.Latest(); err == nil {
			prev = last.Hash()
		} else if !errors.Is(err, checkpoint.ErrNotFound) {
			return nil, fmt.Errorf("read previous checkpoint: %w", err)
		}
		cp = checkpoint.FromBlock(b, n.cfg.ChainID, prev)
	}
	return func(txn *badger.Txn) error {
		if err := n.store.PutBlockTxn(txn, b); err != nil {
			return err
		}
		if err := n.store.SetMetaTxn(txn, "chain-height", crypto.Uint64ToBytes(b.Height)); err != nil {
			return err
		}
		for _, tk := range b.Tasks {
			if tk == nil { continue }
			if err := n.store.PutTaskTxn(txn, tk); err != nil { return fmt.Errorf("persist task %x: %w", tk.ID[:4], err) }
		}
		if cp != nil {
			if err := n.cpStore.PutTxn(txn, cp); err != nil { return fmt.Errorf("persist checkpoint %d: %w", cp.Height, err) }
		}
		return nil
	}, nil
}

func (n *Node) removeIncludedMempoolTransactionsLocked(b *consensus.Block) {
	included := make(map[[32]byte]struct{}, len(b.Transactions))
	for _, tx := range b.Transactions {
		if tx != nil { included[ledger.TxHash(tx)] = struct{}{} }
	}
	kept := n.mempool[:0]
	var bytesUsed int64
	for _, tx := range n.mempool {
		if tx == nil { continue }
		if _, ok := included[ledger.TxHash(tx)]; ok { continue }
		kept = append(kept, tx)
		bytesUsed += transactionMemorySize(tx)
	}
	n.mempool = kept
	n.mempoolBytes = bytesUsed
}

func (n *Node) persistBlockTxn(txn *badger.Txn, b *consensus.Block) error {
	if txn == nil || b == nil {
		return errors.New("node: nil block transaction or block")
	}
	if err := n.store.PutBlockTxn(txn, b); err != nil {
		return err
	}
	for _, tk := range b.Tasks {
		if tk == nil {
			continue
		}
		if err := n.store.PutTaskTxn(txn, tk); err != nil {
			return fmt.Errorf("persist task %x: %w", tk.ID[:4], err)
		}
	}
	return nil
}

func (n *Node) applyBlock(b *consensus.Block) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if b.Height != n.height+1 || b.PrevHash != n.prev {
		return fmt.Errorf("stale block")
	}
	reward := new(big.Int).SetUint64(b.Reward)
	reward.Mul(reward, new(big.Int).Exp(big.NewInt(10), big.NewInt(8), nil))
	persist, err := n.blockPersistence(b)
	if err != nil { return err }
	if err := n.ledger.ApplyBlockWithCommit(b.Hash, b.Transactions, b.RewardAddress, reward, persist); err != nil {
		return fmt.Errorf("apply ledger state: %w", err)
	}
	for _, tk := range b.Tasks {
		if tk != nil { n.pool.Remove(tk.ID) }
	}
	n.blocks = append(n.blocks, b)
	const maxBlocksInMemory = 2100
	if len(n.blocks) > maxBlocksInMemory {
		n.blocks = n.blocks[len(n.blocks)-maxBlocksInMemory:]
	}
	n.height = b.Height
	n.prev = b.Hash
	n.currentDim = b.Dim
	n.removeIncludedMempoolTransactionsLocked(b)

	if checkpoint.IsCheckpointHeight(b.Height) {
		if cp, err := n.cpStore.Get(b.Height); err == nil {
			cpHash := cp.Hash()
			log.Printf("[checkpoint] committed height=%d hash=%x", cp.Height, cpHash[:8])
		}
	}
	log.Printf("[chain] applied block height=%d dim=%d reward=%d tasks=%d txs=%d", b.Height, b.Dim, b.Reward, len(b.Tasks), len(b.Transactions))
	return nil
}

func (n *Node) hasMempoolTxLocked(hash [32]byte) bool {
	for _, tx := range n.mempool {
		if ledger.TxHash(tx) == hash {
			return true
		}
	}
	return false
}

// markTxSeenLocked bounds duplicate-relay memory while preventing gossip loops.
func (n *Node) markTxSeenLocked(hash [32]byte) {
	if n.seenTx == nil {
		n.seenTx = make(map[[32]byte]struct{})
	}
	if _, ok := n.seenTx[hash]; ok {
		return
	}
	const maxSeenTransactions = 10000
	if len(n.seenTxOrder) >= maxSeenTransactions {
		oldest := n.seenTxOrder[0]
		n.seenTxOrder = n.seenTxOrder[1:]
		delete(n.seenTx, oldest)
	}
	n.seenTx[hash] = struct{}{}
	n.seenTxOrder = append(n.seenTxOrder, hash)
}

// SyncFromPeers starts a bounded retry loop and requests the next batch from
// every connected peer. This provides peer fallback when a source disconnects
// or fails to answer during catch-up.
func (n *Node) SyncFromPeers(ctx context.Context) {
	n.syncMu.Lock()
	if !n.syncLoopStarted {
		n.syncLoopStarted = true
		go n.syncRetryLoop(ctx)
	}
	n.syncMu.Unlock()
	n.requestNextBatchFromPeers(ctx)
}

func (n *Node) syncRetryLoop(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			n.syncMu.Lock()
			n.syncLoopStarted = false
			n.syncMu.Unlock()
			return
		case <-ticker.C:
			n.requestNextBatchFromPeers(ctx)
		}
	}
}

func (n *Node) requestNextBatchFromPeers(ctx context.Context) {
	n.mu.Lock()
	next := n.height + 1
	n.mu.Unlock()
	for _, p := range n.host.Peers() {
		n.requestSync(ctx, p, next)
	}
}

func (n *Node) MempoolTransactions() []*ledger.Transaction {
	n.mu.Lock()
	pool := make([]*ledger.Transaction, 0, len(n.mempool))
	for _, tx := range n.mempool { pool = append(pool, cloneTransaction(tx)) }
	n.mu.Unlock()
	nonces := make(map[[32]byte]uint64)
	balances := make(map[string]*big.Int)
	accepted := make([]*ledger.Transaction, 0, len(pool))
	balance := func(addr [32]byte, token ledger.TokenID) *big.Int {
		key := fmt.Sprintf("%x:%s", addr, token.String())
		if v, ok := balances[key]; ok {
			return v
		}
		v, err := n.ledger.GetBalance(addr, token)
		if err != nil || v == nil {
			v = big.NewInt(0)
		}
		balances[key] = v
		return v
	}
	for _, tx := range pool {
		if tx == nil || ledger.ValidateTransaction(tx, n.cfg.ChainID) != nil {
			continue
		}
		nonce, ok := nonces[tx.From]
		if !ok {
			nonce, _ = n.ledger.GetNonce(tx.From)
		}
		if tx.Nonce != nonce+1 {
			continue
		}
		from := balance(tx.From, tx.TokenID)
		total := new(big.Int).Add(tx.Amount, tx.Fee)
		if from.Cmp(total) < 0 {
			continue
		}
		to := balance(tx.To, tx.TokenID)
		balances[fmt.Sprintf("%x:%s", tx.From, tx.TokenID.String())] = new(big.Int).Sub(from, total)
		balances[fmt.Sprintf("%x:%s", tx.To, tx.TokenID.String())] = new(big.Int).Add(to, tx.Amount)
		nonces[tx.From] = tx.Nonce
		accepted = append(accepted, tx)
	}
	return accepted
}


func (n *Node) expirePendingTasks() {
	expired := n.pool.Expire(time.Now().Unix())
	for _, tk := range expired {
		if err := n.store.PutTask(tk); err != nil {
			log.Printf("[taskpool] persist expired task %x: %v", tk.ID[:4], err)
		}
	}
}

func (n *Node) markTaskSeenLocked(id [32]byte) bool {
	if n.seenTasks == nil { n.seenTasks = make(map[[32]byte]struct{}) }
	if _, exists := n.seenTasks[id]; exists { return false }
	const maxSeenTasks = 10000
	if len(n.seenTaskOrder) >= maxSeenTasks {
		oldest := n.seenTaskOrder[0]
		n.seenTaskOrder = n.seenTaskOrder[1:]
		delete(n.seenTasks, oldest)
	}
	n.seenTasks[id] = struct{}{}
	n.seenTaskOrder = append(n.seenTaskOrder, id)
	return true
}

func (n *Node) onTask(ctx context.Context, from peer.ID, env *p2p.Envelope) {
	var tk task.Task
	if err := json.Unmarshal(env.Payload, &tk); err != nil {
		return
	}
	if err := n.validatePendingTask(&tk); err != nil {
		log.Printf("[p2p] rejected task from %s: %v", from.ShortString(), err)
		return
	}
	if err := n.pool.Add(&tk); err != nil {
		if !errors.Is(err, taskpool.ErrDuplicate) {
			log.Printf("[p2p] task %x not admitted: %v", tk.ID[:4], err)
		}
		return
	}
	if err := n.store.PutTaskIfAbsent(&tk); err != nil {
		n.pool.Remove(tk.ID)
		if !errors.Is(err, state.ErrConflict) {
			log.Printf("[p2p] persist task %x: %v", tk.ID[:4], err)
		}
		return
	}
	n.mu.Lock()
	fresh := n.markTaskSeenLocked(tk.ID)
	n.mu.Unlock()
	if !fresh {
		n.pool.Remove(tk.ID)
		return
	}
	n.host.BroadcastExcept(ctx, from, env)
}

func (n *Node) onTx(ctx context.Context, from peer.ID, env *p2p.Envelope) {
	_ = ctx
	var tx ledger.Transaction
	if err := json.Unmarshal(env.Payload, &tx); err != nil {
		log.Printf("[p2p] bad tx: %v", err)
		return
	}
	if err := ledger.ValidateTransaction(&tx, n.cfg.ChainID); err != nil {
		log.Printf("[p2p] rejected tx: %v", err)
		return
	}
	accepted, err := n.addMempoolTransaction(&tx)
	if err != nil {
		log.Printf("[p2p] rejected transaction from %s: %v", from.ShortString(), err)
		return
	}
	if !accepted { return }
	log.Printf("[p2p] accepted tx from %s nonce=%d", from.ShortString(), tx.Nonce)
	n.host.BroadcastExcept(ctx, from, env)
}

func (n *Node) onBlock(ctx context.Context, from peer.ID, env *p2p.Envelope) {
	var b consensus.Block
	if err := json.Unmarshal(env.Payload, &b); err != nil {
		log.Printf("[p2p] bad block: %v", err)
		return
	}

	n.mu.Lock()
	expectedH := n.height + 1
	expectedPrev := n.prev
	n.mu.Unlock()

	// Do not insert unvalidated blocks into the fork index or let them
	// influence chain weight. This node currently accepts only a validated
	// extension of its canonical tip; fork switching requires ledger undo/replay.
	if b.Height != expectedH || b.PrevHash != expectedPrev {
		if b.Height > expectedH {
			go n.requestSync(ctx, from, expectedH)
		}
		return
	}
	if err := n.validateBlock(&b, expectedPrev, expectedH); err != nil {
		log.Printf("[p2p] block rejected from %s: %v", from.ShortString(), err)
		return
	}

	n.mu.Lock()
	defer n.mu.Unlock()
	if err := n.applyBlockLocked(&b); err != nil {
		log.Printf("[p2p] failed to apply block from %s: %v", from.ShortString(), err)
		return
	}
	n.addToForkTree(&b)
	n.head = b.Hash
	n.host.BroadcastExcept(ctx, from, env)
}

const (
	maxSyncBatchBlocks = 8
	maxSyncBatchBytes = 3 << 20
)

type blockBatch struct {
	Blocks []*consensus.Block `json:"blocks"`
}

func (n *Node) requestSync(ctx context.Context, from peer.ID, fromHeight uint64) {
	req := map[string]uint64{"from": fromHeight, "limit": maxSyncBatchBlocks}
	env, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgGetBlk, req)
	if err != nil {
		return
	}
	_ = n.host.SendTo(ctx, from, env)
}

func (n *Node) onGetBlk(ctx context.Context, from peer.ID, env *p2p.Envelope) {
	var req struct {
		From uint64 `json:"from"`
		Limit uint64 `json:"limit"`
	}
	if err := json.Unmarshal(env.Payload, &req); err != nil || req.From == 0 { return }
	if req.Limit == 0 || req.Limit > maxSyncBatchBlocks { req.Limit = maxSyncBatchBlocks }
	n.mu.Lock()
	currentHeight := n.height
	n.mu.Unlock()
	if req.From > currentHeight { return }

	batch := blockBatch{Blocks: make([]*consensus.Block, 0, req.Limit)}
	for h, count := req.From, uint64(0); count < req.Limit && h <= currentHeight; h, count = h+1, count+1 {
		b, err := n.store.GetBlock(h)
		if err != nil { break }
		candidate := blockBatch{Blocks: append(append([]*consensus.Block(nil), batch.Blocks...), b)}
		raw, err := json.Marshal(candidate)
		if err != nil { return }
		if len(raw) > maxSyncBatchBytes {
			if len(batch.Blocks) == 0 { return }
			break
		}
		batch = candidate
	}
	if len(batch.Blocks) == 0 { return }
	response, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgBlkResp, batch)
	if err != nil { return }
	_ = n.host.SendTo(ctx, from, response)
}

func (n *Node) onBlkResp(ctx context.Context, from peer.ID, env *p2p.Envelope) {
	var batch blockBatch
	if err := json.Unmarshal(env.Payload, &batch); err != nil { return }
	if len(batch.Blocks) > maxSyncBatchBlocks {
		log.Printf("[sync] oversized block batch from %s: %d blocks", from.ShortString(), len(batch.Blocks))
		n.requestNextBatchFromPeers(ctx)
		return
	}
	// Accept the previous single-block response format during rolling upgrades.
	if len(batch.Blocks) == 0 {
		var legacy consensus.Block
		if err := json.Unmarshal(env.Payload, &legacy); err != nil || legacy.Height == 0 { return }
		batch.Blocks = []*consensus.Block{&legacy}
	}
	applied := 0
	for _, b := range batch.Blocks {
		if b == nil { break }
		n.mu.Lock()
		expectedH := n.height + 1
		expectedPrev := n.prev
		n.mu.Unlock()
		if b.Height != expectedH || b.PrevHash != expectedPrev { break }
		if err := n.validateBlock(b, expectedPrev, expectedH); err != nil {
			log.Printf("[sync] rejected block from %s at height %d: %v", from.ShortString(), b.Height, err)
			break
		}
		if err := n.applyBlock(b); err != nil {
			log.Printf("[sync] failed to apply block from %s at height %d: %v", from.ShortString(), b.Height, err)
			break
		}
		applied++
	}
	if applied == 0 {
		n.requestNextBatchFromPeers(ctx)
		return
	}
	n.host.BroadcastExcept(ctx, from, env)
	n.requestNextBatchFromPeers(ctx)
}

// addToForkTree inserts a block into the in-memory fork tree.
func (n *Node) addToForkTree(b *consensus.Block) {
	if b == nil {
		return
	}
	if _, exists := n.forkBlocks[b.Hash]; exists {
		return
	}
	n.forkBlocks[b.Hash] = b
	n.children[b.PrevHash] = append(n.children[b.PrevHash], b.Hash)
	n.byHeight[b.Height] = append(n.byHeight[b.Height], b.Hash)
	weight := blockWeight(b)
	n.totalDiff[b.Hash] = n.totalDiff[b.PrevHash] + weight
}

// blockWeight returns the chain weight of a block.
func blockWeight(b *consensus.Block) uint64 {
	if b == nil {
		return 0
	}
	if b.DifficultyBits >= 63 {
		return 1 << 62
	}
	return uint64(1) << b.DifficultyBits
}

// applyBlockLocked is like applyBlock but assumes n.mu is already held.
// Callers must acquire n.mu before calling.
func (n *Node) applyBlockLocked(b *consensus.Block) error {
	if b.Height != n.height+1 || b.PrevHash != n.prev {
		return fmt.Errorf("stale block")
	}
	reward := new(big.Int).SetUint64(b.Reward)
	reward.Mul(reward, new(big.Int).Exp(big.NewInt(10), big.NewInt(8), nil))
	persist, err := n.blockPersistence(b)
	if err != nil { return err }
	if err := n.ledger.ApplyBlockWithCommit(b.Hash, b.Transactions, b.RewardAddress, reward, persist); err != nil {
		return fmt.Errorf("apply ledger state: %w", err)
	}
	for _, tk := range b.Tasks {
		if tk != nil { n.pool.Remove(tk.ID) }
	}
	n.blocks = append(n.blocks, b)
	const maxBlocksInMemory = 2100
	if len(n.blocks) > maxBlocksInMemory {
		n.blocks = n.blocks[len(n.blocks)-maxBlocksInMemory:]
	}
	n.height = b.Height
	n.prev = b.Hash
	n.currentDim = b.Dim
	included := make(map[[32]byte]bool, len(b.Transactions))
	for _, tx := range b.Transactions {
		included[ledger.TxHash(tx)] = true
	}
	kept := n.mempool[:0]
	for _, tx := range n.mempool {
		if !included[ledger.TxHash(tx)] {
			kept = append(kept, tx)
		}
	}
	n.mempool = kept

	log.Printf("[chain] applied block height=%d dim=%d reward=%d tasks=%d txs=%d", b.Height, b.Dim, b.Reward, len(b.Tasks), len(b.Transactions))
	return nil
}

type consensusBlock = consensus.Block
type ledgerTx = ledger.Transaction

func ledgerTxHash(tx *ledgerTx) [32]byte { return ledger.TxHash(tx) }
func ledgerNative() ledger.TokenID       { return ledger.NativeTokenID }
