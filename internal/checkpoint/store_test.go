package checkpoint

import (
	"errors"
	"testing"

	"github.com/dgraph-io/badger/v4"
)

func openCheckpointTestDB(t *testing.T) *badger.DB {
	t.Helper()
	db, err := badger.Open(badger.DefaultOptions(t.TempDir()).WithLogger(nil).WithSyncWrites(true))
	if err != nil { t.Fatal(err) }
	t.Cleanup(func(){ if err := db.Close(); err != nil { t.Errorf("close db: %v", err) } })
	return db
}

func TestPutTxnRollsBackCheckpointAndLatestPointer(t *testing.T) {
	db := openCheckpointTestDB(t)
	store := NewStore(db)
	cp := &Checkpoint{Height: 100, ChainID: "ucn-testnet-1"}
	sentinel := errors.New("abort enclosing block transaction")
	err := db.Update(func(txn *badger.Txn) error {
		if err := store.PutTxn(txn, cp); err != nil { return err }
		return sentinel
	})
	if !errors.Is(err, sentinel) { t.Fatalf("want sentinel error, got %v", err) }
	if _, err := store.Get(100); !errors.Is(err, ErrNotFound) {
		t.Fatalf("checkpoint survived aborted transaction: %v", err)
	}
	if _, err := store.Latest(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("latest pointer survived aborted transaction: %v", err)
	}
}

func TestPutTxnCommitsCheckpointAndLatestPointerTogether(t *testing.T) {
	db := openCheckpointTestDB(t)
	store := NewStore(db)
	cp := &Checkpoint{Height: 200, ChainID: "ucn-testnet-1"}
	if err := db.Update(func(txn *badger.Txn) error { return store.PutTxn(txn, cp) }); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(200)
	if err != nil { t.Fatal(err) }
	if got.Height != cp.Height || got.ChainID != cp.ChainID { t.Fatalf("unexpected checkpoint: %+v", got) }
	latest, err := store.Latest()
	if err != nil { t.Fatal(err) }
	if latest.Height != cp.Height { t.Fatalf("latest height=%d want %d", latest.Height, cp.Height) }
}
