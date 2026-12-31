package node

import (
	"errors"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/wallet"
)

func (n *Node) serveWallet(mux *http.ServeMux) {
	var mu sync.Mutex
	var loaded *wallet.Wallet
	walletDir := "wallets"

	mux.HandleFunc("/wallet/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", 403)
			return
		}
		var req struct {
			File string `json:"file"`
			Pass string `json:"pass"`
		}
		if err := decodeJSONBody(w, r, &req, 1<<20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
			return
		}
		if req.File == "" {
			req.File = "wallet.dat"
		}
		if err := os.MkdirAll(walletDir, 0o700); err != nil {
			http.Error(w, "wallet directory: "+err.Error(), http.StatusInternalServerError)
			return
		}
		path, err := walletFilePath(walletDir, req.File)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		wlt, err := wallet.Create(path, req.Pass)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		mu.Lock()
		loaded = wlt
		mu.Unlock()
		writeJSON(w, 200, map[string]string{
			"address":  addrHex(wlt.Address()),
			"pubkey":   wlt.PubKeyHex(),
			"mnemonic": wlt.Mnemonic,
		})
	})

	mux.HandleFunc("/wallet/restore", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", 403)
			return
		}
		var req struct {
			File     string `json:"file"`
			Pass     string `json:"pass"`
			Mnemonic string `json:"mnemonic"`
		}
		if err := decodeJSONBody(w, r, &req, 1<<20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
			return
		}
		if req.File == "" {
			req.File = "wallet.dat"
		}
		if err := os.MkdirAll(walletDir, 0o700); err != nil {
			http.Error(w, "wallet directory: "+err.Error(), http.StatusInternalServerError)
			return
		}
		path, err := walletFilePath(walletDir, req.File)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		wlt, err := wallet.Restore(path, req.Pass, req.Mnemonic)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		mu.Lock()
		loaded = wlt
		mu.Unlock()
		writeJSON(w, 200, map[string]string{
			"address": addrHex(wlt.Address()),
			"pubkey":  wlt.PubKeyHex(),
		})
	})

	mux.HandleFunc("/wallet/load", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", 403)
			return
		}
		var req struct {
			File string `json:"file"`
			Pass string `json:"pass"`
		}
		if err := decodeJSONBody(w, r, &req, 1<<20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
			return
		}
		if req.File == "" {
			req.File = "wallet.dat"
		}
		path, err := walletFilePath(walletDir, req.File)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		wlt, err := wallet.Load(path, req.Pass)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		mu.Lock()
		loaded = wlt
		mu.Unlock()
		writeJSON(w, 200, map[string]string{
			"address": addrHex(wlt.Address()),
			"pubkey":  wlt.PubKeyHex(),
		})
	})

	mux.HandleFunc("/wallet/address", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", http.StatusForbidden)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if loaded == nil {
			writeJSON(w, 400, map[string]string{"error": "no wallet loaded"})
			return
		}
		writeJSON(w, 200, map[string]string{
			"address": addrHex(loaded.Address()),
		})
	})

	mux.HandleFunc("/wallet/transactions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", http.StatusForbidden)
			return
		}
		mu.Lock()
		wlt := loaded
		mu.Unlock()
		if wlt == nil {
			writeJSON(w, 400, map[string]string{"error": "no wallet loaded"})
			return
		}
		addr := wlt.Address()
		type row struct {
			Hash      string `json:"hash"`
			Direction string `json:"direction"`
			Amount    string `json:"amount"`
			Height    uint64 `json:"height"`
		}
		rows := make([]row, 0)
		n.mu.Lock()
		for _, block := range n.blocks {
			for _, tx := range block.Transactions {
				if tx == nil {
					continue
				}
				direction := ""
				if tx.From == addr {
					direction = "ارسال"
				} else if tx.To == addr {
					direction = "دریافت"
				}
				if direction != "" {
					h := ledger.TxHash(tx)
					rows = append(rows, row{Hash: hex.EncodeToString(h[:]), Direction: direction, Amount: tx.Amount.String(), Height: block.Height})
				}
			}
		}
		n.mu.Unlock()
		writeJSON(w, 200, map[string]any{"transactions": rows})
	})

	mux.HandleFunc("/wallet/balance", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", http.StatusForbidden)
			return
		}
		mu.Lock()
		wlt := loaded
		mu.Unlock()
		if wlt == nil {
			writeJSON(w, 400, map[string]string{"error": "no wallet loaded"})
			return
		}
		addr := wlt.Address()
		bal, err := n.ledger.GetBalance(addr, ledger.NativeTokenID)
		if err != nil {
			http.Error(w, "read wallet balance: "+err.Error(), http.StatusInternalServerError)
			return
		}
		nonce, err := n.ledger.GetNonce(addr)
		if err != nil {
			http.Error(w, "read wallet nonce: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, 200, map[string]string{
			"balance": bal.String(),
			"nonce":   u64toString(nonce),
		})
	})

	mux.HandleFunc("/wallet/proof", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", http.StatusForbidden)
			return
		}
		mu.Lock()
		wlt := loaded
		mu.Unlock()
		if wlt == nil {
			writeJSON(w, 400, map[string]string{"error": "no wallet loaded"})
			return
		}
		sig, err := wlt.SignOwnershipProof()
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{
			"pubkey": wlt.PubKeyHex(),
			"proof":  hex.EncodeToString(sig),
		})
	})

	mux.HandleFunc("/wallet/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		if !isLocalhost(r) {
			http.Error(w, "only localhost", 403)
			return
		}
		mu.Lock()
		wlt := loaded
		mu.Unlock()
		if wlt == nil {
			writeJSON(w, 400, map[string]string{"error": "no wallet loaded"})
			return
		}
		var req struct {
			To     string `json:"to"`
			Amount string `json:"amount"`
			Fee    string `json:"fee"`
			Nonce  uint64 `json:"nonce"`
		}
		if err := decodeJSONBody(w, r, &req, 1<<20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
			return
		}
		toBytes, err := hex.DecodeString(strings.TrimPrefix(req.To, "0x"))
		if err != nil || len(toBytes) != 32 {
			writeJSON(w, 400, map[string]string{"error": "bad to address"})
			return
		}
		var to [32]byte
		copy(to[:], toBytes)
		amount, ok := new(bigInt).SetString(req.Amount, 10)
		if !ok {
			writeJSON(w, 400, map[string]string{"error": "bad amount"})
			return
		}
		fee, ok := new(bigInt).SetString(req.Fee, 10)
		if !ok {
			fee = new(bigInt)
		}
		tx := &ledger.Transaction{
			ChainID: n.cfg.ChainID,
			TokenID: ledger.NativeTokenID,
			From:    wlt.Address(),
			To:      to,
			Amount:  amount,
			Fee:     fee,
			Nonce:   req.Nonce,
		}
		if err := ledger.SignTransaction(wlt.KeyPair, tx); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if err := n.SubmitTransaction(r.Context(), tx); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"txhash": addrHex(ledger.TxHash(tx))})
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func walletFilePath(dir, name string) (string, error) {
	if name == "" {
		name = "wallet.dat"
	}
	if name == "." || name == ".." || filepath.IsAbs(name) ||
		filepath.VolumeName(name) != "" || strings.ContainsAny(name, `/\\:`) ||
		filepath.Base(name) != name || strings.ContainsRune(name, 0) {
		return "", errors.New("wallet filename must be a simple filename inside the wallet directory")
	}
	return filepath.Join(dir, name), nil
}
