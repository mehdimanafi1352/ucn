package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"

	"github.com/ucn/ucn/internal/ledger"
	"github.com/ucn/ucn/internal/wallet"
)

func main() {
	if len(os.Args) < 2 { usage(); os.Exit(1) }
	switch os.Args[1] {
	case "wallet": walletCmd(os.Args[2:])
	case "tx": txCmd(os.Args[2:])
	case "addr": addrCmd(os.Args[2:])
	default: usage(); os.Exit(1)
	}
}

func usage() {
	fmt.Println("ucn-cli wallet new      -file <path> -pass <pass>")
	fmt.Println("ucn-cli wallet restore  -file <path> -pass <pass> -mnemonic \"word1 word2 ... word24\"")
	fmt.Println("ucn-cli wallet addr     -file <path> -pass <pass>")
	fmt.Println("ucn-cli wallet proof    -file <path> -pass <pass>     (signs ownership proof)")
	fmt.Println("ucn-cli addr -pub <hex>")
	fmt.Println("ucn-cli tx send -file <path> -pass <pass> -to <hex-addr> -amount <n> -fee <n> -nonce <n> -node <url> -chain <id>")
}

func walletCmd(args []string) {
	if len(args) < 1 { usage(); os.Exit(1) }
	switch args[0] {
	case "new":
		fs := flag.NewFlagSet("wallet new", flag.ExitOnError)
		file := fs.String("file", "wallet.dat", "wallet file path")
		pass := fs.String("pass", "", "passphrase")
		fs.Parse(args[1:])
		w, err := wallet.Create(*file, *pass)
		if err != nil { fatal(err) }
		fmt.Printf("wallet created: %s\n", *file)
		fmt.Printf("address: %x\n", w.Address())
		fmt.Printf("pubkey: %s\n", w.PubKeyHex())
		fmt.Println()
		fmt.Println("=== RECOVERY PHRASE (24 words) ===")
		fmt.Println(w.Mnemonic)
		fmt.Println("===================================")
		fmt.Println("Write these 24 words down. They are the ONLY way to recover this wallet.")
	case "restore":
		fs := flag.NewFlagSet("wallet restore", flag.ExitOnError)
		file := fs.String("file", "wallet.dat", "wallet file path")
		pass := fs.String("pass", "", "passphrase")
		mn := fs.String("mnemonic", "", "24-word mnemonic")
		fs.Parse(args[1:])
		w, err := wallet.Restore(*file, *pass, *mn)
		if err != nil { fatal(err) }
		fmt.Printf("wallet restored: %s\n", *file)
		fmt.Printf("address: %x\n", w.Address())
		fmt.Printf("pubkey: %s\n", w.PubKeyHex())
	case "addr":
		fs := flag.NewFlagSet("wallet addr", flag.ExitOnError)
		file := fs.String("file", "wallet.dat", "wallet file path")
		pass := fs.String("pass", "", "passphrase")
		fs.Parse(args[1:])
		w, err := wallet.Load(*file, *pass)
		if err != nil { fatal(err) }
		fmt.Printf("address: %x\n", w.Address())
		fmt.Printf("pubkey: %s\n", w.PubKeyHex())
	case "proof":
		fs := flag.NewFlagSet("wallet proof", flag.ExitOnError)
		file := fs.String("file", "wallet.dat", "wallet file path")
		pass := fs.String("pass", "", "passphrase")
		fs.Parse(args[1:])
		w, err := wallet.Load(*file, *pass)
		if err != nil { fatal(err) }
		sig, err := w.SignOwnershipProof()
		if err != nil { fatal(err) }
		fmt.Printf("pubkey: %s\n", w.PubKeyHex())
		fmt.Printf("proof:  %s\n", hex.EncodeToString(sig))
	default: usage(); os.Exit(1)
	}
}

func addrCmd(args []string) {
	fs := flag.NewFlagSet("addr", flag.ExitOnError)
	pubHex := fs.String("pub", "", "pubkey hex")
	fs.Parse(args)
	if *pubHex == "" { fatal(fmt.Errorf("missing -pub")) }
	pub, err := hex.DecodeString(*pubHex)
	if err != nil { fatal(err) }
	fmt.Printf("address: %x\n", ledger.AddressFromPubKey(pub))
}

func txCmd(args []string) {
	if len(args) < 1 || args[0] != "send" { usage(); os.Exit(1) }
	fs := flag.NewFlagSet("tx send", flag.ExitOnError)
	file := fs.String("file", "wallet.dat", "wallet file path")
	pass := fs.String("pass", "", "passphrase")
	toHex := fs.String("to", "", "recipient address hex")
	amountStr := fs.String("amount", "0", "amount")
	feeStr := fs.String("fee", "0", "fee")
	nonce := fs.Uint64("nonce", 0, "nonce")
	nodeURL := fs.String("node", "http://127.0.0.1:8545", "node RPC URL")
	chain := fs.String("chain", "ucn-testnet-1", "chain id")
	fs.Parse(args[1:])

	if *toHex == "" { fatal(fmt.Errorf("missing -to")) }
	toBytes, err := hex.DecodeString(strings.TrimPrefix(*toHex, "0x"))
	if err != nil { fatal(err) }
	if len(toBytes) != 32 { fatal(fmt.Errorf("addr must be 32 bytes")) }
	var to [32]byte
	copy(to[:], toBytes)

	amount, ok := new(big.Int).SetString(*amountStr, 10)
	if !ok { fatal(fmt.Errorf("bad amount")) }
	fee, ok := new(big.Int).SetString(*feeStr, 10)
	if !ok { fatal(fmt.Errorf("bad fee")) }

	w, err := wallet.Load(*file, *pass)
	if err != nil { fatal(err) }

	tx := &ledger.Transaction{
		ChainID: *chain, From: w.Address(), To: to,
		Amount: amount, Fee: fee, Nonce: *nonce,
	}
	if err := ledger.SignTransaction(w.KeyPair, tx); err != nil { fatal(err) }

	body, err := json.Marshal(tx)
	if err != nil { fatal(err) }
	resp, err := http.Post(*nodeURL+"/tx", "application/json", bytes.NewReader(body))
	if err != nil { fatal(err) }
	defer resp.Body.Close()
	if resp.StatusCode != 200 { fatal(fmt.Errorf("node returned %s", resp.Status)) }
	fmt.Println("transaction accepted by node")
	fmt.Printf("tx hash: %x\n", ledger.TxHash(tx))
}

func fatal(err error) { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
