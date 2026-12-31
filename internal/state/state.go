package state

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/dgraph-io/badger/v4"
	"github.com/ucn/ucn/internal/consensus"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/task"
)

var (
	ErrNotFound = errors.New("state: not found")
	ErrConflict = errors.New("state: conflict")
)

type Store struct {
	db *badger.DB
}

func Open(path string) (*Store, error) {
	opts := badger.DefaultOptions(path).WithLogger(nil).WithSyncWrites(true)
	db, err := badger.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("state open: %w", err)
	}
	return &Store{db: db}, nil
}

func NewStore(db *badger.DB) *Store { return &Store{db: db} }

func (s *Store) Close() error { return s.db.Close() }

const (
	prefixTask  = "task/"
	prefixMeta  = "meta/"
	prefixBlock = "block/"
)

func taskKey(id [32]byte) []byte { return append([]byte(prefixTask), id[:]...) }
func blockKey(h uint64) []byte   { return []byte(fmt.Sprintf("%s%020d", prefixBlock, h)) }

func (s *Store) PutTask(t *task.Task) error {
	if t == nil {
		return errors.New("state: nil task")
	}
	return s.db.Update(func(txn *badger.Txn) error {
		return s.PutTaskTxn(txn, t)
	})
}

// PutTaskIfAbsent atomically admits a task without replacing an existing task ID.
func (s *Store) PutTaskIfAbsent(t *task.Task) error {
	if t == nil {
		return errors.New("state: nil task")
	}
	return s.db.Update(func(txn *badger.Txn) error {
		_, err := txn.Get(taskKey(t.ID))
		if err == nil {
			return ErrConflict
		}
		if !errors.Is(err, badger.ErrKeyNotFound) {
			return err
		}
		return s.PutTaskTxn(txn, t)
	})
}

// PutTaskTxn stores a task using the caller's Badger transaction.
func (s *Store) PutTaskTxn(txn *badger.Txn, t *task.Task) error {
	if txn == nil || t == nil {
		return errors.New("state: nil transaction or task")
	}
	data, err := encodeTask(t)
	if err != nil {
		return err
	}
	return txn.Set(taskKey(t.ID), data)
}

func (s *Store) GetTask(id [32]byte) (*task.Task, error) {
	var t *task.Task
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(taskKey(id))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrNotFound
			}
			return err
		}
		return item.Value(func(val []byte) error {
			var decErr error
			t, decErr = decodeTask(val)
			return decErr
		})
	})
	return t, err
}

func (s *Store) PutBlock(b *consensus.Block) error {
	return s.db.Update(func(txn *badger.Txn) error {
		return s.PutBlockTxn(txn, b)
	})
}

// PutBlockTxn stores a block using the caller's Badger transaction. This lets
// the canonical block record and its ledger effects commit atomically.
func (s *Store) PutBlockTxn(txn *badger.Txn, b *consensus.Block) error {
	if txn == nil || b == nil {
		return errors.New("state: nil transaction or block")
	}
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return txn.Set(blockKey(b.Height), data)
}


// LatestCanonicalHeight verifies that persisted block keys form a contiguous
// sequence beginning at genesis and returns the final canonical height.
func (s *Store) LatestCanonicalHeight() (uint64, error) {
	var last uint64
	err := s.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = []byte(prefixBlock)
		it := txn.NewIterator(opts)
		defer it.Close()

		var expected uint64
		found := false
		for it.Seek([]byte(prefixBlock)); it.ValidForPrefix([]byte(prefixBlock)); it.Next() {
			key := it.Item().KeyCopy(nil)
			if len(key) <= len(prefixBlock) {
				return fmt.Errorf("invalid canonical block key %q", key)
			}
			height, err := strconv.ParseUint(string(key[len(prefixBlock):]), 10, 64)
			if err != nil {
				return fmt.Errorf("invalid canonical block key %q: %w", key, err)
			}
			if height != expected {
				return fmt.Errorf("canonical block sequence gap: found height %d, expected %d", height, expected)
			}
			found = true
			last = height
			if expected == ^uint64(0) {
				return errors.New("canonical block height exhausted")
			}
			expected++
		}
		if !found {
			return ErrNotFound
		}
		return nil
	})
	return last, err
}

func (s *Store) GetBlock(h uint64) (*consensus.Block, error) {
	var b consensus.Block
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(blockKey(h))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrNotFound
			}
			return err
		}
		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &b)
		})
	})
	return &b, err
}

func (s *Store) SetMeta(key string, value []byte) error {
	return s.db.Update(func(txn *badger.Txn) error { return s.SetMetaTxn(txn, key, value) })
}

// SetMetaTxn stores metadata in the caller's transaction.
func (s *Store) SetMetaTxn(txn *badger.Txn, key string, value []byte) error {
	if txn == nil { return errors.New("state: nil transaction") }
	return txn.Set([]byte(prefixMeta+key), value)
}

func (s *Store) GetMeta(key string) ([]byte, error) {
	var out []byte
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(prefixMeta + key))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrNotFound
			}
			return err
		}
		return item.Value(func(val []byte) error { out = append([]byte(nil), val...); return nil })
	})
	return out, err
}

func encodeTask(t *task.Task) ([]byte, error) {
	buf := make([]byte, 0, 320+len(t.Nonce)+len(t.Creator)+len(t.Worker)+len(t.Proof)+len(t.Meta)+len(t.ModelRef)+len(t.InputRef)+len(t.OutputRef))
	buf = append(buf, t.ID[:]...)
	buf = append(buf, byte(t.Type))
	buf = append(buf, byte(t.Status))
	buf = appendUvarint(buf, uint64(t.CreatedAt))
	buf = appendUvarint(buf, uint64(t.Deadline))
	buf = appendBytes(buf, t.Creator)
	buf = appendBytes(buf, t.Nonce)
	buf = append(buf, t.Commitment[:]...)
	buf = appendBytes(buf, []byte(t.PayloadRef))
	buf = append(buf, t.MetaHash[:]...)
	buf = appendBytes(buf, t.Worker)
	buf = append(buf, t.ResultHash[:]...)
	buf = appendBytes(buf, []byte(t.ResultRef))
	buf = appendBytes(buf, t.Proof)
	buf = appendBytes(buf, t.Meta)
	buf = appendBytes(buf, []byte(t.ModelRef))
	buf = appendBytes(buf, []byte(t.InputRef))
	buf = appendBytes(buf, []byte(t.OutputRef))
	return buf, nil
}

func decodeTask(data []byte) (*task.Task, error) {
	t := &task.Task{}
	off := 0
	if len(data) < 36 {
		return nil, errors.New("truncated task")
	}
	copy(t.ID[:], data[off:off+32])
	off += 32
	t.Type = task.TaskType(data[off])
	off++
	t.Status = task.Status(data[off])
	off++
	v, n := binary.Uvarint(data[off:])
	if n <= 0 {
		return nil, errors.New("bad createdAt")
	}
	t.CreatedAt = int64(v)
	off += n
	v, n = binary.Uvarint(data[off:])
	if n <= 0 {
		return nil, errors.New("bad deadline")
	}
	t.Deadline = int64(v)
	off += n
	var err error
	t.Creator, off, err = readBytes(data, off)
	if err != nil {
		return nil, err
	}
	t.Nonce, off, err = readBytes(data, off)
	if err != nil {
		return nil, err
	}
	if off+32 > len(data) {
		return nil, errors.New("truncated commitment")
	}
	copy(t.Commitment[:], data[off:off+32])
	off += 32
	var pr []byte
	pr, off, err = readBytes(data, off)
	if err != nil {
		return nil, err
	}
	t.PayloadRef = string(pr)
	if off+32 > len(data) {
		return nil, errors.New("truncated metaHash")
	}
	copy(t.MetaHash[:], data[off:off+32])
	off += 32
	t.Worker, off, err = readBytes(data, off)
	if err != nil {
		return nil, err
	}
	if off+32 > len(data) {
		return nil, errors.New("truncated resultHash")
	}
	copy(t.ResultHash[:], data[off:off+32])
	off += 32
	var rr []byte
	rr, off, err = readBytes(data, off)
	if err != nil {
		return nil, err
	}
	t.ResultRef = string(rr)
	t.Proof, off, err = readBytes(data, off)
	if err != nil { return nil, err }
	// Meta was appended in the versioned task encoding; older persisted tasks
	// end immediately after Proof and remain readable.
	if off < len(data) {
		t.Meta, off, err = readBytes(data, off)
		if err != nil { return nil, err }
	}
	if off < len(data) {
		var modelRef, inputRef, outputRef []byte
		modelRef, off, err = readBytes(data, off)
		if err != nil { return nil, err }
		inputRef, off, err = readBytes(data, off)
		if err != nil { return nil, err }
		outputRef, off, err = readBytes(data, off)
		if err != nil { return nil, err }
		t.ModelRef, t.InputRef, t.OutputRef = string(modelRef), string(inputRef), string(outputRef)
	}
	if off != len(data) { return nil, errors.New("trailing task data") }
	return t, nil
}

func appendUvarint(b []byte, v uint64) []byte {
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(tmp[:], v)
	return append(b, tmp[:n]...)
}

func appendBytes(b, data []byte) []byte {
	b = appendUvarint(b, uint64(len(data)))
	return append(b, data...)
}

func readBytes(data []byte, off int) ([]byte, int, error) {
	n, m := binary.Uvarint(data[off:])
	if m <= 0 {
		return nil, 0, errors.New("bad length")
	}
	off += m
	if off+int(n) > len(data) {
		return nil, 0, errors.New("truncated")
	}
	out := make([]byte, n)
	copy(out, data[off:off+int(n)])
	return out, off + int(n), nil
}

var _ = crypto.Blake3_256

// ListTasks returns every task stored in the DB.
func (s *Store) ListTasks() ([]*task.Task, error) {
	var out []*task.Task
	err := s.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = true
		it := txn.NewIterator(opts)
		defer it.Close()
		prefix := []byte(prefixTask)
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()
			var tk *task.Task
			if err := item.Value(func(val []byte) error {
				t, derr := decodeTask(val)
				if derr != nil {
					return nil
				}
				tk = t
				return nil
			}); err != nil {
				return err
			}
			if tk != nil {
				out = append(out, tk)
			}
		}
		return nil
	})
	return out, err
}
