# UCN Whitepaper

Version: 1.0 (Draft)
Date: December 2026
Status: Testnet

## Abstract

UCN (Ultra Compact Network) is a post-quantum Layer-1 blockchain.
Unlike Bitcoin and Ethereum (which use ECDSA and are vulnerable to Shor's algorithm),
UCN uses NIST-standardized post-quantum algorithms from day one:
ML-DSA-65 for signatures and ML-KEM-768 for key exchange.
UCN introduces Proof of Useful Work (miners perform verifiable matrix tasks)
and uses checkpoints every 100 blocks for efficient sync and tamper detection.

## 1. The Problem

### 1.1 Quantum Threat

Blockchain security relies on ECDSA signatures.
Shor's algorithm can break ECDSA on a sufficiently powerful quantum computer.
Bitcoin and Ethereum are aware but migration is a multi-year process.

### 1.2 Wasted Work

Bitcoin's Proof of Work consumes energy for computations with no value outside security.

## 2. The Solution

### 2.1 Post-Quantum Cryptography

- ML-DSA-65 (NIST FIPS 204) for signatures
- ML-KEM-768 (NIST FIPS 203) for key exchange
- pqnoise for P2P transport encryption

### 2.2 Proof of Useful Work

Miners perform matrix multiplication tasks.
Tasks are verifiable by any node.
Rewards are given for valid tasks.

### 2.3 Checkpoints

Every 100 blocks, a checkpoint is created.
Checkpoints reduce sync time and detect tampering.
Stored separately from blocks (no change to block hash).

## 3. Architecture

### 3.1 Layers

    UI (React)
      |
    RPC (HTTP, CORS)
      |
    Node (Go)
      - Consensus (validate, PoW)
      - Ledger (transactions)
      - Mempool
      - P2P (libp2p + QUIC + pqnoise)
      - Storage (BadgerDB)

### 3.2 Block Structure

    Height         uint64
    PrevHash       [32]byte
    Timestamp      int64
    Producer       []byte
    Tasks          [][32]byte
    MerkleRoot     [32]byte
    StateRoot      [32]byte
    Dim            int
    Reward         uint64
    Transactions   []*Transaction
    TxRoot         [32]byte
    Nonce          uint64
    DifficultyBits uint8
    RewardAddress  []byte
    Hash           [32]byte
    Signature      []byte

### 3.3 Consensus

- Block time: 10 seconds (testnet)
- Difficulty adjustment: every 100 blocks (dead-band)
- Block reward: 10 UCN + 1 per task, halving every 1000 blocks
- Finality depth: 6 blocks

### 3.4 Cryptography

| Purpose | Algorithm | Standard |
|---------|-----------|----------|
| Signatures | ML-DSA-65 | NIST FIPS 204 |
| Key exchange | ML-KEM-768 | NIST FIPS 203 |
| Hashing | SHA3-256, BLAKE3 | NIST / public |
| Wallet | AES-256-GCM + Argon2id | NIST / RFC 9106 |
| P2P | pqnoise | Post-quantum noise |

## 4. Tokenomics

- No premine (0 UCN at genesis)
- Fair launch (all coins mined)
- Block reward: 10 UCN (testnet), halving every 1000 blocks
- Task reward: 1 UCN per verified task
- Distribution: 100% to miners
- No dev fund, no ICO
- Tx fee: 0 (testnet)

## 5. Roadmap

| Phase | Milestone | Status |
|-------|-----------|--------|
| 1 | Core blockchain | Done |
| 2 | Post-quantum crypto | Done |
| 3 | Mining (PoUW) | Done |
| 4 | P2P networking | Done |
| 5 | Checkpoints | Done |
| 6 | Wallet | Done |
| 7 | React UI | Done |
| 8 | Two-node test | In progress |
| 9 | Security audit | Planned |
| 10 | Mainnet launch | Planned |

## 6. Risks

### 6.1 Technical

- Post-quantum crypto is new; unknown attacks may exist
- PoUW verification must be robust
- Not optimized for high throughput

### 6.2 Economic

- No adoption yet
- High volatility
- Regulatory uncertainty

### 6.3 Security

- 51% attack possible (as with any PoW)
- Future quantum advances could break current schemes
- Young codebase; bugs expected

## 7. Conclusion

UCN is an experiment: a blockchain for a post-quantum future,
with fair launch and useful work.
It is not ready for production.

Status: Testnet only. Do not use with real funds.