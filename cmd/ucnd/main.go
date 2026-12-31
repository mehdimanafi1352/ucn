package main

import (
	"context"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/genesis"
	"github.com/ucn/ucn/internal/logx"
	"github.com/ucn/ucn/internal/node"
)

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	chainID := flag.String("chain", "ucn-testnet-1", "chain id")
	dbPath := flag.String("db", "node.db", "path to node database")
	keyPath := flag.String("key", "node.key", "node identity key")
	port := flag.Int("port", 4001, "listen port")
	rpcAddr := flag.String("rpc", "127.0.0.1:8545", "RPC address")
	advertise := flag.String("advertise", "", "public multiaddr")
	minerKeyPath := flag.String("miner-key", "", "miner identity key (optional; defaults to -key)")
	rewardHex := flag.String("reward", "", "reward wallet pubkey hex (required for mining)")
	dim := flag.Int("dim", 128, "matmul dimension for built-in miner")
	var peers multiFlag
	flag.Var(&peers, "peer", "peer multiaddr (repeatable)")
	identityPath := flag.String("identity", "node.id", "libp2p Ed25519 identity file")
	noBrowser := flag.Bool("no-browser", false, "do not open the local node UI automatically")
	flag.Parse()

	logx.Info("Starting UCN node process")
	logx.Section("UCN NODE")

	kp, err := loadOrCreateKey(*keyPath)
	if err != nil {
		logx.Error("key: %v", err)
		os.Exit(1)
	}
	logx.Line("Node key: %s", *keyPath)
	logx.Line("Chain ID: %s", *chainID)

	gen, err := genesis.NetworkByChainID(*chainID)
	if err != nil {
		logx.Error("chain: %v", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	n, err := node.New(ctx, node.Config{DBPath: *dbPath,
		ChainID: *chainID,
		ListenAddrs: []string{
			fmt.Sprintf("/ip4/0.0.0.0/udp/%d/quic-v1", *port),
			fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", *port),
		},
		Identity:     kp,
		IdentityPath: *identityPath,
		Params:       gen.Params,
	})
	if err != nil {
		logx.Error("node: %v", err)
		os.Exit(1)
	}

	logx.Line("PeerID: %s", n.Host().PeerID())
	logx.Line("RPC: http://%s", *rpcAddr)

	adv := n.Host().AdvertisedAddrs(ctx, *port, *advertise)
	if len(adv) == 0 {
		logx.Warn("Public IP not detected; node works on local network only.")
	} else {
		for _, a := range adv {
			logx.Line("Advertised: %s", a)
		}
	}

	logx.Line("Chain Height: #%d | Mempool: %d", n.Height(), n.MempoolSize())
	logx.Line("Initial Premine: 0 (Fair Launch)")
	logx.Line("Membership: open (no whitelist, no admin key, no approval)")
	logx.EndSection()

	logx.Info("Listening addresses:")
	for _, a := range n.Host().Addrs() {
		logx.Line("  %s", a.String())
	}

	for _, p := range peers {
		logx.Info("Connecting to %s ...", p)
		if err := n.Host().Connect(ctx, p); err != nil {
			logx.Warn("connect %s: %v", p, err)
			continue
		}
		logx.Info("connected to %s", p)
	}
	// Start bounded, sequential catch-up immediately after bootstrap peers connect.
	n.SyncFromPeers(ctx)

	go func() {
		err := n.StartRPC(ctx, *rpcAddr, func() {
			// Only open the UI after this process has successfully bound the RPC port.
			// This prevents an unrelated older node on the same port from being mistaken for this node.
			if !*noBrowser {
				go openUIWhenReady(ctx, *rpcAddr)
			}
		})
		if err != nil {
			log.Printf("[rpc] error: %v", err)
		}
	}()

	// Built-in mining (only if -reward is given)
	if *rewardHex != "" {
		rewardBytes, err := hex.DecodeString(strings.TrimPrefix(*rewardHex, "0x"))
		if err != nil || len(rewardBytes) == 0 {
			logx.Error("bad -reward hex: %v", err)
			os.Exit(1)
		}
		minerKP := kp
		if *minerKeyPath != "" && *minerKeyPath != *keyPath {
			minerKP, err = loadOrCreateKey(*minerKeyPath)
			if err != nil {
				logx.Error("miner key: %v", err)
				os.Exit(1)
			}
		}
		short := rewardBytes; if len(short) > 4 { short = short[:4] }; logx.Info("Built-in mining enabled (dim=%d, reward=%x...)", *dim, short)
		n.StartMiningWithKey(ctx, rewardBytes, *dim, minerKP)
		_ = minerKP
	}

	logx.Info("Application startup complete.")
	if err := n.Start(ctx); err != nil {
		logx.Error("start: %v", err)
	}
}


func localUIURL(rpcAddr string) (string, error) {
	host, port, err := net.SplitHostPort(rpcAddr)
	if err != nil {
		return "", fmt.Errorf("invalid RPC address %q: %w", rpcAddr, err)
	}
	switch host {
	case "", "0.0.0.0", "::", "[::]":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/", nil
}

func openUIWhenReady(ctx context.Context, rpcAddr string) {
	uiURL, err := localUIURL(rpcAddr)
	if err != nil {
		log.Printf("[ui] cannot determine local UI address: %v", err)
		return
	}
	log.Printf("[ui] waiting for node API at %s", uiURL)
	client := &http.Client{Timeout: time.Second}
	deadline, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		req, reqErr := http.NewRequestWithContext(deadline, http.MethodGet, uiURL+"api/health", nil)
		if reqErr == nil {
			resp, getErr := client.Do(req)
			if getErr == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					if err := launchBrowser(uiURL); err != nil {
						log.Printf("[ui] browser could not be opened: %v; open %s manually", err, uiURL)
					} else {
						log.Printf("[ui] opened %s", uiURL)
					}
					return
				}
			}
		}
		select {
		case <-deadline.Done():
			if ctx.Err() == nil {
				log.Printf("[ui] node API did not become ready; open %s manually", uiURL)
			}
			return
		case <-ticker.C:
		}
	}
}

func launchBrowser(target string) error {
	var command string
	var args []string
	switch runtime.GOOS {
	case "windows":
		command, args = "rundll32.exe", []string{"url.dll,FileProtocolHandler", target}
	case "darwin":
		command, args = "open", []string{target}
	default:
		command, args = "xdg-open", []string{target}
	}
	return exec.Command(command, args...).Start()
}

func loadOrCreateKey(path string) (*crypto.MLDSAKeyPair, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			kp, gerr := crypto.GenerateMLDSA65KeyPair()
			if gerr != nil {
				return nil, gerr
			}
			seed := kp.Private.Bytes()
			if werr := os.WriteFile(path, seed, 0o600); werr != nil {
				return nil, werr
			}
			return kp, nil
		}
		return nil, err
	}
	priv, err := crypto.MLDSA65PrivateKeyFromSeed(data)
	if err != nil {
		return nil, err
	}
	return &crypto.MLDSAKeyPair{Private: priv, Public: priv.PublicKey()}, nil
}
