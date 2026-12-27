package main

import (
	"fmt"

	"github.com/ucn/ucn/internal/genesis"
)

func main() {
	t := genesis.BuildGenesis(genesis.Testnet)
	s := genesis.BuildGenesis(genesis.Staging)
	m := genesis.BuildGenesis(genesis.Mainnet)
	fmt.Printf("TestnetHash = %q\n", genesis.HashHex(t))
	fmt.Printf("TestnetRoot = %q\n", genesis.StateRootHex(t))
	fmt.Printf("StagingHash = %q\n", genesis.HashHex(s))
	fmt.Printf("StagingRoot = %q\n", genesis.StateRootHex(s))
	fmt.Printf("MainnetHash = %q\n", genesis.HashHex(m))
	fmt.Printf("MainnetRoot = %q\n", genesis.StateRootHex(m))
}