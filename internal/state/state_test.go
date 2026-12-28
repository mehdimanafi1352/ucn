package state

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/dgraph-io/badger/v4"
	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/task"
)

func TestLatestCanonicalHeightVerifiesContiguousSequence(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions(filepath.Join(t.TempDir(), "height-db")).WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := NewStore(db)

	if _, err := store.LatestCanonicalHeight(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty store got %v, want ErrNotFound", err)
	}
	for h := uint64(0); h < 3; h++ {
		if err := store.PutBlock(&consensus.Block{Height: h, Hash: [32]byte{byte(h + 1)}}); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := store.LatestCanonicalHeight(); err != nil || got != 2 {
		t.Fatalf("latest height=%d err=%v, want 2,nil", got, err)
	}
}

func TestLatestCanonicalHeightRejectsGapsAndMissingGenesis(t *testing.T) {
	tests := []struct {
		name    string
		heights []uint64
	}{
		{name: "gap", heights: []uint64{0, 2}},
		{name: "missing genesis", heights: []uint64{1, 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, err := badger.Open(badger.DefaultOptions(filepath.Join(t.TempDir(), "height-db")).WithLogger(nil))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			store := NewStore(db)
			for _, h := range tc.heights {
				if err := store.PutBlock(&consensus.Block{Height: h, Hash: [32]byte{byte(h + 1)}}); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := store.LatestCanonicalHeight(); err == nil {
				t.Fatal("corrupt canonical sequence unexpectedly accepted")
			}
		})
	}
}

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
