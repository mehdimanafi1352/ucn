package verify

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/task"
)

func newVerifiedMatMulTask(t *testing.T) *task.Task {
	t.Helper()
	kp, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(struct {
		A []uint32 `json:"a"`
		B []uint32 `json:"b"`
	}{
		A: []uint32{1, 2, 3, 4},
		B: []uint32{5, 6, 7, 8},
	})
	if err != nil {
		t.Fatal(err)
	}
	tk, err := task.NewTask(task.TaskTypeMatMul, kp.Public.Bytes(), []byte("0123456789abcdef"), payload, []byte("metadata"), string(payload), "", "", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := tk.Assign(kp.Public.Bytes()); err != nil {
		t.Fatal(err)
	}
	mt, err := NewMatMulTask(2, []uint32{1, 2, 3, 4}, []uint32{5, 6, 7, 8})
	if err != nil {
		t.Fatal(err)
	}
	if err := tk.Complete(HashResult(mt.Compute()), "", nil); err != nil {
		t.Fatal(err)
	}
	if err := tk.Verify(); err != nil {
		t.Fatal(err)
	}
	return tk
}

func cloneTaskForVerification(tk *task.Task) *task.Task {
	clone := *tk
	clone.Creator = append([]byte(nil), tk.Creator...)
	clone.Nonce = append([]byte(nil), tk.Nonce...)
	clone.Worker = append([]byte(nil), tk.Worker...)
	clone.Proof = append([]byte(nil), tk.Proof...)
	return &clone
}

func TestVerifyTaskChecksCommittedIdentity(t *testing.T) {
	valid := newVerifiedMatMulTask(t)
	if err := VerifyTask(valid); err != nil {
		t.Fatalf("valid task rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*task.Task)
	}{
		{
			name: "payload",
			mutate: func(tk *task.Task) {
				tk.PayloadRef = strings.Replace(tk.PayloadRef, `"a":[1,2,3,4]`, `"a":[9,2,3,4]`, 1)
			},
		},
		{
			name: "identifier",
			mutate: func(tk *task.Task) { tk.ID[0] ^= 0xff },
		},
		{
			name: "metadata hash",
			mutate: func(tk *task.Task) { tk.MetaHash[0] ^= 0xff },
		},
		{
			name: "commitment",
			mutate: func(tk *task.Task) { tk.Commitment[0] ^= 0xff },
		},
		{
			name: "deadline",
			mutate: func(tk *task.Task) { tk.Deadline++ },
		},
		{
			name: "status",
			mutate: func(tk *task.Task) { tk.Status = task.StatusPending },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tampered := cloneTaskForVerification(valid)
			tc.mutate(tampered)
			if err := VerifyTask(tampered); err == nil {
				t.Fatal("tampered task was accepted")
			}
		})
	}
}
