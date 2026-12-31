# UCN Protocol Completion Requirements

Status: engineering specification and implementation gate. This document does not claim that the listed capabilities are already implemented.

## Project objective

Build UCN as an independently operated, decentralized blockchain with:
- a clearly specified and measurable consensus protocol;
- a post-quantum cryptographic migration path;
- useful-computation participation only where submitted work can be independently verified;
- native assets and smart-contract execution;
- a native decentralized exchange and liquidity pools;
- an explorer and wallet backed only by UCN node/indexer APIs.

The phrase "third-generation" is a project goal, not a technical acceptance criterion by itself. Each capability must pass the tests below before being described as operational.

## Inventory-first rule — mandatory before implementation

This project is an incremental completion effort, not a rewrite. Existing working UCN code, protocols, APIs, tests, and UI must be reused. Do not reimplement a capability merely because it appears in this document.

Before proposing or coding any feature:
1. Inspect the current repository and identify the exact implementation, files, APIs, tests, and runtime status already present.
2. Classify each requirement as: implemented and tested; implemented but insufficiently tested; partially implemented; or missing.
3. For implemented capabilities, add only missing tests, hardening, or compatibility work. Do not replace them.
4. For partial capabilities, extend the existing implementation and preserve backward compatibility where possible.
5. Implement from scratch only when the capability is demonstrably absent and no existing component can be extended.
6. Record evidence (file paths, symbols, test names/results, and remaining gaps) before changing code.

The first deliverable is an evidence-based gap matrix, not new protocol code. No broad refactor, consensus replacement, UI rewrite, or duplicate subsystem is authorized by this document.

## Non-negotiable engineering rules

1. Do not replace or weaken the current consensus, transaction validation, or state-transition rules without a written protocol design and regression tests.
2. Do not introduce a privileged founder/administrator mint, hidden treasury, privileged validator, or special consensus weight.
3. Do not display mock balances, fabricated transactions, simulated liquidity, invented AI work, or placeholder market prices as live network data.
4. Preserve existing working UI sections and APIs during incremental changes. Add compatibility or explicit migrations rather than silently removing features.
5. Every consensus-affecting change must be tested across independently started nodes, including disagreement, restart, replay, malformed input, and network partition cases.
6. A successful compile or single-node smoke test is not evidence of decentralization, security, post-quantum resistance, or production readiness.

## Workstream A — protocol and consensus audit

Before changing consensus:
- document block format, transaction format, state-transition function, fork-choice rule, difficulty/target adjustment, reward issuance, finality assumptions, peer synchronization, and checkpoint behavior;
- identify every source of nondeterminism and every privileged or centralized assumption;
- define adversarial tests for double-spends, replay, invalid state roots, conflicting blocks, eclipse/partition conditions, and resource-exhaustion inputs;
- record current behavior and baseline test results.

Deliverable: protocol specification, threat model, and reproducible multi-node baseline. No consensus redesign should be merged before this baseline exists.

## Workstream B — post-quantum cryptography

- Inventory all cryptographic uses: account keys, transaction signatures, node identity, peer authentication, checkpoints, and any key derivation or transport encryption.
- Select standardized post-quantum signature schemes through an explicit design review. Evaluate ML-DSA and SLH-DSA where appropriate; do not confuse ML-KEM (key establishment) with a digital-signature scheme.
- Specify key/address encoding, signature verification, transaction-size limits, fees, storage impact, hardware cost, and version negotiation.
- Design a versioned migration with explicit legacy-key handling and replay protection. Consider hybrid classical/post-quantum authentication only with a documented threat model.
- Add known-answer tests, malformed-signature tests, cross-implementation vectors, and compatibility tests before enabling the scheme on a live chain.

Acceptance: every enabled signature path is covered by deterministic test vectors and nodes reject invalid signatures consistently. Do not label UCN "post-quantum secure" until the full relevant attack surface and migration are reviewed.

## Workstream C — useful-computation consensus

AI/computation work must not be treated as useful merely because a miner claims to have run it.

Design requirements:
- Define a bounded task format, deterministic input representation, resource limits, deadlines, and task lifecycle.
- Define how independent nodes verify a result. Prefer deterministic verification, proof systems, redundant execution, or challenge/appeal mechanisms with quantified cost and security assumptions.
- Define Sybil resistance, collusion resistance, duplicate-work handling, task availability, invalid-result penalties, and dispute resolution.
- Specify how task selection and reward allocation interact with block production without allowing unverifiable AI outputs to decide consensus.
- Ensure ordinary block validation remains possible for nodes that do not execute expensive AI workloads, unless the protocol explicitly and safely specifies otherwise.
- Do not award consensus weight for unverifiable work. Do not burn or mint rewards based on unverified claims.

Acceptance: publish a formal threat model and adversarial simulations; show that independent nodes reach the same result and reward decision from the same on-chain data.

## Workstream D — native assets and smart contracts

Specify and implement:
- asset identifiers, issuance authority, supply caps, decimals, transfer rules, burn rules, and metadata commitments;
- contract bytecode/runtime, deterministic execution, gas/resource metering, state storage, versioning, and failure semantics;
- transaction authorization, nonce/replay rules, and state-root updates;
- upgrade and migration rules that do not grant hidden unilateral control.

Acceptance: deterministic execution across node implementations, state-transition tests, resource-exhaustion tests, and multi-node conformance tests.

## Workstream E — DEX and liquidity pools

Build only after asset and contract/state-transition rules are stable.

Requirements:
- on-chain atomic settlement; no centralized Matcher or external Data Service dependency;
- explicit pool invariant and fee model, including rounding and integer-arithmetic rules;
- add/remove liquidity, share accounting, swaps, minimum-output/deadline protections, and deterministic event records;
- define oracle policy separately; do not imply a safe price oracle exists merely because a pool exists;
- test re-entrancy or equivalent execution hazards, arithmetic overflow, rounding, sandwich/MEV exposure, stale quotes, and pool-drain scenarios.

Acceptance: invariant/property tests, adversarial simulations, and multi-node execution equivalence. UI must read pool state from UCN APIs.

## Workstream F — explorer, indexer, and wallet integration

- Keep the supplied Explorer ZIP's layout and structure unchanged unless a separate UI change is approved.
- Remove external network endpoints and replace them with UCN-owned node/indexer APIs.
- Implement missing backend APIs before exposing their screens as operational.
- Index blocks, transactions, addresses, assets, contract events, DEX trades, and liquidity events with reorg-safe rollback/replay.
- Clearly distinguish unavailable, unindexed, and zero-value states.
- The wallet must verify transaction status and balances against the node; no fake success state.

Acceptance: API contract tests, indexer reorg tests, end-to-end tests against a local multi-node UCN network, and a packaged-binary test proving the embedded UI calls the same UCN instance.

## Delivery gates

Each workstream must be delivered in small reviewable commits:
1. design and threat model;
2. implementation;
3. unit/property tests;
4. multi-node integration tests;
5. security review and documented limitations;
6. UI/API integration only after backend acceptance.

Do not merge a workstream as complete when only its interface, mock data, build, or single-node happy path exists.

## Initial implementation order

1. Produce an evidence-based gap matrix for the existing repository and current test coverage.
2. For each workstream, retain all passing existing implementations and tests; list only concrete missing or defective items.
3. Add regression tests around existing behavior before modifying it.
4. Extend existing modules and APIs to close verified gaps. Introduce a new module only if no suitable existing component exists.
5. Integrate and test only the newly added or changed behavior, including multi-node tests where consensus or state is affected.
6. Update documentation and UI labels to reflect verified capability status.

This sequence is a dependency order, not a claim that the repository lacks these features. Reuse is the default; replacement or reimplementation requires evidence and explicit technical justification.
