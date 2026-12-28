package task

import (
	"errors"
	"testing"
	"time"
)

func TestAssignExpiredTaskDoesNotMutatePoolOwnedStatus(t *testing.T) {
	tk := &Task{
		Status:   StatusPending,
		Deadline: time.Now().Add(-time.Second).Unix(),
	}
	if err := tk.Assign([]byte("worker")); !errors.Is(err, ErrTaskExpired) {
		t.Fatalf("got %v, want ErrTaskExpired", err)
	}
	if tk.Status != StatusPending {
		t.Fatalf("failed assignment changed task status to %d", tk.Status)
	}
}
