package ledger

import (
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/dgraph-io/badger/v4"
	"github.com/ucn/ucn/internal/crypto"
)

func newTestLedger(t *testing.T) (*Ledger, func()) {
	t.Helper()
	dir := t.TempDir()
	db, err := badger.Open(badger.DefaultOptions(filepath.Join(dir, "db")).WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	l := New("ucn-testnet-1", db)
	if err := l.RegisterToken(TokenMeta{ID: NativeTokenID, Symbol: "UCN", Name: "UCN", Decimals: 18, Supply: MaxSupply.String()}); err != nil {
		t.Fatal(err)
	}
	return l, func() { db.Close() }
}

func TestMintAndBalance(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	kp, _ := crypto.GenerateMLDSA65KeyPair()
	if err := l.Mint(kp.Public.Bytes(), big.NewInt(1000)); err != nil {
		t.Fatal(err)
	}
	bal, err := l.GetBalance(AddressFromPubKey(kp.Public.Bytes()), NativeTokenID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Cmp(big.NewInt(1000)) != 0 {
		t.Fatalf("balance: got %v", bal)
	}
}

func TestTransfer(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	kp1, _ := crypto.GenerateMLDSA65KeyPair()
	kp2, _ := crypto.GenerateMLDSA65KeyPair()
	l.Mint(kp1.Public.Bytes(), big.NewInt(1000))

	to := AddressFromPubKey(kp2.Public.Bytes())
	tx := &Transaction{
		ChainID: "ucn-testnet-1", TokenID: NativeTokenID,
		From: AddressFromPubKey(kp1.Public.Bytes()), To: to,
		Amount: big.NewInt(100), Fee: big.NewInt(1), Nonce: 1,
	}
	SignTransaction(kp1, tx)
	if err := l.ApplyTransaction(tx); err != nil {
		t.Fatal(err)
	}

	b1, _ := l.GetBalance(tx.From, NativeTokenID)
	b2, _ := l.GetBalance(to, NativeTokenID)
	if b1.Cmp(big.NewInt(899)) != 0 {
		t.Fatalf("from: got %v", b1)
	}
	if b2.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("to: got %v", b2)
	}
}

func TestReplayRejected(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	kp1, _ := crypto.GenerateMLDSA65KeyPair()
	kp2, _ := crypto.GenerateMLDSA65KeyPair()
	l.Mint(kp1.Public.Bytes(), big.NewInt(1000))
	to := AddressFromPubKey(kp2.Public.Bytes())
	tx := &Transaction{ChainID: "ucn-testnet-1", TokenID: NativeTokenID,
		From: AddressFromPubKey(kp1.Public.Bytes()), To: to,
		Amount: big.NewInt(10), Fee: big.NewInt(0), Nonce: 1}
	SignTransaction(kp1, tx)
	if err := l.ApplyTransaction(tx); err != nil {
		t.Fatal(err)
	}
	if err := l.ApplyTransaction(tx); err == nil {
		t.Fatal("replay accepted")
	}
}

func TestInsufficientBalance(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	kp1, _ := crypto.GenerateMLDSA65KeyPair()
	kp2, _ := crypto.GenerateMLDSA65KeyPair()
	l.Mint(kp1.Public.Bytes(), big.NewInt(10))
	tx := &Transaction{ChainID: "ucn-testnet-1", TokenID: NativeTokenID,
		From: AddressFromPubKey(kp1.Public.Bytes()), To: AddressFromPubKey(kp2.Public.Bytes()),
		Amount: big.NewInt(100), Fee: big.NewInt(0), Nonce: 1}
	SignTransaction(kp1, tx)
	if err := l.ApplyTransaction(tx); err == nil {
		t.Fatal("insufficient balance accepted")
	}
}

func TestNonce(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	kp, _ := crypto.GenerateMLDSA65KeyPair()
	l.Mint(kp.Public.Bytes(), big.NewInt(1000))
	if err := l.Mint(kp.Public.Bytes(), big.NewInt(0)); err != nil {
		t.Fatal(err)
	}
	n, _ := l.GetNonce(AddressFromPubKey(kp.Public.Bytes()))
	if n != 0 {
		t.Fatalf("initial nonce: got %d", n)
	}
}

func TestApplyBlockRewardIsIdempotent(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	from, _ := crypto.GenerateMLDSA65KeyPair()
	to, _ := crypto.GenerateMLDSA65KeyPair()
	miner, _ := crypto.GenerateMLDSA65KeyPair()
	if err := l.Mint(from.Public.Bytes(), big.NewInt(1000)); err != nil {
		t.Fatal(err)
	}
	tx := &Transaction{
		ChainID: "ucn-testnet-1", TokenID: NativeTokenID,
		From: AddressFromPubKey(from.Public.Bytes()), To: AddressFromPubKey(to.Public.Bytes()),
		Amount: big.NewInt(100), Fee: big.NewInt(1), Nonce: 1,
	}
	if err := SignTransaction(from, tx); err != nil {
		t.Fatal(err)
	}
	blockHash := [32]byte{1, 2, 3}
	for i := 0; i < 2; i++ {
		if err := l.ApplyBlock(blockHash, []*Transaction{tx}, miner.Public.Bytes(), big.NewInt(50)); err != nil {
			t.Fatal(err)
		}
	}
	fromBal, _ := l.GetBalance(tx.From, NativeTokenID)
	toBal, _ := l.GetBalance(tx.To, NativeTokenID)
	minerBal, _ := l.GetBalance(AddressFromPubKey(miner.Public.Bytes()), NativeTokenID)
	if fromBal.Cmp(big.NewInt(899)) != 0 {
		t.Fatalf("sender balance: %s", fromBal)
	}
	if toBal.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("receiver balance: %s", toBal)
	}
	if minerBal.Cmp(big.NewInt(51)) != 0 {
		t.Fatalf("miner reward plus transaction fee: got %s, want 51", minerBal)
	}
}

func TestNativeMaxSupplyIsGlobalAcrossAccounts(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	first, _ := crypto.GenerateMLDSA65KeyPair()
	second, _ := crypto.GenerateMLDSA65KeyPair()
	if err := l.Mint(first.Public.Bytes(), new(big.Int).Set(MaxSupply)); err != nil {
		t.Fatalf("mint up to cap: %v", err)
	}
	if err := l.Mint(second.Public.Bytes(), big.NewInt(1)); err != ErrOverflow {
		t.Fatalf("second account bypassed global cap: got %v, want %v", err, ErrOverflow)
	}
	bal, err := l.GetBalance(AddressFromPubKey(second.Public.Bytes()), NativeTokenID)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Sign() != 0 {
		t.Fatalf("failed mint changed balance: %s", bal)
	}
}

func TestMintRejectsNilAmount(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	kp, _ := crypto.GenerateMLDSA65KeyPair()
	if err := l.Mint(kp.Public.Bytes(), nil); err != ErrZeroAmount {
		t.Fatalf("nil mint amount: got %v, want %v", err, ErrZeroAmount)
	}
}


func TestApplyBlockWithCommitRollsBackOnPersistenceFailure(t *testing.T) {
	l, cleanup := newTestLedger(t)
	defer cleanup()
	from, _ := crypto.GenerateMLDSA65KeyPair()
	to, _ := crypto.GenerateMLDSA65KeyPair()
	miner, _ := crypto.GenerateMLDSA65KeyPair()
	if err := l.Mint(from.Public.Bytes(), big.NewInt(1000)); err != nil {
		t.Fatal(err)
	}
	tx := &Transaction{
		ChainID: "ucn-testnet-1", TokenID: NativeTokenID,
		From: AddressFromPubKey(from.Public.Bytes()), To: AddressFromPubKey(to.Public.Bytes()),
		Amount: big.NewInt(100), Fee: big.NewInt(1), Nonce: 1,
	}
	if err := SignTransaction(from, tx); err != nil {
		t.Fatal(err)
	}
	blockHash := [32]byte{9, 8, 7}
	persistErr := errors.New("simulated block storage failure")
	if err := l.ApplyBlockWithCommit(blockHash, []*Transaction{tx}, miner.Public.Bytes(), big.NewInt(50),
		func(_ *badger.Txn) error { return persistErr }); !errors.Is(err, persistErr) {
		t.Fatalf("expected persistence failure, got %v", err)
	}
	fromBal, _ := l.GetBalance(tx.From, NativeTokenID)
	toBal, _ := l.GetBalance(tx.To, NativeTokenID)
	minerBal, _ := l.GetBalance(AddressFromPubKey(miner.Public.Bytes()), NativeTokenID)
	nonce, _ := l.GetNonce(tx.From)
	if fromBal.Cmp(big.NewInt(1000)) != 0 || toBal.Sign() != 0 || minerBal.Sign() != 0 || nonce != 0 {
		t.Fatalf("partial state committed: from=%s to=%s miner=%s nonce=%d", fromBal, toBal, minerBal, nonce)
	}
	persisted := false
	if err := l.ApplyBlockWithCommit(blockHash, []*Transaction{tx}, miner.Public.Bytes(), big.NewInt(50),
		func(_ *badger.Txn) error { persisted = true; return nil }); err != nil {
		t.Fatal(err)
	}
	if !persisted {
		t.Fatal("canonical block persistence callback was not invoked")
	}
	fromBal, _ = l.GetBalance(tx.From, NativeTokenID)
	toBal, _ = l.GetBalance(tx.To, NativeTokenID)
	minerBal, _ = l.GetBalance(AddressFromPubKey(miner.Public.Bytes()), NativeTokenID)
	if fromBal.Cmp(big.NewInt(899)) != 0 || toBal.Cmp(big.NewInt(100)) != 0 || minerBal.Cmp(big.NewInt(51)) != 0 {
		t.Fatalf("successful atomic commit mismatch: from=%s to=%s miner=%s", fromBal, toBal, minerBal)
	}
}
