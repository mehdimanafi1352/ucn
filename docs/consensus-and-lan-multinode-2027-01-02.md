# UCN consensus and LAN multi-node test profile

Date: 2027-01-02
Branch: `work/ucn-core-stabilization-20270102`
Status: testnet decision and operational test profile; not a mainnet release declaration.

## 1. Consensus selected for the first multi-node test

UCN testnet will retain the current permissionless Useful-Work Proof-of-Work (U-WPoW) design:

1. A block producer performs the protocol's deterministic matrix-computation workload and constructs a candidate block.
2. The candidate must satisfy the configured SHA3-based proof-of-work difficulty and carry a valid ML-DSA producer signature.
3. Every receiving node independently validates the block, its proof, task results, transactions, reward, timestamp, and parent linkage before applying it.
4. No privileged founder node, administrator mint key, whitelist, or validator committee is introduced.
5. The testnet does not treat arbitrary AI model output as consensus evidence. Matrix multiplication is useful computation, but it is not by itself proof that a real customer requested or paid for a job.

This is a hybrid useful-computation/PoW design, not a BFT finality protocol. Temporary competing tips remain possible in a distributed network. The current node code does not yet implement complete fork-choice, ledger undo/replay, or fork-aware synchronization. Therefore this decision does **not** claim that forks are impossible or that the chain has deterministic finality.

### Verification rule

For this testnet phase, validators continue to recompute the full submitted matrix result. The configured spot-check count is not treated as an active security shortcut. Do not switch to sampled verification until a sound challenge/commitment protocol and adversarial tests exist.

Paid customer computation and consensus work remain separate accounting concepts. A random built-in mining workload is not represented as a paid customer task.

## 2. Fixed network identity

The testnet network identity is:

- Chain ID: `ucn-testnet-1`
- Genesis block hash: `fe11a78da8e12aa6c0efd83f9e453a450c9ec35fc7374573cdc8f5a03e5d4875`
- Genesis state root: `78598378a11cdcc47799c9f8bcfe115b9966e5713b942c84488d9e0fd7bd9183`
- Genesis Merkle root: `f22fda29ba68db928ba81001525b220f6cd8025eea4d607123bb22bc2d5e9d0c`

All nodes in one testnet must use this exact Chain ID and registered parameter set. A node must reject a different parameter set; it must not silently calculate a replacement genesis. A network upgrade that changes consensus parameters requires an explicit protocol version/activation plan and a new network identity or coordinated hard fork.

The pinned genesis values are immutable for this network. Editing source constants does not constitute a valid network upgrade.

## 3. Wi-Fi / local network transport

The node already binds libp2p TCP and QUIC listeners to wildcard interfaces (`0.0.0.0`) in the launcher. This includes Ethernet and Wi-Fi interfaces; Wi-Fi does not require a separate consensus mode.

For a local Wi-Fi test:

- Put all test machines on the same trusted Wi-Fi/LAN.
- Give each node a unique database path, node key, identity file, and listen port.
- Permit inbound TCP and UDP on each chosen P2P port in the host firewall. TCP carries the configured libp2p stream; UDP is used by QUIC.
- Start the first node, record its printed PeerID and LAN multiaddr, then connect the other nodes with the repeatable `-peer` argument.
- Use the actual LAN IPv4 address and the actual PeerID printed by the first node. Do not use `127.0.0.1` as the remote address on another machine.
- Keep RPC bound to loopback unless remote RPC access is deliberately secured.

Example (replace the address and PeerID with the values printed by node A):

```powershell
# Node A
.\ucnd.exe -chain ucn-testnet-1 -db node-a.db -key node-a.key -identity node-a.id -port 4001 -rpc 127.0.0.1:8545

# Node B, on the same LAN
.\ucnd.exe -chain ucn-testnet-1 -db node-b.db -key node-b.key -identity node-b.id -port 4002 -rpc 127.0.0.1:8546 -peer /ip4/192.168.1.20/tcp/4001/p2p/REPLACE_WITH_NODE_A_PEER_ID
```

Use a separate data directory per node. Never share a Badger database or identity/key files between nodes.

Current limitation: automatic Wi-Fi/mDNS peer discovery is not claimed. LAN connectivity is available through explicit peer multiaddrs. Internet and LAN peers use the same libp2p transport and chain protocol.

## 4. Multi-node test sequence

### Phase A — propagation and synchronization (safe first test)

- Start three independent nodes on one Wi-Fi/LAN.
- Use one miner only; keep the other two as observers.
- Confirm all three report the same Chain ID, genesis hash, height, and tip hash.
- Produce several blocks on the miner and confirm both observers reach the same height and tip.
- Restart one observer and confirm it catches up from peers.
- Disconnect/reconnect one observer and confirm bounded synchronization resumes.
- Compare height, tip hash, and state root on every node after each run.

### Phase B — competing producers (only after Phase A)

Run more than one miner only as a deliberate fork/recovery test. The current implementation accepts only a direct extension of its canonical tip and does not provide complete reorganization. If competing miners produce different blocks at the same height, nodes may remain on different tips. Record this as a failed fork-recovery test; do not call the result finality.

## 5. Launch blockers that remain

- Complete fork-choice and atomic ledger undo/replay.
- Fork-aware synchronization and recovery from divergent peers.
- Reconcile staging/mainnet emission with the ledger's 21,000,000 UCN ceiling. The currently configured 50 UCN base reward plus up to 500 task bonuses of 1 UCN, halved every 210,000 blocks, schedules about 231,000,000 UCN before rounding effects; this is incompatible with the current ceiling.
- Integrate a sound useful-computation verification protocol before describing spot checks as active.
- Complete paid-task authentication, payment, and reward semantics.
- Run the multi-node failure matrix: delayed/out-of-order blocks, malformed peer data, clock skew, restart, database recovery, and peer loss.

## Release boundary

This document authorizes a controlled **testnet multi-node experiment**, not mainnet operation, a permanent release, or a claim of fork-free consensus. Do not publish a mainnet binary or release tag until the blockers above are resolved and tested.
