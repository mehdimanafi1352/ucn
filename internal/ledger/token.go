package ledger

import (
	"encoding/hex"
	"fmt"

	"github.com/ucn/ucn/internal/crypto"
)

// TokenID is an 8-byte unique identifier for a token.
// The native UCN token has the zero TokenID.
type TokenID [8]byte

// NativeTokenID is the UCN native token.
var NativeTokenID = TokenID{}

// NewTokenID derives a deterministic, collision-resistant TokenID from a symbol.
func NewTokenID(symbol string) TokenID {
	h := crypto.SHA3_256([]byte("UCN/TOKEN/" + symbol))
	var id TokenID
	copy(id[:], h[:8])
	return id
}

func (t TokenID) String() string { return hex.EncodeToString(t[:]) }
func (t TokenID) IsNative() bool { return t == NativeTokenID }

// TokenMeta holds metadata for a registered token.
type TokenMeta struct {
	ID      TokenID
	Symbol  string
	Name    string
	Decimals uint8
	Supply  string // decimal string of big.Int
}

func ParseTokenID(s string) (TokenID, error) {
	b, err := hex.DecodeString(s)
	if err != nil { return TokenID{}, err }
	if len(b) != 8 { return TokenID{}, fmt.Errorf("token id must be 8 bytes, got %d", len(b)) }
	var id TokenID
	copy(id[:], b)
	return id, nil
}
