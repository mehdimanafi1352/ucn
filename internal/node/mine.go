// PoUW integrity: useful-compute blocks are created only from real client tasks.
// When no task is available, the miner may confirm pending transactions; it
// does not fabricate synthetic compute jobs or claim them as client work.
package node

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/miner"
	"github.com/ucn/ucn/internal/task"
)

type mineState struct {
	mu      sync.Mutex
	running bool
	stopFn  context.CancelFunc
	address []byte
}

func isLocalhost(r *http.Request) bool {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "127.0.0.1" && first != "::1" && first != "localhost" {
			return false
		}
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		if xri != "127.0.0.1" && xri != "::1" && xri != "localhost" {
			return false
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	return host == "127.0.0.1" || host == "::1"
}

func (n *Node) serveMine(mux *http.ServeMux) {
	st := &mineState{}

	mux.HandleFunc("/mine/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", 403)
			return
		}
		var req struct {
			Address string `json:"address"`
			Dim     int    `json:"dim"`
		}
		if err := decodeJSONBody(w, r, &req, 64<<10); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, "mining request too large", http.StatusRequestEntityTooLarge)
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
			return
		}

		// ─── اعتبارسنجی آدرس پاداش (Public Key) ───
		addrBytes, err := decodeHex(req.Address)
		if err != nil {
			http.Error(w, "bad address hex", 400)
			return
		}
		if len(addrBytes) == 0 {
			http.Error(w, "reward address required", 400)
			return
		}
		// سعی می‌کنیم کلید عمومی ML-DSA-65 را از بایت‌ها بسازیم.
		// اگر نامعتبر باشد، خطا می‌دهیم و ماین را شروع نمی‌کنیم.
		if _, err := crypto.MLDSA65PublicKeyFromBytes(addrBytes); err != nil {
			http.Error(w, "invalid reward address: "+err.Error(), 400)
			return
		}
		// ─────────────────────────────────────────

		if req.Dim <= 0 {
			req.Dim = n.Dim()
		}
		if req.Dim < n.cfg.Params.MinDim {
			req.Dim = n.cfg.Params.MinDim
		}
		if req.Dim > n.cfg.Params.MaxDim {
			req.Dim = n.cfg.Params.MaxDim
		}
		st.mu.Lock()
		if st.running {
			st.mu.Unlock()
			http.Error(w, "already mining", 409)
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		st.running = true
		st.stopFn = cancel
		st.address = addrBytes
		st.mu.Unlock()
		go n.runMiner(ctx, addrBytes, req.Dim)
		w.WriteHeader(200)
		fmt.Fprintln(w, "mining started")
	})

	mux.HandleFunc("/mine/stop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", 403)
			return
		}
		st.mu.Lock()
		if st.running && st.stopFn != nil {
			st.stopFn()
		}
		st.running = false
		st.mu.Unlock()
		w.WriteHeader(200)
		fmt.Fprintln(w, "mining stopped")
	})

	mux.HandleFunc("/mine/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		st.mu.Lock()
		running := st.running
		rewardPub := hex.EncodeToString(st.address)
		rewardAddressBytes := crypto.SHA3_256(st.address)
		rewardAddress := hex.EncodeToString(rewardAddressBytes[:])
		st.mu.Unlock()
		pendingTasks := n.pool.Size()
		pendingTransactions := n.MempoolSize()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"running": running,
			"height": n.Height(),
			"reward_pubkey": rewardPub,
			"reward_address": rewardAddress,
			"pending_tasks": pendingTasks,
			"pending_transactions": pendingTransactions,
			"waiting_for_work": running && pendingTasks == 0 && pendingTransactions == 0,
		})
	})
}

func (n *Node) StartMining(ctx context.Context, rewardPub []byte, dim int) {
	go n.runMiner(ctx, rewardPub, dim)
}

func (n *Node) runMiner(ctx context.Context, rewardPub []byte, dim int) {
	if dim <= 0 {
		dim = n.Dim()
	}
	if dim < n.cfg.Params.MinDim {
		dim = n.cfg.Params.MinDim
	}
	if dim > n.cfg.Params.MaxDim {
		dim = n.cfg.Params.MaxDim
	}
	m := &miner.Miner{KP: n.cfg.Identity, ChainID: n.cfg.ChainID, Params: n.cfg.Params, RewardPub: rewardPub}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		n.expirePendingTasks()

		// اگر ارتفاع > 0 است، یعنی قبلاً بلاکی ساخته شده. منتظر بمان تا شبکه پیش برود.
		n.mu.Lock()
		h := n.height
		prev := n.prev
		n.mu.Unlock()

		// First try to claim a client task from pool; fall back to auto-mining.
		m.Params = n.paramsForHeight(h + 1)
		m.TimestampFloor = n.nextBlockTimestamp()
		var blk *consensus.Block
		var err error
		if tk, cerr := n.pool.Claim(task.TaskTypeMatMul, n.cfg.Identity.Public.Bytes()); cerr == nil {
			_ = n.store.PutTask(tk)
			blk, err = m.MineWithTask(ctx, h+1, prev, tk, n.MempoolTransactions()...)
			if err != nil {
				if released := n.pool.Release(tk.ID); released != nil {
					_ = n.store.PutTask(released)
				}
			} else {
				_ = n.store.PutTask(tk)
			}
		} else {
			txs := n.MempoolTransactions()
			if len(txs) == 0 {
				select { case <-ctx.Done(): return; case <-time.After(time.Second): }
				continue
			}
			blk, err = m.MineOne(ctx, h+1, prev, dim, txs...)
		}
		if err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Millisecond):
			}
			continue
		}

		// سوپاپ اطمینان: قبل از Submit، دوباره چک کن که ارتفاع تغییر نکرده باشد
		n.mu.Lock()
		currentHeight := n.height
		currentPrev := n.prev
		n.mu.Unlock()

		if currentHeight != h || currentPrev != prev {
			// The claimed order did not land in a block; make it available again.
			if len(blk.Tasks) > 0 && blk.Tasks[0] != nil {
				if released := n.pool.Release(blk.Tasks[0].ID); released != nil {
					_ = n.store.PutTask(released)
				}
			}
			continue
		}

		// ثبت بلاک
		if err := n.SubmitBlock(ctx, blk); err != nil {
			for _, tk := range blk.Tasks {
				if tk != nil {
					if released := n.pool.Release(tk.ID); released != nil {
						_ = n.store.PutTask(released)
					}
				}
			}
			log.Printf("[miner] SubmitBlock failed at height %d: %v", blk.Height, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(50 * time.Millisecond):
			}
			continue
		}
	}
}

func decodeHex(s string) ([]byte, error) {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
	return hex.DecodeString(s)
}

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

// StartMiningWithKey starts mining with an explicit miner key pair.
func (n *Node) StartMiningWithKey(ctx context.Context, rewardPub []byte, dim int, minerKP *crypto.MLDSAKeyPair) {
    if minerKP == nil {
        minerKP = n.cfg.Identity
    }
    go n.runMinerWithKey(ctx, rewardPub, dim, minerKP)
}

func (n *Node) runMinerWithKey(ctx context.Context, rewardPub []byte, dim int, minerKP *crypto.MLDSAKeyPair) {
	if minerKP == nil { minerKP = n.cfg.Identity }
	if dim <= 0 { dim = n.Dim() }
	if dim < n.cfg.Params.MinDim { dim = n.cfg.Params.MinDim }
	if dim > n.cfg.Params.MaxDim { dim = n.cfg.Params.MaxDim }
	m := &miner.Miner{KP: minerKP, ChainID: n.cfg.ChainID, Params: n.cfg.Params, RewardPub: rewardPub}
	for {
		select { case <-ctx.Done(): return; default: }
		n.expirePendingTasks()
		n.mu.Lock(); h := n.height; prev := n.prev; n.mu.Unlock()
		m.Params = n.paramsForHeight(h + 1)
		m.TimestampFloor = n.nextBlockTimestamp()
		var blk *consensus.Block
		var err error
		if tk, claimErr := n.pool.Claim(task.TaskTypeMatMul, minerKP.Public.Bytes()); claimErr == nil {
			_ = n.store.PutTask(tk)
			blk, err = m.MineWithTask(ctx, h+1, prev, tk, n.MempoolTransactions()...)
			if err != nil {
				if released := n.pool.Release(tk.ID); released != nil {
					_ = n.store.PutTask(released)
				}
			}
		} else {
			txs := n.MempoolTransactions()
			if len(txs) == 0 {
				select { case <-ctx.Done(): return; case <-time.After(time.Second): }
				continue
			}
			blk, err = m.MineOne(ctx, h+1, prev, dim, txs...)
		}
		if err != nil {
			select { case <-ctx.Done(): return; case <-time.After(10 * time.Millisecond): }
			continue
		}
		n.mu.Lock(); ch := n.height; cp := n.prev; n.mu.Unlock()
		if ch != h || cp != prev {
			for _, tk := range blk.Tasks {
				if tk != nil { if released := n.pool.Release(tk.ID); released != nil { _ = n.store.PutTask(released) } }
			}
			continue
		}
		if err := n.SubmitBlock(ctx, blk); err != nil {
			for _, tk := range blk.Tasks {
				if tk != nil { n.pool.Release(tk.ID); _ = n.store.PutTask(tk) }
			}
			log.Printf("[miner] SubmitBlock failed at height %d: %v", blk.Height, err)
			select { case <-ctx.Done(): return; case <-time.After(50 * time.Millisecond): }
			continue
		}
	}
}
