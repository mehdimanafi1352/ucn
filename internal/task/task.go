package task

import (
	"errors"
	"fmt"
	"time"

	"github.com/ucn/ucn/internal/crypto"
)

type TaskType uint8

const (
	TaskTypeMatMul TaskType = iota + 1
	TaskTypeAIInference
	TaskTypeFineTune
)

type Status uint8

const (
	StatusPending Status = iota
	StatusAssigned
	StatusCompleted
	StatusVerified
	StatusRejected
	StatusExpired
)

var (
	ErrTaskNotPending = errors.New("task is not pending")
	ErrTaskExpired    = errors.New("task expired")
)

type Task struct {
	ID         [32]byte
	Type       TaskType
	Creator    []byte
	Nonce      []byte
	Commitment [32]byte
	PayloadRef string
	MetaHash   [32]byte
	ModelRef   string
	InputRef   string
	OutputRef  string
	CreatedAt  int64
	Deadline   int64
	Status     Status
	Worker     []byte
	ResultHash [32]byte
	ResultRef  string
	Proof      []byte
}

// ComputeID derives the stable task identifier from all identity-bearing fields.
func ComputeID(taskType TaskType, commitment [32]byte, creator []byte, createdAt, deadline int64, payloadRef, modelRef, inputRef string) [32]byte {
	buf := make([]byte, 0, 32+len(creator)+len(payloadRef)+len(modelRef)+len(inputRef)+64)
	buf = append(buf, []byte("UCN/task/v2")...)
	buf = append(buf, byte(taskType))
	buf = append(buf, commitment[:]...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(len(creator)))...)
	buf = append(buf, creator...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(createdAt))...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(deadline))...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(len(payloadRef)))...)
	buf = append(buf, []byte(payloadRef)...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(len(modelRef)))...)
	buf = append(buf, []byte(modelRef)...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(len(inputRef)))...)
	buf = append(buf, []byte(inputRef)...)
	return crypto.SHA3_256(buf)
}

func NewTask(t TaskType, creator, nonce, payload, meta []byte, payloadRef, modelRef, inputRef string, deadline time.Duration) (*Task, error) {
	if err := crypto.ValidateCommitmentNonce(nonce); err != nil {
		return nil, err
	}
	commitment, err := crypto.TaskCommitment(nonce, payload, meta)
	if err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	metaHash := crypto.Blake3_256(meta)
	deadlineAt := now + int64(deadline.Seconds())
	id := ComputeID(t, commitment, creator, now, deadlineAt, payloadRef, modelRef, inputRef)
	return &Task{
		ID: id, Type: t, Creator: creator, Nonce: nonce, Commitment: commitment,
		PayloadRef: payloadRef, MetaHash: metaHash, ModelRef: modelRef, InputRef: inputRef,
		CreatedAt: now, Deadline: deadlineAt, Status: StatusPending,
	}, nil
}

// VerifyIdentity checks the task's cheap, cryptographic identity fields
// without executing the underlying computation.
func (t *Task) VerifyIdentity() error {
	if t == nil {
		return fmt.Errorf("task: nil task")
	}
	if t.Type != TaskTypeMatMul {
		return fmt.Errorf("task: unsupported type %d", t.Type)
	}
	if t.Status != StatusVerified {
		return fmt.Errorf("task: status %d, want verified", t.Status)
	}
	if t.CreatedAt <= 0 || t.Deadline < t.CreatedAt {
		return fmt.Errorf("task: invalid timestamps")
	}
	if _, err := crypto.MLDSA65PublicKeyFromBytes(t.Creator); err != nil {
		return fmt.Errorf("task: invalid creator public key: %w", err)
	}
	payloadBytes := []byte(t.PayloadRef)
	expectedCommitment, err := crypto.TaskCommitmentFromHashes(t.Nonce, crypto.Blake3_256(payloadBytes), t.MetaHash)
	if err != nil {
		return fmt.Errorf("task: invalid commitment nonce: %w", err)
	}
	if expectedCommitment != t.Commitment {
		return fmt.Errorf("task: commitment mismatch")
	}
	if expectedID := ComputeID(t.Type, t.Commitment, t.Creator, t.CreatedAt, t.Deadline, t.PayloadRef, t.ModelRef, t.InputRef); expectedID != t.ID {
		return fmt.Errorf("task: identifier mismatch")
	}
	return nil
}

func (t *Task) Assign(worker []byte) error {
	if t.Status != StatusPending {
		return ErrTaskNotPending
	}
	if t.Deadline > 0 && time.Now().Unix() >= t.Deadline {
		return ErrTaskExpired
	}
	t.Worker = worker
	t.Status = StatusAssigned
	return nil
}

func (t *Task) Complete(resultHash [32]byte, resultRef string, proof []byte) error {
	if t.Status != StatusAssigned {
		return fmt.Errorf("task status %d, want assigned", t.Status)
	}
	t.ResultHash = resultHash
	t.ResultRef = resultRef
	t.Proof = proof
	t.Status = StatusCompleted
	return nil
}

func (t *Task) Verify() error {
	if t.Status != StatusCompleted {
		return fmt.Errorf("task status %d, want completed", t.Status)
	}
	t.Status = StatusVerified
	return nil
}

func (t *Task) Reject() error {
	if t.Status != StatusCompleted && t.Status != StatusAssigned {
		return fmt.Errorf("cannot reject task in status %d", t.Status)
	}
	t.Status = StatusRejected
	return nil
}
