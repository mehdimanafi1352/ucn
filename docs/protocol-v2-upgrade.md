# UCN protocol v2 upgrade note

Protocol v2 is a deliberate network-identity change made before public release.

## What changed

- Genesis state now commits to every configured consensus parameter and the consensus limits that affect block validity.
- The protocol version, maximum encoded block size, transaction-count limit, commitment nonce limit, median-time-past window, and future-time bound are part of the genesis identity.
- Transaction, block, and P2P envelope signatures use v2 domain separation.
- Task commitments and task identifiers use v2 domain separation; task IDs now bind task type and deadline as well as creator, payload, and commitment.
- The P2P stream protocol is /ucn/2.0.0.

## Existing node data

A database initialized by protocol v1 will fail the v2 genesis check. The node intentionally stops instead of overwriting or silently resetting that database.

Do not delete or overwrite the old database. Preserve a backup, then initialize v2 using a separate database path after the operator has confirmed the new protocol. V1 and v2 nodes are not interoperable.

## Release status

This upgrade does not mean the network is ready for public release. The remaining items in the production-readiness audit still require implementation and multi-node validation.
