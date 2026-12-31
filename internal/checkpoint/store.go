package checkpoint

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dgraph-io/badger/v4"
)

const (
	prefixCheckpoint = "cp/"
	keyLatest        = "cp/latest"
)

// Store persists checkpoints in a BadgerDB instance.
type Store struct {
	db *badger.DB
}

func NewStore(db *badger.DB) *Store { return &Store{db: db} }

func heightKey(h uint64) []byte {
	return []byte(fmt.Sprintf("%s%020d", prefixCheckpoint, h))
}

// Put writes a checkpoint to the DB and updates the "latest" pointer.
func (s *Store) Put(c *Checkpoint) error {
	return s.db.Update(func(txn *badger.Txn) error { return s.PutTxn(txn, c) })
}

// PutTxn stores a checkpoint and advances its latest pointer in the caller's
// transaction, allowing checkpoint state to commit atomically with a block.
func (s *Store) PutTxn(txn *badger.Txn, c *Checkpoint) error {
	if txn == nil || c == nil {
		return errors.New("checkpoint: nil transaction or checkpoint")
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := txn.Set(heightKey(c.Height), data); err != nil {
		return err
	}
	latest := []byte(fmt.Sprintf("%d", c.Height))
	return txn.Set([]byte(keyLatest), latest)
}

// Get returns the checkpoint at height h, or ErrNotFound.
func (s *Store) Get(h uint64) (*Checkpoint, error) {
	var c *Checkpoint
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(heightKey(h))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrNotFound
			}
			return err
		}
		return item.Value(func(val []byte) error {
			c = &Checkpoint{}
			return json.Unmarshal(val, c)
		})
	})
	return c, err
}

// Latest returns the most recent checkpoint, or ErrNotFound.
func (s *Store) Latest() (*Checkpoint, error) {
	var heightStr string
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(keyLatest))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrNotFound
			}
			return err
		}
		return item.Value(func(val []byte) error {
			heightStr = string(val)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	var h uint64
	if _, err := fmt.Sscanf(heightStr, "%d", &h); err != nil {
		return nil, err
	}
	return s.Get(h)
}

// List returns all checkpoints ordered by height (ascending).
func (s *Store) List() ([]*Checkpoint, error) {
	var out []*Checkpoint
	err := s.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = true
		it := txn.NewIterator(opts)
		defer it.Close()
		prefix := []byte(prefixCheckpoint)
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()
			if string(item.Key()) == keyLatest {
				continue
			}
			if err := item.Value(func(val []byte) error {
				c := &Checkpoint{}
				if err := json.Unmarshal(val, c); err != nil {
					return err
				}
				out = append(out, c)
				return nil
			}); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

// ErrNotFound is returned when a checkpoint does not exist.
var ErrNotFound = errors.New("checkpoint: not found")
