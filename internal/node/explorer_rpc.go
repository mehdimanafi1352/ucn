package node

import (
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
)

func (n *Node) serveExplorer(mux *http.ServeMux) {
	mux.HandleFunc("/blocks", n.handleBlocks)
	mux.HandleFunc("/getblock", n.handleGetBlock)
	mux.HandleFunc("/gettx", n.handleGetTx)
	mux.HandleFunc("/address", n.handleAddress)
	mux.HandleFunc("/mempool", n.handleMempool)
}

func (n *Node) handleBlocks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	from := uint64(0)
	if s := r.URL.Query().Get("from"); s != "" {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			http.Error(w, "bad from", http.StatusBadRequest)
			return
		}
		from = v
	}
	limit := 20
	if s := r.URL.Query().Get("limit"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 || v > 200 {
			http.Error(w, "bad limit", http.StatusBadRequest)
			return
		}
		limit = v
	}
	h := n.Height()
	if from > h {
		writeJSON(w, 200, map[string]any{"blocks": []any{}, "height": h})
		return
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < limit && from <= h; i++ {
		blk, err := n.store.GetBlock(from)
		if err != nil {
			from++
			continue
		}
		out = append(out, blockToJSON(blk))
		from++
	}
	writeJSON(w, 200, map[string]any{"blocks": out, "height": h})
}

func (n *Node) handleGetBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	hs := r.URL.Query().Get("h")
	if hs == "" {
		http.Error(w, "missing ?h=", http.StatusBadRequest)
		return
	}
	h, err := strconv.ParseUint(hs, 10, 64)
	if err != nil {
		http.Error(w, "bad h", http.StatusBadRequest)
		return
	}
	blk, err := n.store.GetBlock(h)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, 200, blockToJSON(blk))
}

func (n *Node) handleGetTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	hh := strings.TrimPrefix(strings.TrimPrefix(r.URL.Query().Get("hash"), "0x"), "0X")
	if hh == "" {
		http.Error(w, "missing ?hash=", http.StatusBadRequest)
		return
	}
	hb, err := hex.DecodeString(hh)
	if err != nil || len(hb) != 32 {
		http.Error(w, "bad hash", http.StatusBadRequest)
		return
	}
	var want [32]byte
	copy(want[:], hb)
	h := n.Height()
	for i := uint64(0); i <= h; i++ {
		blk, err := n.store.GetBlock(i)
		if err != nil {
			continue
		}
		for _, tx := range blk.Transactions {
			if tx == nil {
				continue
			}
			th := ledgerTxHash(tx)
			if th == want {
				writeJSON(w, 200, txToJSON(tx, blk.Height, blk.Timestamp))
				return
			}
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (n *Node) handleAddress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	ah := strings.TrimPrefix(strings.TrimPrefix(r.URL.Query().Get("addr"), "0x"), "0X")
	if ah == "" {
		http.Error(w, "missing ?addr=", http.StatusBadRequest)
		return
	}
	ab, err := hex.DecodeString(ah)
	if err != nil || len(ab) != 32 {
		http.Error(w, "bad addr", http.StatusBadRequest)
		return
	}
	var addr [32]byte
	copy(addr[:], ab)
	limit := 50
	if s := r.URL.Query().Get("limit"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 && v <= 200 {
			limit = v
		}
	}
	bal, _ := n.ledger.GetBalance(addr, ledgerNative())
	nonce, _ := n.ledger.GetNonce(addr)
	type row struct {
		Hash   string `json:"hash"`
		From   string `json:"from"`
		To     string `json:"to"`
		Amount string `json:"amount"`
		Fee    string `json:"fee"`
		Nonce  uint64 `json:"nonce"`
		Height uint64 `json:"height"`
	}
	rows := make([]row, 0, limit)
	h := n.Height()
	for i := h; ; i-- {
		if len(rows) >= limit || i == 0 {
			break
		}
		blk, err := n.store.GetBlock(i)
		if err != nil {
			continue
		}
		for _, tx := range blk.Transactions {
			if tx == nil {
				continue
			}
			if tx.From == addr || tx.To == addr {
				th := ledgerTxHash(tx)
				rows = append(rows, row{hex.EncodeToString(th[:]), hex.EncodeToString(tx.From[:]), hex.EncodeToString(tx.To[:]), tx.Amount.String(), tx.Fee.String(), tx.Nonce, blk.Height})
				if len(rows) >= limit {
					break
				}
			}
		}
	}
	writeJSON(w, 200, map[string]any{"address": hex.EncodeToString(addr[:]), "balance": bal.String(), "nonce": nonce, "transactions": rows})
}

func (n *Node) handleMempool(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	txs := n.MempoolTransactions()
	type row struct {
		Hash   string `json:"hash"`
		From   string `json:"from"`
		To     string `json:"to"`
		Amount string `json:"amount"`
		Fee    string `json:"fee"`
		Nonce  uint64 `json:"nonce"`
	}
	out := make([]row, 0, len(txs))
	for _, tx := range txs {
		if tx == nil {
			continue
		}
		th := ledgerTxHash(tx)
		out = append(out, row{hex.EncodeToString(th[:]), hex.EncodeToString(tx.From[:]), hex.EncodeToString(tx.To[:]), tx.Amount.String(), tx.Fee.String(), tx.Nonce})
	}
	writeJSON(w, 200, map[string]any{"count": len(out), "transactions": out})
}

func blockToJSON(b *consensusBlock) map[string]any {
	if b == nil {
		return nil
	}
	txs := make([]map[string]any, 0, len(b.Transactions))
	for _, tx := range b.Transactions {
		if tx == nil {
			continue
		}
		th := ledgerTxHash(tx)
		txs = append(txs, map[string]any{
			"hash":   hex.EncodeToString(th[:]),
			"from":   hex.EncodeToString(tx.From[:]),
			"to":     hex.EncodeToString(tx.To[:]),
			"amount": tx.Amount.String(),
			"fee":    tx.Fee.String(),
			"nonce":  tx.Nonce,
		})
	}
	tid := make([]string, 0, len(b.Tasks))
	for _, tk := range b.Tasks {
		if tk == nil {
			continue
		}
		tid = append(tid, hex.EncodeToString(tk.ID[:]))
	}
	return map[string]any{
		"height": b.Height, "hash": hex.EncodeToString(b.Hash[:]),
		"prev_hash": hex.EncodeToString(b.PrevHash[:]),
		"producer":  hex.EncodeToString(b.Producer), "reward": b.Reward,
		"timestamp": b.Timestamp, "dim": b.Dim,
		"task_count": len(b.Tasks), "tasks": tid,
		"transactions": txs, "difficulty_bits": b.DifficultyBits,
	}
}

func txToJSON(tx *ledgerTx, height uint64, ts int64) map[string]any {
	th := ledgerTxHash(tx)
	return map[string]any{
		"hash": hex.EncodeToString(th[:]),
		"from": hex.EncodeToString(tx.From[:]), "to": hex.EncodeToString(tx.To[:]),
		"amount": tx.Amount.String(), "fee": tx.Fee.String(),
		"nonce": tx.Nonce, "height": height, "timestamp": ts,
	}
}
