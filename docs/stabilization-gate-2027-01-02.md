# UCN core stabilization gate

Audit date: 2027-01-02
Target branch: `work/ucn-core-stabilization-20270102`
Baseline: `d0464f4ec538c5bf1408bb970e3737b08e1469d3`

## Verified changes in this stabilization branch

- The branch is based directly on the integrated protocol baseline, not the legacy `main` branch.
- Genesis is pinned for testnet, staging, and mainnet. Startup no longer derives the genesis block from runtime parameters.
- Genesis validation checks the pinned block hash, state root, Merkle root, and all genesis fields, and rejects altered values.
- Independent SHA3-256 recomputation outside the Go implementation reproduced the three networks' state roots, block hashes, and Merkle roots exactly.
- The Genesis PR CI completed successfully: Go tests, vet, race tests, Windows tests/build, embedded UI/API smoke test, and PowerShell launcher parsing.
- CI triggers were extended to run on this stabilization branch and on pull requests targeting it.

## Confirmed release blockers (not yet resolved)

1. **Fork choice and reorganization:** canonical-chain selection and atomic ledger undo/replay are not complete. A node must not be called production-ready while competing valid branches can leave peers on different tips.
2. **Peer synchronization:** bounded range sync and periodic requests to connected peers exist. However, synchronization is limited to extensions of the current canonical tip; divergent-chain negotiation, fork-aware synchronization, and reorganization/replay are not implemented. Restart/reconnect and competing-peer recovery need multi-node regression evidence.
3. **Emission and supply:** staging/mainnet currently permit a base reward of 50 plus up to 500 task bonuses of 1 UCN per block. Ignoring integer-rounding dust, that schedules 550 × 210,000 × 2 = 231,000,000 UCN, while the hard ledger ceiling is 21,000,000 UCN. When a block reward would exceed remaining supply, the ledger rejects the block; because the reward is consensus-validated, this can halt the chain rather than smoothly end issuance. Do not launch mainnet until issuance is reconciled.
4. **Useful-computation verification:** configured spot checks are not used by the block verifier; validators currently recompute the full matrix multiplication. The intended verifiable-computation design is therefore not implemented as advertised.
5. **Task economics and propagation:** task submission is not yet a complete network-wide market with authenticated creator/payment semantics. Mining's random matrix work is not equivalent to paid customer work.
6. **Resource limits:** advertised maximum dimensions, task payload sizes, P2P frame limits, and block capacity require a consistent end-to-end resource budget.
7. **Operational evidence:** test three independent nodes across disconnect/reconnect, delayed/out-of-order blocks, invalid peer data, clock skew, restart, and database recovery; compare height, tip hash, state roots, balances, and nonces.

## Policy decisions required before changing consensus economics

- Whether the 21,000,000 UCN ceiling is a hard lifetime maximum for all issuance.
- Whether task rewards are newly minted UCN or are funded from transaction/task fees.
- Exact mainnet block reward, task reward, halving interval, and rounding behavior.

These values affect consensus and genesis identity. Do not silently change them in a patch.

## Release rule

This branch is a stabilization candidate, not a mainnet release. Do not create a permanent release tag or publish a mainnet binary until each blocker has an implementation, regression coverage, multi-node evidence, and a documented activation/migration plan. Keep the legacy `main` branch untouched.
