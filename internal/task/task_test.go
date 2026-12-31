package task

import (
	"testing"
	"time"

	"github.com/ucn/ucn/internal/crypto"
)

func TestNewTaskPendingIntegrityValidation(t *testing.T) {
	creator, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	nonce := make([]byte, 32)
	payload := []byte(`{"a":[1,2,3,4],"b":[5,6,7,8]}`)
	meta := []byte(`{"purpose":"unit-test"}`)
	tk, err := NewTask(TaskTypeMatMul, creator.Public.Bytes(), nonce, payload, meta, string(payload), "", "", time.Hour)
	if err != nil { t.Fatal(err) }
	if err := tk.ValidatePending(); err != nil { t.Fatalf("valid pending task rejected: %v", err) }
	tk.Meta[0] ^= 0x01
	if err := tk.ValidatePending(); err == nil { t.Fatal("mutated task metadata passed validation") }
}

func TestValidatePendingRejectsExpiredAndAlteredPayload(t *testing.T) {
	creator, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	nonce := make([]byte, 32)
	payload := []byte(`{"a":[1],"b":[2]}`)
	tk, err := NewTask(TaskTypeMatMul, creator.Public.Bytes(), nonce, payload, nil, string(payload), "", "", time.Hour)
	if err != nil { t.Fatal(err) }
	tk.PayloadRef = `{"a":[9],"b":[2]}`
	if err := tk.ValidatePending(); err == nil { t.Fatal("altered payload passed validation") }
	tk.PayloadRef = string(payload)
	tk.Deadline = time.Now().Unix() - 1
	if err := tk.ValidatePending(); err == nil { t.Fatal("expired task passed validation") }
}

func TestValidatePendingRejectsExcessiveTaskLifetime(t *testing.T) {
	creator, err := crypto.GenerateMLDSA65KeyPair()
	if err != nil { t.Fatal(err) }
	nonce := make([]byte, 32)
	payload := []byte(`{"a":[1],"b":[2]}`)
	tk, err := NewTask(TaskTypeMatMul, creator.Public.Bytes(), nonce, payload, nil, string(payload), "", "", 48*time.Hour)
	if err != nil { t.Fatal(err) }
	if err := tk.ValidatePending(); err == nil {
		t.Fatal("task lifetime above 24 hours was accepted")
	}
}
