# UCN production-readiness audit

Audit date: 2026-12-28

Status: **not ready for public testnet or mainnet**. The items below are protocol and deployment blockers, not reasons to reduce the existing implementation.

## Corrections implemented on the hardening branch

- Block records, ledger effects, and included task lifecycle records are committed in one Badger transaction on local and peer block-application paths.
- Task commitment, payload identity, creator key format, and verified status are checked before accepting a task in a block.
- The block producer signature is checked before expensive task computation.
- Database corruption or an open failure no longer causes the node to silently initialize an empty replacement ledger.
- Task admission is duplicate-safe and bounded by queue count and memory; expired tasks are removed without starving later work; request size, nonce size, metadata size, and deadline inputs are bounded.
- The transaction mempool is bounded by count and bytes, stores isolated transaction copies, and relays only newly accepted transactions; accepted blocks are relayed across peers without duplicate gossip.
- Encoded blocks have a 4 MiB consensus limit, transaction-count validation, and size-aware construction; task result hashes and transaction signatures are committed into block roots; P2P envelopes have an 8 MiB cap and inbound stream concurrency is bounded.
- Genesis identity commits to all consensus parameters and protocol limits. Transaction, block, task-commitment, and P2P signature domains are versioned for protocol v2; task IDs bind task type and deadline.
- Startup verifies a contiguous canonical block-key sequence with no fixed 100,000-height ceiling, checks recovered block links, roots, task identities, producer signatures, and stored genesis against the configured network, and opens P2P only after state recovery.
- The RPC listener refuses non-loopback binds; remote access must be provided through an authenticated reverse proxy.
- P2P writes handle short writes; peer rate-limit state has a hard memory bound and stale-bucket eviction.
- Wallet RPC rejects path traversal, validates request JSON, restricts read endpoints to GET, and disables response caching.
- UI dependencies were upgraded to Vite 8.4.6 and @vitejs/plugin-react 6.4.0; CI reports zero npm audit vulnerabilities.
- CI now runs Go tests, go vet, race-enabled tests, Windows tests/build, UI build, and npm audit.

## Protocol blockers before public release

1. **Canonical fork choice and reorganization:** the current node accepts extensions of its canonical tip; complete cumulative-work fork choice and atomic ledger undo/replay are not implemented.
2. **Multi-peer synchronization:** range sync, gap recovery, peer failover, and recovery across divergent peers remain incomplete.
3. **Block time validation:** median-time-past and a two-hour future-drift bound are now enforced; multi-node clock-skew and restart tests are still required.
4. **Emission schedule versus supply cap:** mainnet/staging parameters permit up to 550 UCN per block (50 base + 500 task bonuses). With a 210,000-block halving interval, the theoretical geometric emission is 230.16 million UCN; even two tasks per block schedule 21.21 million UCN. The ledger cap is 21 million and rejects issuance above it rather than smoothly ending rewards; the reward schedule must be reconciled before mainnet.
5. **Useful-computation verification:** validators currently recompute the full matrix multiplication. The configured spot-check count is not used by the block verifier, so the current implementation does not yet provide the intended lower-cost verifiable-computation validation.
6. **Task network semantics:** task submissions are not yet propagated as a first-class P2P message, and creator authorization/payment semantics are not yet a complete network-wide task market. Auto-mining is explicitly random matrix work, not a client task.
7. **Transport and block sizing:** the P2P/RPC frame limits and task payload limits are not yet reconciled with the advertised maximum matrix dimension and multi-task block capacity.
8. **Multi-node and recovery validation:** independent-node integration tests, disconnect/reconnect recovery, reorg tests, and an authorized network security assessment remain required.

## Release gate

Do not label the network mainnet-ready until each protocol blocker has an implementation, regression tests, multi-node evidence, and a documented migration/activation plan. Preserve the current branch and mainnet parameters until the emission and protocol-version decisions are explicitly resolved.
