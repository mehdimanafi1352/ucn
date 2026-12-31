# UCN Genesis Block — Protocol Specification

The Genesis block is a fixed, network-wide checkpoint. It is defined by
immutable protocol constants and expected hash/state-root checkpoints shipped
with the node software. Nodes do not mine, solve proof of work, or compete to
create Genesis.

Genesis always has height 0. A new node validates the network's fixed Genesis,
stores it as its initial canonical block, and begins normal synchronization or
block production at height 1. The small deterministic hash calculation used
locally to reconstruct and verify the checkpoint is not mining and does not
require proof of work.

## Parameters (immutable)

| Parameter | Testnet | Staging | Mainnet |
|-----------|---------|---------|---------|
| Chain ID | `ucn-testnet-1` | `ucn-staging-1` | `ucn-mainnet-1` |
| Seed | `UCN/v1/testnet-genesis-2026-11-04` | `UCN/v1/staging-genesis-2026-11-04` | `UCN/v1/mainnet-genesis-2026-11-04` |
| Timestamp | 1762300000 | 1762300000 | 1793832000 |
| Consensus | Useful PoW (MatMul) | same | same |
| MatrixDimBase | 128 | 512 | 512 |
| Block reward | 10 | 50 | 50 |
| Halving interval | 1000 | 210000 | 210000 |
| Difficulty interval | 100 | 2016 | 2016 |
| Premine | 0 | 0 | 0 |
| Admin key | none | none | none |

## Fixed checkpoint derivation

The node reconstructs the exact Genesis data from the immutable constants:

1. `seedInput = chainID || "|" || seed || "|" || MatrixDimBase || "|" || timestamp`
2. `h = SHA3-256(seedInput)`
3. `StateRoot = h`
4. `MerkleRoot = SHA3-256("genesis-merkle|" + chainID)`
5. `Hash = SHA3-256(chainID || h || timestamp_uint64_be)`

The resulting hash and state root must match the published expected checkpoint
constants embedded in the node software. This is deterministic verification,
not proof-of-work mining.

## Node startup and first block

Every node, before joining the network:

1. Loads the immutable network definition for its Chain ID.
2. Reconstructs and validates the fixed Genesis hash and state root.
3. Stores Genesis as canonical block at height 0 if the database is new.
4. Rejects a database or peer chain whose Genesis checkpoint does not match.
5. Starts normal block processing at height 1, whose parent is Genesis.

Genesis is never downloaded from or controlled by a central server. The
checkpoint is distributed with the node software and can be independently
verified by every participant.

## Prohibited

- Runtime Genesis modification.
- Administrative overrides of Genesis parameters.
- Alternative Genesis generation for an existing Chain ID.
- Proof-of-work mining of Genesis by individual nodes.
- Premine, developer allocation, or hidden initial balances.

Any change to Genesis parameters requires launching a new network with
a new Chain ID. The existing network's Genesis is permanent.
