package node

import (
	"encoding/hex"
	"math/big"
	"strconv"
)

type bigInt = big.Int

func u64toString(v uint64) string {
	return strconv.FormatUint(v, 10)
}

func addrHex(a [32]byte) string {
	return hex.EncodeToString(a[:])
}