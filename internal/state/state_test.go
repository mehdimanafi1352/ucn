package state

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/dgraph-io/badger/v4"
	"github.com/ucn/ucn/internal/task"
)

func TestPutTaskIfAbsentRejectsDuplicateWithoutOverwriting(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions(filepath.Join(t.TempDir(), "db")).WithLogger(nil).WithSyncWrites(true))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := NewStore(db)

	tk := &task.Task{
		ID:        [32]byte{1, 2, 3},
		Type:      task.TaskTypeMatMul,
		Status:    task.StatusPending,
		CreatedAt: 10,
		Deadline:  20,
		Nonce:     []byte("0123456789abcdef"),
		PayloadRef: "payload",
	}
	if err := store.PutTaskIfAbsent(tk); err != nil {
		t.Fatalf("first admission failed: %v", err)
	}

	duplicate := *tk
	duplicate.Status = task.StatusVerified
	if err := store.PutTaskIfAbsent(&duplicate); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v, want ErrConflict", err)
	}

	stored, err := store.GetTask(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != task.StatusPending {
		t.Fatalf("duplicate overwrote stored task status: got %d", stored.Status)
	}
}
