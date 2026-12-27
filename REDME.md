# UCN - Ultra Compact Network

A post-quantum blockchain written in Go.

## Overview

UCN is a Layer-1 blockchain designed to resist quantum computer attacks.
It uses ML-DSA-65 for signatures and ML-KEM-768 for key exchange (both NIST standards).

## Features

- Post-quantum cryptography (ML-DSA-65, ML-KEM-768, pqnoise)
- Proof of Useful Work (matrix multiplication tasks)
- Checkpoints every 100 blocks
- Fair launch (no premine, no ICO)
- Single portable binary (ucnd.exe)

## Build

    cd D:\ucn
    go build -trimpath -ldflags="-s -w" -o build\ucnd.exe ./cmd/ucnd

## Run Testnet

    cd D:\ucn\testnet
    testnet.bat

## Networks

| Network | Chain ID | P2P | RPC |
|---------|----------|-----|-----|
| Testnet | ucn-testnet-1 | 4001 | 8545 |
| Mainnet | ucn-mainnet-1 | 5001 | 8546 |

## Project Structure

    D:\ucn\
      build\          compiled binaries
      cmd\            entry points (ucnd, genhash, ...)
      internal\       core packages
        consensus\    block validation
        crypto\       ML-DSA-65, ML-KEM-768, AES-GCM
        genesis\      network definitions
        ledger\       transactions, balances
        miner\        mining logic
        node\         node, RPC, wallet RPC
        p2p\          libp2p with pqnoise
        state\        BadgerDB storage
        wallet\       wallet (BIP-39, AES-GCM)
        checkpoint\   checkpoint logic
      testnet\        testnet data
      mainnet\        mainnet data
      ui\             React UI

## Security

- Signatures: ML-DSA-65 (NIST FIPS 204)
- Key exchange: ML-KEM-768 (NIST FIPS 203)
- P2P: pqnoise
- Wallet: AES-256-GCM + Argon2id

Status: Testnet only. Do not use with real funds.

## Roadmap

- [x] Core blockchain
- [x] Post-quantum crypto
- [x] Mining
- [x] P2P networking
- [x] Checkpoints
- [x] Wallet
- [x] React UI
- [ ] Two-node test
- [ ] Security audit
- [ ] Mainnet launch

## License

MIT