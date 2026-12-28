package node

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ucn/ucn/internal/ledger"
)

func mempoolTestTx(nonce uint64, from byte) *ledger.Transaction {
	return &ledger.Transaction{
		ChainID:   "ucn-testnet-1",
		TokenID:   ledger.NativeTokenID,
		From:      [32]byte{from},
		To:        [32]byte{from + 1},
		Amount:    big.NewInt(2),
		Fee:       big.NewInt(1),
		Nonce:     nonce,
		PubKey:    []byte("public-key"),
		Signature: []byte("signature"),
	}
}

func TestMempoolAdmissionIsDuplicateSafeAndBounded(t *testing.T) {
	n := &Node{mempoolMaxTxs: 1, mempoolMaxBytes: 1 << 20}
	tx := mempoolTestTx(1, 1)
	accepted, err := n.addMempoolTransaction(tx)
	if err != nil || !accepted {
		t.Fatalf("first admission accepted=%v err=%v", accepted, err)
	}

	accepted, err = n.addMempoolTransaction(tx)
	if err != nil || accepted {
		t.Fatalf("duplicate admission accepted=%v err=%v, want false,nil", accepted, err)
	}

	tx.Amount.SetInt64(999)
	n.mu.Lock()
	storedAmount := new(big.Int).Set(n.mempool[0].Amount)
	storedBytes := n.mempoolBytes
	n.mu.Unlock()
	if storedAmount.Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("caller mutation changed stored transaction amount: %s", storedAmount)
	}
	if storedBytes != transactionMemorySize(n.mempool[0]) {
		t.Fatalf("mempool byte accounting mismatch: %d", storedBytes)
	}

	if _, err := n.addMempoolTransaction(mempoolTestTx(2, 2)); !errors.Is(err, ErrMempoolFull) {
		t.Fatalf("got %v, want ErrMempoolFull", err)
	}
}

func TestMempoolEnforcesByteLimit(t *testing.T) {
	tx := mempoolTestTx(1, 1)
	n := &Node{mempoolMaxTxs: 10, mempoolMaxBytes: transactionMemorySize(tx) - 1}
	if _, err := n.addMempoolTransaction(tx); !errors.Is(err, ErrMempoolFull) {
		t.Fatalf("got %v, want ErrMempoolFull", err)
	}
	if len(n.mempool) != 0 || n.mempoolBytes != 0 {
		t.Fatalf("rejected transaction changed mempool: count=%d bytes=%d", len(n.mempool), n.mempoolBytes)
	}
}

func TestCloneTransactionDeepCopiesMutableFields(t *testing.T) {
	tx := mempoolTestTx(1, 1)
	clone := cloneTransaction(tx)
	tx.Amount.SetInt64(100)
	tx.Fee.SetInt64(200)
	tx.PubKey[0] = 'X'
	tx.Signature[0] = 'Y'
	if clone.Amount.Cmp(big.NewInt(2)) != 0 || clone.Fee.Cmp(big.NewInt(1)) != 0 {
		t.Fatal("big integer mutation leaked into cloned transaction")
	}
	if string(clone.PubKey) != "public-key" || string(clone.Signature) != "signature" {
		t.Fatal("slice mutation leaked into cloned transaction")
	}
}

func TestMempoolRejectsConflictingSenderNonce(t *testing.T) {
	n := &Node{mempoolMaxTxs: 10, mempoolMaxBytes: 1 << 20}
	first := mempoolTestTx(7, 9)
	if accepted, err := n.addMempoolTransaction(first); err != nil || !accepted {
		t.Fatalf("first transaction accepted=%v err=%v", accepted, err)
	}
	conflict := mempoolTestTx(7, 9)
	conflict.Amount = big.NewInt(3)
	if accepted, err := n.addMempoolTransaction(conflict); accepted || !errors.Is(err, ErrMempoolNonceConflict) {
		t.Fatalf("conflicting transaction accepted=%v err=%v", accepted, err)
	}
}
