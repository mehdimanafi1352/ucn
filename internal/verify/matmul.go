// Package verify implements probabilistic verification of MatMul tasks.
//
// SECURITY BASIS: Probabilistic verification, not a zero-knowledge proof.
// Security depends on the low-rank random linear systems conjecture
// (ESA 2026 PoUW paper), which is NOT proven.
package verify

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/task"
)

const (
	DefaultMatrixDim  = 256
	DefaultSpotChecks = 16
)

var (
	ErrDimensionMismatch = errors.New("verify: matrix dimension mismatch")
	ErrSpotCheckFailed   = errors.New("verify: spot check failed")
)

type MatMulTask struct {
	Dim int
	A   []uint32
	B   []uint32
}

func NewMatMulTask(dim int, a, b []uint32) (*MatMulTask, error) {
	if dim <= 0 {
		return nil, fmt.Errorf("dim must be positive, got %d", dim)
	}
	if len(a) != dim*dim || len(b) != dim*dim {
		return nil, ErrDimensionMismatch
	}
	return &MatMulTask{Dim: dim, A: a, B: b}, nil
}

func (t *MatMulTask) Compute() []uint32 {
	n := t.Dim
	c := make([]uint32, n*n)
	for i := 0; i < n; i++ {
		for k := 0; k < n; k++ {
			aik := t.A[i*n+k]
			if aik == 0 {
				continue
			}
			for j := 0; j < n; j++ {
				c[i*n+j] += aik * t.B[k*n+j]
			}
		}
	}
	return c
}

func (t *MatMulTask) VerifyResult(c []uint32, spotChecks int, seed [32]byte) error {
	n := t.Dim
	if len(c) != n*n {
		return ErrDimensionMismatch
	}
	if spotChecks <= 0 {
		spotChecks = DefaultSpotChecks
	}
	if spotChecks > n {
		spotChecks = n
	}
	idxs := deriveIndices(seed, n, spotChecks)
	for _, i := range idxs {
		for j := 0; j < n; j++ {
			var sum uint32
			for k := 0; k < n; k++ {
				sum += t.A[i*n+k] * t.B[k*n+j]
			}
			if sum != c[i*n+j] {
				return fmt.Errorf("%w: row %d col %d", ErrSpotCheckFailed, i, j)
			}
		}
	}
	return nil
}

func deriveIndices(seed [32]byte, n, spotChecks int) []int {
	if spotChecks > n {
		spotChecks = n
	}
	out := make([]int, 0, spotChecks)
	seen := make(map[int]bool, spotChecks)
	counter := uint64(0)
	for len(out) < spotChecks {
		h := crypto.SHA3_256(append(seed[:], crypto.Uint64ToBytes(counter)...))
		idx := int(h[0])<<8 | int(h[1])
		idx = idx % n
		if !seen[idx] {
			seen[idx] = true
			out = append(out, idx)
		}
		counter++
	}
	return out
}

func HashResult(c []uint32) [32]byte {
	buf := make([]byte, len(c)*4)
	for i, v := range c {
		buf[i*4+0] = byte(v >> 24)
		buf[i*4+1] = byte(v >> 16)
		buf[i*4+2] = byte(v >> 8)
		buf[i*4+3] = byte(v)
	}
	return crypto.Blake3_256(buf)
}

type matmulPayload struct {
	A []uint32 `json:"a"`
	B []uint32 `json:"b"`
}

func VerifyTask(t *task.Task) error {
	if t == nil {
		return fmt.Errorf("verify: nil task")
	}
	if t.Type != task.TaskTypeMatMul {
		return fmt.Errorf("verify: unsupported task type %d", t.Type)
	}
	if t.Status != task.StatusVerified {
		return fmt.Errorf("verify: task status %d, want verified", t.Status)
	}
	if t.CreatedAt <= 0 || t.Deadline < t.CreatedAt {
		return fmt.Errorf("verify: invalid task timestamps")
	}
	if _, err := crypto.MLDSA65PublicKeyFromBytes(t.Creator); err != nil {
		return fmt.Errorf("verify: invalid creator public key: %w", err)
	}
	payloadBytes := []byte(t.PayloadRef)
	expectedCommitment, err := crypto.TaskCommitmentFromHashes(t.Nonce, crypto.Blake3_256(payloadBytes), t.MetaHash)
	if err != nil {
		return fmt.Errorf("verify: invalid commitment nonce: %w", err)
	}
	if expectedCommitment != t.Commitment {
		return fmt.Errorf("verify: task commitment mismatch")
	}
	if expectedID := task.ComputeID(t.Type, t.Commitment, t.Creator, t.CreatedAt, t.Deadline, t.PayloadRef, t.ModelRef, t.InputRef); expectedID != t.ID {
		return fmt.Errorf("verify: task identifier mismatch")
	}
	var p matmulPayload
	if err := json.Unmarshal([]byte(t.PayloadRef), &p); err != nil {
		return fmt.Errorf("verify: parse payload: %w", err)
	}
	if len(p.A) == 0 || len(p.A) != len(p.B) {
		return fmt.Errorf("verify: bad matrix size")
	}
	n := int(math.Sqrt(float64(len(p.A))))
	if n*n != len(p.A) {
		return fmt.Errorf("verify: matrix not square")
	}
	mt, err := NewMatMulTask(n, p.A, p.B)
	if err != nil {
		return err
	}
	c := mt.Compute()
	h := HashResult(c)
	if h != t.ResultHash {
		return fmt.Errorf("verify: result hash mismatch")
	}
	return nil
}
