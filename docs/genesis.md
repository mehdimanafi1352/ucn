# UCN Genesis Block — Protocol Specification

The Genesis block is generated deterministically by code from immutable
protocol constants. It is never written by hand, never randomized, and
never modified at runtime.

## Parameters (immutable)

| Parameter | Testnet | Staging | Mainnet |
|-----------|---------|---------|---------|
| Chain ID | `ucn-testnet-1` | `ucn-staging-1` | `ucn-mainnet-1` |
| Seed | `UCN/v1/testnet-genesis-2026-11-04` | `UCN/v1/staging-genesis-2026-11-04` | `UCN/v1/mainnet-genesis-2026-11-04` |
| Timestamp | 1762300000 | 1762300000 | 1762300000 |
| Consensus | Useful PoW (MatMul) | same | same |
| MatrixDimBase | 128 | 512 | 512 |
| Block reward | 10 | 50 | 50 |
| Halving interval | 1000 | 210000 | 210000 |
| Difficulty interval | 100 | 2016 | 2016 |
| Premine | 0 | 0 | 0 |
| Admin key | none | none | none |

## Derivation

1. `seedInput = chainID || "|" || seed || "|" || MatrixDimBase || "|" || timestamp`
2. `h = SHA3-256(seedInput)`
3. `StateRoot = h`
4. `MerkleRoot = SHA3-256("genesis-merkle|" + chainID)`
5. `Hash = SHA3-256(chainID || h || timestamp_uint64_be)`

## Startup validation

Every node, before joining the network:

1. Rebuilds the Genesis block from protocol constants.
2. Computes its hash and state root.
3. Compares against the expected checkpoint for that network.
4. Refuses to start if any value differs.

## Prohibited

- Runtime Genesis modification.
- Administrative overrides of Genesis parameters.
- Alternative Genesis generation.
- Premine, developer allocation, or hidden initial balances.

Any change to Genesis parameters requires launching a new network with
a new Chain ID. The existing network's Genesis is permanent.
