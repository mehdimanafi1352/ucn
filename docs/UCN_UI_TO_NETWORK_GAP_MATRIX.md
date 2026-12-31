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
