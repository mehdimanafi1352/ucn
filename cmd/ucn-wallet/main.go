package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/wallet"
)

func main() {
	rpcAddr := flag.String("rpc", "127.0.0.1:18082", "wallet UI and API listen address")
	nodeURL := flag.String("node", "http://127.0.0.1:8545", "node RPC URL")
	flag.Parse()

	var loaded *wallet.Wallet
	var mu sync.Mutex
	walletDir := "wallets"
	_ = os.MkdirAll(walletDir, 0o700)

	mux := http.NewServeMux()

	mux.HandleFunc("/wallet/create", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ File, Pass string }
		json.NewDecoder(r.Body).Decode(&req)
		if req.File == "" { req.File = "wallet.dat" }
		path := filepath.Join(walletDir, req.File)
		wlt, err := wallet.Create(path, req.Pass)
		if err != nil { writeJSON(w, 400, map[string]string{"error": err.Error()}); return }
		mu.Lock(); loaded = wlt; mu.Unlock()
		writeJSON(w, 200, map[string]string{
			"address":  addrHex(wlt.Address()),
			"pubkey":   wlt.PubKeyHex(),
			"mnemonic": wlt.Mnemonic,
		})
	})

	mux.HandleFunc("/wallet/restore", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ File, Pass, Mnemonic string }
		json.NewDecoder(r.Body).Decode(&req)
		if req.File == "" { req.File = "wallet.dat" }
		path := filepath.Join(walletDir, req.File)
		wlt, err := wallet.Restore(path, req.Pass, req.Mnemonic)
		if err != nil { writeJSON(w, 400, map[string]string{"error": err.Error()}); return }
		mu.Lock(); loaded = wlt; mu.Unlock()
		writeJSON(w, 200, map[string]string{
			"address": addrHex(wlt.Address()),
			"pubkey":  wlt.PubKeyHex(),
		})
	})

	mux.HandleFunc("/wallet/balance", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock(); wlt := loaded; mu.Unlock()
		if wlt == nil { writeJSON(w, 400, map[string]string{"error": "no wallet loaded"}); return }
		resp, err := http.Get(*nodeURL + "/balance?addr=" + addrHex(wlt.Address()))
		if err != nil { writeJSON(w, 500, map[string]string{"error": "node unreachable"}); return }
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		buf := make([]byte, 1024); n, _ := resp.Body.Read(buf); w.Write(buf[:n])
	})

	mux.HandleFunc("/wallet/send", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock(); wlt := loaded; mu.Unlock()
		if wlt == nil { writeJSON(w, 400, map[string]string{"error": "no wallet loaded"}); return }
		var req struct{ To, Amount, Fee string; Nonce uint64 }
		json.NewDecoder(r.Body).Decode(&req)
		toBytes, _ := hex.DecodeString(strings.TrimPrefix(req.To, "0x"))
		if len(toBytes) != 32 { writeJSON(w, 400, map[string]string{"error": "bad to address"}); return }
		var to [32]byte; copy(to[:], toBytes)
		amount, _ := new(big.Int).SetString(req.Amount, 10)
		fee, _ := new(big.Int).SetString(req.Fee, 10)
		if fee == nil { fee = new(big.Int) }
		tx := &ledger.Transaction{
			ChainID: "ucn-testnet-1", TokenID: ledger.NativeTokenID,
			From: wlt.Address(), To: to, Amount: amount, Fee: fee, Nonce: req.Nonce,
		}
		if err := ledger.SignTransaction(wlt.KeyPair, tx); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()}); return
		}
		body, _ := json.Marshal(tx)
		resp, err := http.Post(*nodeURL+"/tx", "application/json", strings.NewReader(string(body)))
		if err != nil { writeJSON(w, 500, map[string]string{"error": "node unreachable"}); return }
		defer resp.Body.Close()
		if resp.StatusCode != 200 { writeJSON(w, 400, map[string]string{"error": "node rejected tx"}); return }
		writeJSON(w, 200, map[string]string{"txhash": addrHex(ledger.TxHash(tx))})
	})

	mux.HandleFunc("/wallet/health", func(w http.ResponseWriter, r *http.Request) {
		resp, err := http.Get(*nodeURL + "/health")
		if err != nil { writeJSON(w, 503, map[string]string{"error": "node unreachable"}); return }
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		buf := make([]byte, 1024); n, _ := resp.Body.Read(buf); w.Write(buf[:n])
	})

	// serve UI from disk (no embed)
	uiDir := filepath.Join("internal", "walletui")
	if _, err := os.Stat(uiDir); err == nil {
		mux.Handle("/", http.FileServer(http.FS(os.DirFS(uiDir))))
	}

	fmt.Printf("UCN Wallet (Independent) running on http://%s\n", *rpcAddr)
	fmt.Printf("Connected to node at %s\n", *nodeURL)
	if err := http.ListenAndServe(*rpcAddr, mux); err != nil {
		log.Fatal(err)
	}
}

func addrHex(a [32]byte) string {
    return hex.EncodeToString(a[:])
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

var _ = fs.ValidPath
