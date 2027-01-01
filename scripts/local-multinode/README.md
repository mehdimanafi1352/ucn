# UCN local three-node testnet (Windows)

The launcher runs three independent UCN testnet processes on one Windows computer. Each node has its own database, node key, libp2p identity, P2P port and RPC/UI port.

| Node | P2P TCP + UDP | RPC / UI | Data directory |
|---|---:|---:|---|
| node1 | 4001 | 8545 | local-testnet/node1 |
| node2 | 4002 | 8546 | local-testnet/node2 |
| node3 | 4003 | 8547 | local-testnet/node3 |

Topology: node1 starts first; node2 connects to node1; node3 connects to node1 and node2. PeerIDs are read from startup logs and peer multiaddresses are built automatically. Required TCP/UDP ports are checked before startup. The launcher waits for each node's /api/health endpoint.

## Start

Run from the repository root in PowerShell:

~~~powershell
Set-ExecutionPolicy -Scope Process Bypass
.\scripts\local-multinode\start-three-nodes.ps1
~~~

If the executable is not in build:

~~~powershell
.\scripts\local-multinode\start-three-nodes.ps1 -NodeExe "dist\ucnd-windows-amd64.exe"
~~~

## Stop

~~~powershell
.\scripts\local-multinode\stop-three-nodes.ps1
~~~

Logs are stored under each node directory as stdout.log and stderr.log. The process list is local-testnet/processes.json. Back up keys before deleting or moving node data.

This validates separate processes, databases, ports, peer connections and local gossip. It is not a public multi-host test and does not establish Internet-wide reachability or production security.
