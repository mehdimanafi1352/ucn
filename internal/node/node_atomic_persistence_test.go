package node

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/state"
	"github.com/ucn/ucn/internal/task"
	"github.com/ucn/ucn/internal/taskpool"
)

func newAtomicPersistenceTestNode(t *testing.T) (*Node, *badger.DB) {
	t.Helper()
	db, err := badger.Open(badger.DefaultOptions(filepath.Join(t.TempDir(), "db")).WithLogger(nil).WithSyncWrites(true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	return &Node{store: state.NewStore(db)}, db
}

func atomicTestBlock() *consensus.Block {
	tk := &task.Task{
		ID:        [32]byte{1, 2, 3},
		Type:      task.TaskTypeMatMul,
		Status:    task.StatusVerified,
		CreatedAt: 1,
		Deadline:  2,
	}
	return &consensus.Block{Height: 1, Tasks: []*task.Task{tk}}
}

func TestPersistBlockTxnCommitsBlockAndTaskTogether(t *testing.T) {
	n, db := newAtomicPersistenceTestNode(t)
	block := atomicTestBlock()

	if err := db.Update(func(txn *badger.Txn) error {
		return n.persistBlockTxn(txn, block)
	}); err != nil {
		t.Fatalf("persist block transaction: %v", err)
	}

	if _, err := n.store.GetBlock(block.Height); err != nil {
		t.Fatalf("block was not committed: %v", err)
	}
	if _, err := n.store.GetTask(block.Tasks[0].ID); err != nil {
		t.Fatalf("task state was not committed: %v", err)
	}
}

func TestPersistBlockTxnRollsBackBlockAndTaskTogether(t *testing.T) {
	n, db := newAtomicPersistenceTestNode(t)
	block := atomicTestBlock()
	commitErr := errors.New("force transaction rollback")

	err := db.Update(func(txn *badger.Txn) error {
		if err := n.persistBlockTxn(txn, block); err != nil {
			return err
		}
		return commitErr
	})
	if !errors.Is(err, commitErr) {
		t.Fatalf("got %v, want rollback error", err)
	}

	if _, err := n.store.GetBlock(block.Height); !errors.Is(err, state.ErrNotFound) {
		t.Fatalf("block survived transaction rollback: %v", err)
	}
	if _, err := n.store.GetTask(block.Tasks[0].ID); !errors.Is(err, state.ErrNotFound) {
		t.Fatalf("task survived transaction rollback: %v", err)
	}
}

func TestExpirePendingTasksPersistsTerminalStatus(t *testing.T) {
	n, _ := newAtomicPersistenceTestNode(t)
	n.pool = taskpool.New()
	tk := &task.Task{
		ID:        [32]byte{7, 8, 9},
		Type:      task.TaskTypeMatMul,
		Status:    task.StatusPending,
		CreatedAt: time.Now().Add(-2 * time.Hour).Unix(),
		Deadline:  time.Now().Add(-time.Hour).Unix(),
		PayloadRef: "expired payload",
	}
	if err := n.store.PutTask(tk); err != nil {
		t.Fatal(err)
	}
	if err := n.pool.Add(tk); err != nil {
		t.Fatal(err)
	}

	n.expirePendingTasks()

	stored, err := n.store.GetTask(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != task.StatusExpired {
		t.Fatalf("stored task status=%d, want %d", stored.Status, task.StatusExpired)
	}
	if n.pool.Size() != 0 {
		t.Fatalf("expired task remained in pool: %d", n.pool.Size())
	}
}
