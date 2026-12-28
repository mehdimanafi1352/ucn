package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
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
	DefaultMaxMempoolBytes        = int64(64 << 20)
)

var (
	ErrMempoolFull         = errors.New("node: mempool capacity exceeded")
	ErrMempoolNonceConflict = errors.New("node: sender nonce already exists in mempool")
)

func cloneTransaction(tx *ledger.Transaction) *ledger.Transaction {
	if tx == nil {
		return nil
	}
	out := *tx
	if tx.Amount != nil {
		out.Amount = new(big.Int).Set(tx.Amount)
	}
	if tx.Fee != nil {
		out.Fee = new(big.Int).Set(tx.Fee)
	}
	out.PubKey = append([]byte(nil), tx.PubKey...)
	out.Signature = append([]byte(nil), tx.Signature...)
	return &out
}

func transactionMemorySize(tx *ledger.Transaction) int64 {
	if tx == nil {
		return 0
	}
	size := int64(len(tx.ChainID) + len(tx.PubKey) + len(tx.Signature) + len(tx.TokenID) + 128)
	if tx.Amount != nil {
		size += int64(len(tx.Amount.Bytes()))
	}
	if tx.Fee != nil {
		size += int64(len(tx.Fee.Bytes()))
	}
	return size
}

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

	mempool         []*ledger.Transaction
	mempoolBytes    int64
	mempoolMaxTxs   int
	mempoolMaxBytes int64
	mu              sync.Mutex
	rpcWG           sync.WaitGroup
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
	dbPath := cfg.DBPath
	if dbPath == "" {
		dbPath = "node.db"
	}
	if err := sanitizeBadgerDir(dbPath); err != nil {
		return nil, fmt.Errorf("database integrity preflight failed; refusing to start with replacement state: %w", err)
	}
	db, err := badger.Open(badger.DefaultOptions(dbPath).WithLogger(nil).WithSyncWrites(true))
	if err != nil {
		return nil, fmt.Errorf("open state database %q: %w; automatic empty-database recovery is disabled to protect ledger state", dbPath, err)
	}
	dbOpen := true
	defer func() {
		if dbOpen {
			_ = db.Close()
		}
	}()
	store := state.NewStore(db)
	cpStore := checkpoint.NewStore(db)

	l := ledger.New(cfg.ChainID, db)
	if err := l.RegisterToken(ledger.TokenMeta{
		ID: ledger.NativeTokenID, Symbol: "UCN", Name: "UCN", Decimals: 8, Supply: ledger.MaxSupply.String(),
	}); err != nil {
		return nil, fmt.Errorf("register native token: %w", err)
	}

	n := &Node{
		cfg:          cfg,
		host:         nil,
		ledger:       l,
		pool:         taskpool.New(),
		db:           db,
		store:        store,
		cpStore:      cpStore,
		currentDim:   cfg.Params.MatrixDimBase,
		futureBlocks: make(map[uint64]*consensus.Block),
		forkBlocks:   make(map[[32]byte]*consensus.Block),
		children:     make(map[[32]byte][][32]byte),
		byHeight:     make(map[uint64][][32]byte),
		totalDiff:       make(map[[32]byte]uint64),
		mempoolMaxTxs:   DefaultMaxMempoolTransactions,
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
			if tk.Deadline > 0 && tk.Deadline <= now {
				tk.Status = task.StatusExpired
				_ = store.PutTask(tk)
				continue
			}
			switch tk.Status {
			case task.StatusPending:
				if err := n.pool.Add(tk); err != nil {
					log.Printf("[taskpool] restore task %x skipped: %v", tk.ID[:4], err)
				}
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
				if err := n.pool.Add(tk); err != nil {
					log.Printf("[taskpool] restore task %x skipped: %v", tk.ID[:4], err)
				}
			}
		}
		log.Printf("[taskpool] restored %d pending orders", n.pool.Size())
	}

	gen, err := genesis.NetworkByChainID(cfg.ChainID)
	if err != nil {
		return nil, err
	}
	providedParams := cfg.Params
	providedParams.MedianTimePast = 0
	if providedParams != (consensus.Params{}) && providedParams != gen.Params {
		return nil, fmt.Errorf("node consensus parameters do not match the selected genesis network")
	}
	cfg.Params = gen.Params
	if err := consensus.ValidateParams(cfg.Params); err != nil {
		return nil, fmt.Errorf("invalid network consensus parameters: %w", err)
	}
	genBlock := genesis.BuildGenesis(gen)
	if err := genesis.ValidateGenesis(gen, genBlock); err != nil {
		return nil, fmt.Errorf("genesis validation failed: %w", err)
	}

	// ─── Load and verify the persisted canonical sequence ───
	lastHeight, err := n.store.LatestCanonicalHeight()
	if errors.Is(err, state.ErrNotFound) {
		if err := n.store.PutBlock(genBlock); err != nil {
			return nil, fmt.Errorf("persist genesis block: %w", err)
		}
		lastHeight = 0
	} else if err != nil {
		return nil, fmt.Errorf("verify persisted canonical block sequence: %w", err)
	}
	storedGenesis, err := n.store.GetBlock(0)
	if err != nil {
		return nil, fmt.Errorf("read persisted genesis block: %w", err)
	}
	if err := genesis.ValidateGenesis(gen, storedGenesis); err != nil {
		return nil, fmt.Errorf("persisted genesis does not match configured chain: %w", err)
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
	for h := startH; ; h++ {
		b, err := n.store.GetBlock(h)
		if err != nil {
			return nil, fmt.Errorf("load canonical block %d: %w", h, err)
		}
		if b.Height != h {
			return nil, fmt.Errorf("canonical block key/height mismatch: key=%d value=%d", h, b.Height)
		}
		if len(n.blocks) > 0 && b.PrevHash != n.blocks[len(n.blocks)-1].Hash {
			return nil, fmt.Errorf("canonical block %d does not link to the previous stored block", h)
		}
		if h > 0 {
			if err := consensus.VerifyBlockCommitments(b); err != nil {
				return nil, fmt.Errorf("canonical block %d integrity check: %w", h, err)
			}
		}
		n.blocks = append(n.blocks, b)
		if h == lastHeight {
			break
		}
	}

	lastBlock := n.blocks[len(n.blocks)-1]
	n.height = lastHeight
	n.prev = lastBlock.Hash
	n.head = lastBlock.Hash
	n.currentDim = lastBlock.Dim
	for _, block := range n.blocks {
		n.addToForkTree(block)
	}
	if lastHeight > 0 {
		log.Printf("[chain] loaded %d recent blocks from disk, height=%d", len(n.blocks), n.height)
	} else {
		log.Printf("[chain] starting from genesis (height=0)")
	}

	host, err := p2p.NewHost(ctx, p2p.HostConfig{ListenAddrs: cfg.ListenAddrs, Identity: cfg.Identity, IdentityPath: cfg.IdentityPath})
	if err != nil {
		return nil, err
	}
	n.host = host
	host.Register(p2p.MsgTx, n.onTx)
	host.Register(p2p.MsgBlock, n.onBlock)
	host.Register(p2p.MsgGetBlk, n.onGetBlk)
	host.Register(p2p.MsgBlkResp, n.onBlkResp)

	log.Printf("[chain] genesis hash=%s chain=%s (validated)", genesis.HashHex(genBlock), cfg.ChainID)
	dbOpen = false
	return n, nil
}

func (n *Node) Start(ctx context.Context) error {
	<-ctx.Done()
	n.rpcWG.Wait()
	var hostErr, dbErr error
	if n.host != nil {
		hostErr = n.host.Close()
	}
	if n.db != nil {
		dbErr = n.db.Close()
	}
	return errors.Join(hostErr, dbErr)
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
	p.MedianTimePast = consensus.MedianTimePast(recent)
	return p
}

func (n *Node) expirePendingTasks() {
	for _, tk := range n.pool.Expire(time.Now().Unix()) {
		if err := n.store.PutTask(tk); err != nil {
			log.Printf("[taskpool] persist expired task %x: %v", tk.ID[:4], err)
		}
	}
}

func (n *Node) SubmitTransaction(ctx context.Context, tx *ledger.Transaction) error {
	if err := ledger.ValidateTransaction(tx, n.cfg.ChainID); err != nil {
		return fmt.Errorf("invalid tx: %w", err)
	}
	copyTx := cloneTransaction(tx)
	env, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgTx, copyTx)
	if err != nil {
		return err
	}
	accepted, err := n.addMempoolTransaction(copyTx)
	if err != nil {
		return err
	}
	if !accepted {
		return nil
	}
	log.Printf("[mempool] accepted tx from %x nonce=%d amount=%s", copyTx.From[:4], copyTx.Nonce, copyTx.Amount.String())
	n.host.Broadcast(ctx, env)
	return nil
}

func (n *Node) addMempoolTransaction(tx *ledger.Transaction) (bool, error) {
	if tx == nil {
		return false, errors.New("nil transaction")
	}
	hash := ledger.TxHash(tx)
	size := transactionMemorySize(tx)
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.hasMempoolTxLocked(hash) {
		return false, nil
	}
	for _, existing := range n.mempool {
		if existing.From == tx.From && existing.Nonce == tx.Nonce {
			return false, ErrMempoolNonceConflict
		}
	}
	maxTxs := n.mempoolMaxTxs
	if maxTxs <= 0 {
		maxTxs = DefaultMaxMempoolTransactions
	}
	maxBytes := n.mempoolMaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMempoolBytes
	}
	if len(n.mempool) >= maxTxs || size > maxBytes-n.mempoolBytes {
		return false, ErrMempoolFull
	}
	n.mempool = append(n.mempool, cloneTransaction(tx))
	n.mempoolBytes += size
	return true, nil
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
	if err := consensus.ValidateBlock(n.paramsForHeight(expectedH), b, expectedPrev, expectedH, b.Producer, n.cfg.ChainID); err != nil {
		return err
	}
	env, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgBlock, b)
	if err != nil {
		return err
	}
	n.mu.Lock()
	if err := n.applyBlockLocked(b); err != nil {
		n.mu.Unlock()
		return err
	}
	n.addToForkTree(b)
	n.head = b.Hash
	n.mu.Unlock()
	n.host.Broadcast(ctx, env)
	return nil
}

func (n *Node) persistBlockTxn(txn *badger.Txn, b *consensus.Block) error {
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
	reward := new(big.Int).SetUint64(b.Reward); reward.Mul(reward, new(big.Int).Exp(big.NewInt(10), big.NewInt(8), nil))
	if err := n.ledger.ApplyBlockWithCommit(b.Hash, b.Transactions, b.RewardAddress, reward, func(txn *badger.Txn) error { return n.persistBlockTxn(txn, b) }); err != nil {
		return fmt.Errorf("apply ledger state: %w", err)
	}
	for _, tk := range b.Tasks {
		if tk != nil {
			n.pool.Remove(tk.ID)
		}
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
	var keptBytes int64
	for _, tx := range n.mempool {
		if !included[ledger.TxHash(tx)] {
			kept = append(kept, tx)
			keptBytes += transactionMemorySize(tx)
		}
	}
	n.mempool = kept
	n.mempoolBytes = keptBytes

	if checkpoint.IsCheckpointHeight(b.Height) {
		prev := [32]byte{}
		if last, err := n.cpStore.Latest(); err == nil {
			prev = last.Hash()
		}
		cp := checkpoint.FromBlock(b, n.cfg.ChainID, prev)
		if err := n.cpStore.Put(cp); err != nil {
			log.Printf("[checkpoint] failed to store at height %d: %v", b.Height, err)
		} else {
			cpHash := cp.Hash()
			log.Printf("[checkpoint] created height=%d hash=%x", cp.Height, cpHash[:8])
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

func (n *Node) MempoolTransactions() []*ledger.Transaction {
	n.mu.Lock()
	pool := make([]*ledger.Transaction, len(n.mempool))
	for i, tx := range n.mempool {
		pool[i] = cloneTransaction(tx)
	}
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

func (n *Node) onTx(ctx context.Context, from peer.ID, env *p2p.Envelope) {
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
		log.Printf("[p2p] transaction admission from %s failed: %v", from.ShortString(), err)
		return
	}
	if !accepted {
		return
	}
	log.Printf("[p2p] accepted tx from %s nonce=%d", from.ShortString(), tx.Nonce)
	relay, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgTx, &tx)
	if err != nil {
		log.Printf("[p2p] transaction relay encoding failed: %v", err)
		return
	}
	n.host.Broadcast(ctx, relay)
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
	if err := consensus.ValidateBlock(n.paramsForHeight(expectedH), &b, expectedPrev, expectedH, b.Producer, n.cfg.ChainID); err != nil {
		log.Printf("[p2p] block rejected from %s: %v", from.ShortString(), err)
		return
	}

	n.mu.Lock()
	if err := n.applyBlockLocked(&b); err != nil {
		n.mu.Unlock()
		log.Printf("[p2p] failed to apply block from %s: %v", from.ShortString(), err)
		return
	}
	n.addToForkTree(&b)
	n.head = b.Hash
	n.mu.Unlock()

	relay, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgBlock, &b)
	if err != nil {
		log.Printf("[p2p] block relay encoding failed: %v", err)
		return
	}
	n.host.Broadcast(ctx, relay)
}

func (n *Node) requestSync(ctx context.Context, from peer.ID, fromHeight uint64) {
	req := map[string]uint64{"from": fromHeight}
	env, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgGetBlk, req)
	if err != nil {
		return
	}
	_ = n.host.SendTo(ctx, from, env)
}

func (n *Node) onGetBlk(ctx context.Context, from peer.ID, env *p2p.Envelope) {
	var req struct {
		From uint64 `json:"from"`
	}
	if err := json.Unmarshal(env.Payload, &req); err != nil || req.From == 0 {
		return
	}
	n.mu.Lock()
	currentHeight := n.height
	n.mu.Unlock()
	if req.From > currentHeight {
		return
	}
	// Serve exactly one block per request. The requester advances only after
	// validating and committing the previous block, bounding peer work and
	// avoiding unbounded response bursts on large height gaps.
	b, err := n.store.GetBlock(req.From)
	if err != nil {
		return
	}
	response, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgBlkResp, b)
	if err != nil {
		return
	}
	_ = n.host.SendTo(ctx, from, response)
}

func (n *Node) onBlkResp(ctx context.Context, from peer.ID, env *p2p.Envelope) {
	var b consensus.Block
	if err := json.Unmarshal(env.Payload, &b); err != nil {
		return
	}
	n.mu.Lock()
	expectedH := n.height + 1
	expectedPrev := n.prev
	n.mu.Unlock()
	if b.Height != expectedH || b.PrevHash != expectedPrev {
		return
	}
	if err := consensus.ValidateBlock(n.paramsForHeight(expectedH), &b, expectedPrev, expectedH, b.Producer, n.cfg.ChainID); err != nil {
		return
	}
	n.mu.Lock()
	if err := n.applyBlockLocked(&b); err != nil {
		n.mu.Unlock()
		return
	}
	n.addToForkTree(&b)
	n.head = b.Hash
	n.mu.Unlock()

	relay, err := p2p.NewEnvelope(n.cfg.Identity, p2p.MsgBlock, &b)
	if err == nil {
		n.host.Broadcast(ctx, relay)
	}
	n.requestSync(ctx, from, b.Height+1)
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
	reward := new(big.Int).SetUint64(b.Reward); reward.Mul(reward, new(big.Int).Exp(big.NewInt(10), big.NewInt(8), nil))
	if err := n.ledger.ApplyBlockWithCommit(b.Hash, b.Transactions, b.RewardAddress, reward, func(txn *badger.Txn) error { return n.persistBlockTxn(txn, b) }); err != nil {
		return fmt.Errorf("apply ledger state: %w", err)
	}
	for _, tk := range b.Tasks {
		if tk != nil {
			n.pool.Remove(tk.ID)
		}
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

	if checkpoint.IsCheckpointHeight(b.Height) {
		prev := [32]byte{}
		if last, err := n.cpStore.Latest(); err == nil {
			prev = last.Hash()
		}
		cp := checkpoint.FromBlock(b, n.cfg.ChainID, prev)
		if err := n.cpStore.Put(cp); err != nil {
			log.Printf("[checkpoint] failed to store at height %d: %v", b.Height, err)
		}
	}
	log.Printf("[chain] applied block height=%d dim=%d reward=%d tasks=%d txs=%d", b.Height, b.Dim, b.Reward, len(b.Tasks), len(b.Transactions))
	return nil
}

type consensusBlock = consensus.Block
type ledgerTx = ledger.Transaction

func ledgerTxHash(tx *ledgerTx) [32]byte { return ledger.TxHash(tx) }
func ledgerNative() ledger.TokenID       { return ledger.NativeTokenID }
