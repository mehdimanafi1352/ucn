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
	Meta       []byte
}

// ComputeID binds every field that defines a task's network identity.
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
	if deadline <= 0 || deadline > 24*time.Hour {
		return nil, errors.New("task: deadline must be between zero and 24 hours")
	}
	if len(payloadRef) == 0 || len(payloadRef) > 2<<20 || len(meta) > 64<<10 {
		return nil, errors.New("task: payload or metadata size out of bounds")
	}
	if err := crypto.ValidateCommitmentNonce(nonce); err != nil {
		return nil, err
	}
	commitment, err := crypto.TaskCommitment(nonce, payload, meta)
	if err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	deadlineAt := now + int64(deadline.Seconds())
	metaHash := crypto.Blake3_256(meta)
	id := ComputeID(t, commitment, creator, now, deadlineAt, payloadRef, modelRef, inputRef)
	return &Task{
		ID: id, Type: t, Creator: append([]byte(nil), creator...), Nonce: append([]byte(nil), nonce...), Commitment: commitment,
		PayloadRef: payloadRef, MetaHash: metaHash, ModelRef: modelRef, InputRef: inputRef,
		CreatedAt: now, Deadline: deadlineAt, Status: StatusPending,
		Meta: append([]byte(nil), meta...),
	}, nil
}

// VerifyIdentity checks cryptographic task identity without executing its computation.
func (t *Task) VerifyIdentity() error {
	if t == nil {
		return errors.New("task: nil task")
	}
	if t.Type != TaskTypeMatMul {
		return fmt.Errorf("task: unsupported type %d", t.Type)
	}
	if t.Status != StatusVerified {
		return fmt.Errorf("task: status %d, want verified", t.Status)
	}
	if t.CreatedAt <= 0 || t.Deadline <= t.CreatedAt {
		return errors.New("task: invalid timestamps")
	}
	if _, err := crypto.MLDSA65PublicKeyFromBytes(t.Creator); err != nil {
		return fmt.Errorf("task: invalid creator public key: %w", err)
	}
	if err := crypto.ValidateCommitmentNonce(t.Nonce); err != nil {
		return err
	}
	if len(t.PayloadRef) == 0 || len(t.PayloadRef) > 2<<20 || len(t.Meta) > 64<<10 {
		return errors.New("task: payload or metadata size out of bounds")
	}
	if crypto.Blake3_256(t.Meta) != t.MetaHash {
		return errors.New("task: metadata hash mismatch")
	}
	commitment, err := crypto.TaskCommitment(t.Nonce, []byte(t.PayloadRef), t.Meta)
	if err != nil {
		return err
	}
	if commitment != t.Commitment {
		return errors.New("task: commitment mismatch")
	}
	if expected := ComputeID(t.Type, t.Commitment, t.Creator, t.CreatedAt, t.Deadline, t.PayloadRef, t.ModelRef, t.InputRef); expected != t.ID {
		return errors.New("task: identifier mismatch")
	}
	return nil
}

func (t *Task) ValidatePending() error {
	if t == nil {
		return errors.New("task: nil task")
	}
	if t.Status != StatusPending {
		return fmt.Errorf("task: status %d is not pending", t.Status)
	}
	if t.Type != TaskTypeMatMul {
		return fmt.Errorf("task: unsupported type %d", t.Type)
	}
	if _, err := crypto.MLDSA65PublicKeyFromBytes(t.Creator); err != nil {
		return fmt.Errorf("task: invalid creator public key: %w", err)
	}
	if err := crypto.ValidateCommitmentNonce(t.Nonce); err != nil {
		return err
	}
	now := time.Now().Unix()
	if t.CreatedAt <= 0 || t.Deadline <= t.CreatedAt || t.Deadline <= now {
		return errors.New("task: invalid or expired deadline")
	}
	const maxLifetimeSeconds = int64((24 * time.Hour) / time.Second)
	const allowedClockSkewSeconds = int64(300)
	if t.CreatedAt > now+allowedClockSkewSeconds ||
		t.Deadline-t.CreatedAt > maxLifetimeSeconds ||
		t.Deadline > now+maxLifetimeSeconds+allowedClockSkewSeconds {
		return errors.New("task: creation time or lifetime out of bounds")
	}
	if len(t.PayloadRef) == 0 || len(t.PayloadRef) > 2<<20 || len(t.Meta) > 64<<10 {
		return errors.New("task: payload or metadata size out of bounds")
	}
	if crypto.Blake3_256(t.Meta) != t.MetaHash {
		return errors.New("task: metadata hash mismatch")
	}
	commitment, err := crypto.TaskCommitment(t.Nonce, []byte(t.PayloadRef), t.Meta)
	if err != nil {
		return err
	}
	if commitment != t.Commitment {
		return errors.New("task: commitment mismatch")
	}
	if expected := ComputeID(t.Type, t.Commitment, t.Creator, t.CreatedAt, t.Deadline, t.PayloadRef, t.ModelRef, t.InputRef); expected != t.ID {
		return errors.New("task: identifier mismatch")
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
	t.Worker = append([]byte(nil), worker...)
	t.Status = StatusAssigned
	return nil
}

func (t *Task) Complete(resultHash [32]byte, resultRef string, proof []byte) error {
	if t.Status != StatusAssigned {
		return fmt.Errorf("task status %d, want assigned", t.Status)
	}
	t.ResultHash = resultHash
	t.ResultRef = resultRef
	t.Proof = append([]byte(nil), proof...)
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
