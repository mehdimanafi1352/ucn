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
	h := crypto.SHA3_256(append(commitment[:], append(append(creator, crypto.Uint64ToBytes(uint64(now))...), []byte(payloadRef)...)...))
	return &Task{
		ID: h, Type: t, Creator: creator, Nonce: nonce, Commitment: commitment,
		PayloadRef: payloadRef, MetaHash: metaHash, ModelRef: modelRef, InputRef: inputRef,
		CreatedAt: now, Deadline: now + int64(deadline.Seconds()), Status: StatusPending,
		Meta: append([]byte(nil), meta...),
	}, nil
}


func (t *Task) ValidatePending() error {
	if t == nil { return errors.New("task: nil task") }
	if t.Status != StatusPending { return fmt.Errorf("task: status %d is not pending", t.Status) }
	if t.Type != TaskTypeMatMul { return fmt.Errorf("task: unsupported type %d", t.Type) }
	if len(t.Creator) == 0 { return errors.New("task: missing creator key") }
	if _, err := crypto.MLDSA65PublicKeyFromBytes(t.Creator); err != nil {
		return fmt.Errorf("task: invalid creator key: %w", err)
	}
	if err := crypto.ValidateCommitmentNonce(t.Nonce); err != nil { return err }
	now := time.Now().Unix()
	if t.CreatedAt <= 0 || t.Deadline <= t.CreatedAt || t.Deadline <= now {
		return errors.New("task: invalid or expired deadline")
	}
	const maxLifetimeSeconds = int64((24 * time.Hour) / time.Second)
	const allowedClockSkewSeconds = int64(300)
	if t.CreatedAt > now+allowedClockSkewSeconds ||
		t.Deadline-t.CreatedAt > maxLifetimeSeconds+allowedClockSkewSeconds ||
		t.Deadline > now+maxLifetimeSeconds+allowedClockSkewSeconds {
		return errors.New("task: creation time or lifetime out of bounds")
	}
	if len(t.PayloadRef) == 0 || len(t.PayloadRef) > 1<<20 || len(t.Meta) > 64<<10 {
		return errors.New("task: payload or metadata size out of bounds")
	}
	payload := []byte(t.PayloadRef)
	commitment, err := crypto.TaskCommitment(t.Nonce, payload, t.Meta)
	if err != nil { return err }
	if commitment != t.Commitment { return errors.New("task: commitment mismatch") }
	if crypto.Blake3_256(t.Meta) != t.MetaHash { return errors.New("task: metadata hash mismatch") }
	buf := make([]byte, 0, 32+len(t.Creator)+8+len(payload))
	buf = append(buf, commitment[:]...)
	buf = append(buf, t.Creator...)
	buf = append(buf, crypto.Uint64ToBytes(uint64(t.CreatedAt))...)
	buf = append(buf, payload...)
	if crypto.SHA3_256(buf) != t.ID { return errors.New("task: id mismatch") }
	return nil
}

func (t *Task) Assign(worker []byte) error {
	if t.Status != StatusPending {
		return ErrTaskNotPending
	}
	if time.Now().Unix() > t.Deadline {
		t.Status = StatusExpired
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
