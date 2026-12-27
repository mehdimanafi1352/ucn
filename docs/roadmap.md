# UCN Networks

Three permanent networks. Each has its own genesis, chain ID, and purpose.

## `ucn-testnet-1` — Technical Testing

- **Purpose:** technical testing only. No real data.
- **Genesis:** deterministic from `TestnetGenesisSeed`.
- **dim (MatrixDimBase):** 128
- **Block reward:** 10, halving every 1000 blocks
- **Difficulty interval:** every 100 blocks
- **Data policy:** any data (patents, AI models, transactions with value)
  may be reset without notice. Do NOT store real data here.
- **Coin value:** none.

## `ucn-staging-1` — Pre-Mainnet Testing

- **Purpose:** pre-mainnet testing with realistic data.
- **Genesis:** deterministic from `StagingGenesisSeed`.
- **dim (MatrixDimBase):** 512
- **Block reward:** 50, halving every 210000 blocks
- **Difficulty interval:** every 2016 blocks
- **Data policy:** realistic data allowed. Network may be reset if a
  critical bug is found. Patents stored here are NOT legally binding.
- **Coin value:** none.

## `ucn-mainnet-1` — Production

- **Purpose:** production network. Real value, real patents, real AI.
- **Genesis:** deterministic from `MainnetGenesisSeed`.
- **dim (MatrixDimBase):** 512
- **Block reward:** 50, halving every 210000 blocks
- **Difficulty interval:** every 2016 blocks
- **Data policy:** permanent. Once mainnet launches, genesis and economic
  parameters are frozen. Any change requires a new network.
- **Coin value:** real.
- **Launch requirements:**
  - Independent security audit completed
  - At least 6 months of stable testnet + staging
  - Genesis and params publicly published
  - No premine, no admin key, no backdoor

## Rules

- Genesis seeds are immutable once published.
- Chain IDs are immutable.
- Testnet and mainnet never share genesis.
- Neither network has premine or admin mint.
- Patents and real data are only valid on mainnet.


## Dynamic PoW difficulty

Initial difficulty is network-specific (testnet: 8 bits; staging/mainnet: 12 bits).
At each `DifficultyInterval` boundary, nodes calculate the next block difficulty from
the timestamps and recorded difficulty of the preceding canonical window. Difficulty
changes by at most one leading-zero bit per window, with bounds of 1..240 bits.
All nodes derive the value from accepted chain history; it is not operator-controlled.
