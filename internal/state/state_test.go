package state

import (
	"errors"
	"testing"

	"github.com/dgraph-io/badger/v4"
	"github.com/ucn/ucn/internal/task"
)

func TestPutTaskTxnRollsBackWithCallerTransaction(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions(t.TempDir()).WithLogger(nil).WithSyncWrites(true))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	store := NewStore(db)
	tk := &task.Task{Status: task.StatusVerified}
	tk.ID[0] = 0x42
	sentinel := errors.New("abort enclosing block transaction")
	err = db.Update(func(txn *badger.Txn) error {
		if err := store.PutTaskTxn(txn, tk); err != nil { return err }
		return sentinel
	})
	if !errors.Is(err, sentinel) { t.Fatalf("want sentinel error, got %v", err) }
	if _, err := store.GetTask(tk.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("task survived aborted transaction: %v", err)
	}
}

func TestTaskMetadataRoundTripsThroughPersistentStore(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions(t.TempDir()).WithLogger(nil).WithSyncWrites(true))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	store := NewStore(db)
	tk := &task.Task{Status: task.StatusPending, Meta: []byte(`{"priority":"normal"}`), PayloadRef: `{"a":[1],"b":[2]}`}
	tk.ID[0] = 0x99
	if err := store.PutTask(tk); err != nil { t.Fatal(err) }
	got, err := store.GetTask(tk.ID)
	if err != nil { t.Fatal(err) }
	if string(got.Meta) != string(tk.Meta) {
		t.Fatalf("metadata mismatch: got %q want %q", got.Meta, tk.Meta)
	}
}
