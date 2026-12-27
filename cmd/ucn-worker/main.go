package main

import (
    "context"
    "flag"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/ucn/ucn/internal/crypto"
    "github.com/ucn/ucn/internal/genesis"
    "github.com/ucn/ucn/internal/logx"
    "github.com/ucn/ucn/internal/miner"
)

func main() {
    chainID := flag.String("chain", "ucn-testnet-1", "chain id")
    keyPath := flag.String("key", "worker.key", "worker identity key")
    dim := flag.Int("dim", 128, "matmul dimension")
    interval := flag.Duration("interval", 15*time.Second, "mining interval")
    flag.Parse()

    logx.Info("Starting UCN worker process")
    logx.Section("UCN WORKER")

    kp, err := loadOrCreateKey(*keyPath)
    if err != nil { logx.Error("key: %v", err); os.Exit(1) }

    gen, err := genesis.NetworkByChainID(*chainID)
    if err != nil { logx.Error("chain: %v", err); os.Exit(1) }

    logx.Line("Chain ID: %s", *chainID)
    logx.Line("Worker key: %s", *keyPath)
    logx.Line("MatMul dim: %d", *dim)
    logx.Line("Interval: %s", *interval)
    logx.EndSection()

    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    m := &miner.Miner{KP: kp, ChainID: *chainID, Params: gen.Params}
    var height uint64
    var prev [32]byte

    for {
        select {
        case <-ctx.Done():
            logx.Info("worker stopped")
            return
        case <-time.After(*interval):
            blk, err := m.MineOne(ctx, height+1, prev, *dim)
            if err != nil { log.Printf("mine: %v", err); continue }
            height = blk.Height
            prev = blk.Hash
            logx.Info("mined block #%d hash=%x reward=%d dim=%d", blk.Height, blk.Hash[:6], blk.Reward, blk.Dim)
        }
    }
}

func loadOrCreateKey(path string) (*crypto.MLDSAKeyPair, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        if os.IsNotExist(err) {
            kp, gerr := crypto.GenerateMLDSA65KeyPair()
            if gerr != nil { return nil, gerr }
            if werr := os.WriteFile(path, kp.Private.Bytes(), 0o600); werr != nil { return nil, werr }
            return kp, nil
        }
        return nil, err
    }
    priv, err := crypto.MLDSA65PrivateKeyFromSeed(data)
    if err != nil { return nil, err }
    return &crypto.MLDSAKeyPair{Private: priv, Public: priv.PublicKey()}, nil
}
