# UCN production-readiness audit

Audit date: 2026-12-28

Status: **not ready for public testnet or mainnet**. The items below are protocol and deployment blockers, not reasons to reduce the existing implementation.

## Corrections implemented on the hardening branch

- Block records, ledger effects, and included task lifecycle records are committed in one Badger transaction on local and peer block-application paths.
- Task commitment, payload identity, creator key format, and verified status are checked before accepting a task in a block.
- The block producer signature is checked before expensive task computation.
- Database corruption or an open failure no longer causes the node to silently initialize an empty replacement ledger.
- Task admission is duplicate-safe and bounded by queue count and memory; request size, nonce size, metadata size, and deadline inputs are bounded.
- P2P writes handle short writes; peer rate-limit state has a hard memory bound and stale-bucket eviction.
- Wallet RPC rejects path traversal, validates request JSON, restricts read endpoints to GET, and disables response caching.
- UI dependencies were upgraded to Vite 8.4.6 and @vitejs/plugin-react 6.4.0; CI reports zero npm audit vulnerabilities.
- CI now runs Go tests, go vet, race-enabled tests, Windows tests/build, UI build, and npm audit.

## Protocol blockers before public release

1. **Canonical fork choice and reorganization:** the current node accepts extensions of its canonical tip; complete cumulative-work fork choice and atomic ledger undo/replay are not implemented.
2. **Multi-peer synchronization:** range sync, gap recovery, peer failover, and recovery across divergent peers remain incomplete.
3. **Block time validation:** block timestamps are used by difficulty retargeting, but consensus does not yet enforce a deterministic parent-time/median-time rule and a bounded future-time policy.
4. **Emission schedule versus supply cap:** mainnet/staging parameters permit up to 550 UCN per block (50 base + 500 task bonuses). With a 210,000-block halving interval, the theoretical geometric emission is about 231 million UCN, while the ledger cap is 21 million. The current ledger rejects issuance above the cap rather than smoothly ending rewards; the reward schedule must be reconciled before mainnet.
5. **Useful-computation verification:** validators currently recompute the full matrix multiplication. The configured spot-check count is not used by the block verifier, so the current implementation does not yet provide the intended lower-cost verifiable-computation validation.
6. **Task network semantics:** task submissions are not yet propagated as a first-class P2P message, and creator authorization/payment semantics are not yet a complete network-wide task market. Auto-mining is explicitly random matrix work, not a client task.
7. **Transport and block sizing:** the P2P/RPC frame limits and task payload limits are not yet reconciled with the advertised maximum matrix dimension and multi-task block capacity.
8. **Multi-node and recovery validation:** independent-node integration tests, disconnect/reconnect recovery, reorg tests, and an authorized network security assessment remain required.

## Release gate

Do not label the network mainnet-ready until each protocol blocker has an implementation, regression tests, multi-node evidence, and a documented migration/activation plan. Preserve the current branch and mainnet parameters until the emission and protocol-version decisions are explicitly resolved.
