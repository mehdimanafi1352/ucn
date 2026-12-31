# UCN UI-to-Network Gap Matrix (Initial Source Audit)

Branch: `protocol/third-gen-post-quantum-useful-consensus`

This inventory records what the current UI exposes and what the current Go node source appears to provide. It is a source-level mapping, not a claim that every route has passed runtime integration tests. The Windows executable smoke test currently checks embedded UI delivery, the health API, and same-origin API preflight; feature-specific end-to-end tests remain outstanding.

| UI area | Existing node-side evidence | Initial status | Remaining work |
|---|---|---|---|
| Dashboard | `/health` and `/peers` in `internal/node/http.go` | Implemented at source level | Add runtime/UI integration checks for each displayed field |
| Wallet | Create, restore, load, address, balance, transactions, proof, send handlers in `internal/node/wallet_rpc.go` | Implemented at source level | Verify complete wallet lifecycle, error cases, transaction confirmation and network switching end to end |
| Explorer | `/blocks`, `/getblock`, `/gettx`, `/address`, `/mempool` in `internal/node/explorer_rpc.go` | Implemented at source level | Add route and pagination/performance tests; verify large-chain lookup behavior |
| Mining | `/mine/start`, `/mine/stop`, `/mine/status` in `internal/node/mine.go` | Implemented at source level | Verify start/stop lifecycle and reward receipt with a running node |
| Compute tasks | `/task/submit`, `/task/list`, `/task/get` in `internal/node/task_rpc.go`; task claiming is present in `internal/node/mine.go` | Partial | The UI currently submits a demonstration MatMul payload. A complete paid marketplace, task-result lifecycle, settlement, disputes and verified customer workflow are not established by these endpoints |
| Exchange / DEX | No exchange/order-book/AMM API is registered in the current node HTTP mux | Missing | Implement protocol-side orders or AMM, shared state, deterministic matching/settlement, pool accounting and tests before enabling UI actions |
| Payment gateway | No fiat/USDT deposit-monitoring or payment-confirmation API is registered in the current node HTTP mux | Missing | Define gateway trust model, payment verification and settlement before enabling |
| Price chart | UI chart intentionally has no connected price source | Missing data source | Add a trustworthy market data source only after a real market exists; do not fabricate prices |
| Settings | Theme, accent and density are local UI preferences; RPC base is a client-side setting | Partial / client-side | Keep UI preferences local. Add node configuration controls only when corresponding safe node APIs exist |

## UI behavior applied in this branch

- Existing navigation pages are retained.
- Exchange and gateway pages remain visible but are inactive placeholders.
- Browser-local mock order books, manual invoice payment marking and mock payment flows are no longer reachable from the main app.
- No fake balances, orders, deposits, confirmations or prices are introduced.
- Existing Dashboard, Wallet, Explorer, Mining and Compute pages are retained pending endpoint-level runtime verification.

## Completion rule

Do not rebuild a feature that is already present. For every row, update the status only after tests provide evidence. Implement only missing capabilities or the specific unverified/incomplete parts. The UI must be re-enabled only when the corresponding network API and its tests are ready.

## Pre-multinode source audit (2026-12-31)

The following findings are blockers or explicit limitations observed in the current branch source. They are not runtime-test results.

| Priority | Area | Source evidence | Required correction before multi-miner testing |
|---|---|---|---|
| BLOCKER | Fork choice / reorganization | `internal/node/node.go`: `onBlock` accepts only a block extending the exact current tip. Its own comment states that fork switching requires ledger undo/replay. The fork index is populated only after a canonical extension is applied; competing valid blocks are discarded. | Implement and test deterministic fork-choice plus atomic state rollback/replay (or an equally safe canonical-state rebuild). Do not run a multi-miner network while nodes can remain on incompatible tips. |
| PARTIAL | P2P propagation / peer catch-up | Added peer-excluding relay for validated transactions and blocks; transaction gossip uses a bounded 10,000-entry seen-hash cache. Startup now requests the first missing block from connected bootstrap peers and advances sequentially. Automated three-node line-topology and disconnect/reconnect tests are still required. | Add peer status/height exchange and retry/fallback sync sessions; add integration tests for three-node relay, stale peers, disconnects, and restart recovery. |\n| BLOCKER | Synchronization recovery | `requestSync`, `onGetBlk`, and `onBlkResp` exchange one block per request. A response with a nonmatching height/parent is silently discarded; there is no demonstrated alternate-peer retry or recovery strategy. | Add bounded, retryable sync sessions with peer fallback, validation, timeout/cancellation, and restart recovery; test gaps, stale responses, disconnects, and divergent peers. |
| HIGH | Distributed compute-task visibility | `task/submit` adds work to the submitting node's local task pool/store. P2P message types currently include tx, block, getblk, and blkresp only; there is no task announcement/gossip path. | Decide and implement deterministic task publication/availability across nodes, duplicate handling, expiry, assignment and result lifecycle. Until then, do not describe the task pool as a network-wide marketplace. |
| HIGH | P2P sender/transport binding | `DecodeEnvelope` verifies the ML-DSA envelope signature, but the handler receives the libp2p remote peer separately and the current dispatch path does not bind `SenderPub` to that remote peer identity. | Define the peer identity model and bind authenticated application identities to transport identities, or explicitly document and test why the separation is safe. |
| HIGH | RPC request parsing | `/tx`, `/block`, wallet create/restore/load/send, and mining start now use the shared bounded strict JSON decoder (1 MiB for wallet/mining requests). The task submission handler still uses an unbounded direct decoder. | Apply the shared decoder with a payload limit aligned to the P2P frame/block limits to task submission; add route-level malformed, oversized, and trailing-JSON tests before exposing RPC beyond loopback. |

### Gate for multi-node testing

A limited follower-sync experiment may be run only after the operator explicitly chooses a single-miner topology and the sync path is tested. A multi-miner/equal-node test remains blocked until fork choice and canonical ledger rollback/replay are implemented and covered by automated tests. This gate does not certify mainnet readiness.
