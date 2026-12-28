package taskpool

import (
	"errors"
	"testing"
	"time"

	"github.com/ucn/ucn/internal/task"
)

func testPoolTask(id byte, payload string) *task.Task {
	return &task.Task{
		ID:         [32]byte{id},
		Type:       task.TaskTypeMatMul,
		Status:     task.StatusPending,
		CreatedAt:  time.Now().Unix(),
		Deadline:   time.Now().Add(time.Hour).Unix(),
		PayloadRef: payload,
	}
}

func TestPoolRejectsDuplicateTaskIDs(t *testing.T) {
	p := New()
	tk := testPoolTask(1, "payload")
	if err := p.Add(tk); err != nil {
		t.Fatal(err)
	}
	if err := p.Add(testPoolTask(1, "different")); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("got %v, want ErrDuplicate", err)
	}
	if p.Size() != 1 {
		t.Fatalf("duplicate changed pool size: %d", p.Size())
	}
}

func TestPoolEnforcesItemAndPayloadLimits(t *testing.T) {
	p := NewWithLimits(1, 8)
	if err := p.Add(testPoolTask(1, "12345678")); err != nil {
		t.Fatal(err)
	}
	if err := p.Add(testPoolTask(2, "x")); !errors.Is(err, ErrFull) {
		t.Fatalf("item limit: got %v, want ErrFull", err)
	}
	p.Remove([32]byte{1})
	if err := p.Add(testPoolTask(2, "123456789")); !errors.Is(err, ErrFull) {
		t.Fatalf("payload limit: got %v, want ErrFull", err)
	}
	if p.MemorySize() != 0 {
		t.Fatalf("rejected task changed memory accounting: %d", p.MemorySize())
	}
}

func TestPoolClaimReleaseAndRemoveMaintainMemoryAccounting(t *testing.T) {
	p := NewWithLimits(4, 1024)
	tk := testPoolTask(1, "payload")
	if err := p.Add(tk); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Claim(task.TaskTypeMatMul, []byte("worker")); err != nil {
		t.Fatal(err)
	}
	if p.MemorySize() <= int64(len("payload")) {
		t.Fatalf("claim did not account for worker identity: %d", p.MemorySize())
	}
	p.Release(tk.ID)
	if p.MemorySize() != int64(len("payload")) {
		t.Fatalf("release did not restore memory accounting: %d", p.MemorySize())
	}
	p.Remove(tk.ID)
	if p.Size() != 0 || p.MemorySize() != 0 {
		t.Fatalf("remove left stale accounting: count=%d bytes=%d", p.Size(), p.MemorySize())
	}
}

func TestPoolClaimCannotExceedByteBudget(t *testing.T) {
	p := NewWithLimits(4, 8)
	tk := testPoolTask(1, "123456")
	if err := p.Add(tk); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Claim(task.TaskTypeMatMul, []byte("worker")); !errors.Is(err, ErrFull) {
		t.Fatalf("got %v, want ErrFull", err)
	}
	if tk.Status != task.StatusPending {
		t.Fatalf("task was mutated despite rejected claim: status=%d", tk.Status)
	}
	if p.MemorySize() != 6 {
		t.Fatalf("rejected claim changed memory accounting: %d", p.MemorySize())
	}
}

func TestPoolClaimSkipsExpiredPendingTasks(t *testing.T) {
	p := NewWithLimits(4, 1024)
	now := time.Now().Unix()
	expired := testPoolTask(1, "expired")
	expired.CreatedAt = now - 20
	expired.Deadline = now - 1
	valid := testPoolTask(2, "valid")
	valid.CreatedAt = now - 10
	valid.Deadline = now + 3600
	if err := p.Add(expired); err != nil {
		t.Fatal(err)
	}
	if err := p.Add(valid); err != nil {
		t.Fatal(err)
	}
	claimed, err := p.Claim(task.TaskTypeMatMul, []byte("worker"))
	if err != nil {
		t.Fatalf("claim failed behind expired task: %v", err)
	}
	if claimed.ID != valid.ID {
		t.Fatalf("claimed task %x, want valid task %x", claimed.ID[:4], valid.ID[:4])
	}
}

func TestPoolExpireRemovesAndMarksPendingTasks(t *testing.T) {
	p := NewWithLimits(4, 1024)
	now := time.Now().Unix()
	expired := testPoolTask(1, "expired")
	expired.Deadline = now - 1
	if err := p.Add(expired); err != nil {
		t.Fatal(err)
	}
	valid := testPoolTask(2, "valid")
	valid.Deadline = now + 3600
	if err := p.Add(valid); err != nil {
		t.Fatal(err)
	}

	got := p.Expire(now)
	if len(got) != 1 || got[0].ID != expired.ID {
		t.Fatalf("expired tasks = %v, want only %x", got, expired.ID[:4])
	}
	if got[0].Status != task.StatusExpired {
		t.Fatalf("expired task status = %d, want %d", got[0].Status, task.StatusExpired)
	}
	if p.Size() != 1 || p.MemorySize() != taskMemorySize(valid) {
		t.Fatalf("pool after expiry: count=%d bytes=%d", p.Size(), p.MemorySize())
	}
}

func TestPoolReturnsIsolatedTaskCopies(t *testing.T) {
	p := NewWithLimits(4, 1024)
	original := testPoolTask(1, "payload")
	original.Creator = []byte("creator")
	if err := p.Add(original); err != nil {
		t.Fatal(err)
	}
	listed := p.List()
	if len(listed) != 1 {
		t.Fatalf("got %d listed tasks, want 1", len(listed))
	}
	listed[0].Status = task.StatusVerified
	listed[0].PayloadRef = "mutated"
	listed[0].Creator[0] = 'X'

	again := p.List()
	if again[0].Status != task.StatusPending || again[0].PayloadRef != "payload" || string(again[0].Creator) != "creator" {
		t.Fatal("List exposed mutable task state owned by the pool")
	}

	claimed, err := p.Claim(task.TaskTypeMatMul, []byte("worker"))
	if err != nil {
		t.Fatal(err)
	}
	claimed.Status = task.StatusVerified
	claimed.PayloadRef = "mutated again"
	again = p.List()
	if again[0].Status != task.StatusAssigned || again[0].PayloadRef != "payload" {
		t.Fatal("Claim exposed mutable task state owned by the pool")
	}
}

func TestPoolRejectsNilTask(t *testing.T) {
	if err := New().Add(nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("got %v, want ErrInvalid", err)
	}
}
