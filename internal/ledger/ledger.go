package ledger

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"

	"github.com/dgraph-io/badger/v4"
	"github.com/ucn/ucn/internal/crypto"
)

var (
	ErrInsufficientBalance = errors.New("ledger: insufficient balance")
	ErrInvalidNonce        = errors.New("ledger: invalid nonce")
	ErrInvalidSignature    = errors.New("ledger: invalid signature")
	ErrSelfTransfer        = errors.New("ledger: self transfer")
	ErrZeroAmount          = errors.New("ledger: zero amount")
	ErrOverflow            = errors.New("ledger: amount overflow")
	ErrAccountNotFound     = errors.New("ledger: account not found")
	ErrTokenNotRegistered  = errors.New("ledger: token not registered")
)

var MaxSupply = new(big.Int).Mul(big.NewInt(21_000_000), new(big.Int).Exp(big.NewInt(10), big.NewInt(8), nil))

// Transaction supports any TokenID.
type Transaction struct {
	ChainID   string
	TokenID   TokenID
	From      [32]byte
	To        [32]byte
	Amount    *big.Int
	Fee       *big.Int
	Nonce     uint64
	PubKey    []byte
	Signature []byte
}

func TxHash(tx *Transaction) [32]byte {
	if tx == nil || tx.Amount == nil || tx.Fee == nil {
		return [32]byte{}
	}
	buf := make([]byte, 0, 512)
	buf = append(buf, []byte("ucn/txhash/v1")...)
	buf = appendUvarint(buf, uint64(len(tx.ChainID)))
	buf = append(buf, []byte(tx.ChainID)...)
	buf = append(buf, tx.TokenID[:]...)
	buf = append(buf, tx.From[:]...)
	buf = append(buf, tx.To[:]...)
	amt := tx.Amount.Bytes()
	buf = appendUvarint(buf, uint64(len(amt)))
	buf = append(buf, amt...)
	fee := tx.Fee.Bytes()
	buf = appendUvarint(buf, uint64(len(fee)))
	buf = append(buf, fee...)
	buf = append(buf, crypto.Uint64ToBytes(tx.Nonce)...)
	buf = appendUvarint(buf, uint64(len(tx.PubKey)))
	buf = append(buf, tx.PubKey...)
	return crypto.SHA3_256(buf)
}

func SignTransaction(kp *crypto.MLDSAKeyPair, tx *Transaction) error {
	tx.PubKey = kp.Public.Bytes()
	h := TxHash(tx)
	sig, err := crypto.MLDSA65Sign(kp, h[:], "ucn/tx/v1")
	if err != nil {
		return err
	}
	tx.Signature = sig
	return nil
}

func AddressFromPubKey(pub []byte) [32]byte { return crypto.SHA3_256(pub) }

func ValidateTransaction(tx *Transaction, expectedChainID string) error {
	if tx == nil {
		return ErrInvalidSignature
	}
	if tx.ChainID != expectedChainID {
		return fmt.Errorf("wrong chain id: got %q", tx.ChainID)
	}
	if tx.From == tx.To {
		return ErrSelfTransfer
	}
	if tx.Amount == nil || tx.Amount.Sign() <= 0 {
		return ErrZeroAmount
	}
	if tx.Fee == nil || tx.Fee.Sign() < 0 {
		return fmt.Errorf("invalid fee")
	}
	if tx.Amount.Cmp(MaxSupply) > 0 || tx.Fee.Cmp(MaxSupply) > 0 {
		return ErrOverflow
	}
	if len(tx.PubKey) == 0 || len(tx.Signature) == 0 {
		return ErrInvalidSignature
	}
	addr := AddressFromPubKey(tx.PubKey)
	if addr != tx.From {
		return fmt.Errorf("from address does not match pubkey")
	}
	pub, err := crypto.MLDSA65PublicKeyFromBytes(tx.PubKey)
	if err != nil {
		return fmt.Errorf("pubkey parse: %w", err)
	}
	h := TxHash(tx)
	if err := crypto.MLDSA65Verify(pub, h[:], tx.Signature, "ucn/tx/v1"); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}
	return nil
}

// Ledger uses a canonical BadgerDB store as the source of truth.
// In-memory cache is optional and only for read performance.
type Ledger struct {
	chainID string
	db      *badger.DB
}

func New(chainID string, db *badger.DB) *Ledger {
	return &Ledger{chainID: chainID, db: db}
}

// Key helpers (exact format from the auditor):
//
//	account/{addr_hex}/balance/{token_hex}
//	account/{addr_hex}/nonce
//	account/{addr_hex}/pubkey
//	token/{token_hex}/meta
func balanceKey(addr [32]byte, tok TokenID) []byte {
	return []byte(fmt.Sprintf("account/%s/balance/%s", hex.EncodeToString(addr[:]), tok.String()))
}
func nonceKey(addr [32]byte) []byte {
	return []byte(fmt.Sprintf("account/%s/nonce", hex.EncodeToString(addr[:])))
}
func pubkeyKey(addr [32]byte) []byte {
	return []byte(fmt.Sprintf("account/%s/pubkey", hex.EncodeToString(addr[:])))
}
func tokenMetaKey(tok TokenID) []byte {
	return []byte(fmt.Sprintf("token/%s/meta", tok.String()))
}

func nativeSupplyKey() []byte { return []byte("supply/native") }

// addNativeSupplyTxn enforces the protocol-wide native supply ceiling inside
// the same Badger transaction that changes balances.
func addNativeSupplyTxn(txn *badger.Txn, amount *big.Int) error {
	if amount == nil || amount.Sign() < 0 {
		return ErrOverflow
	}
	current := new(big.Int)
	item, err := txn.Get(nativeSupplyKey())
	if err == nil {
		if err := item.Value(func(v []byte) error { current.SetBytes(v); return nil }); err != nil {
			return err
		}
	} else if !errors.Is(err, badger.ErrKeyNotFound) {
		return err
	}
	next := new(big.Int).Add(current, amount)
	if next.Cmp(MaxSupply) > 0 {
		return ErrOverflow
	}
	return txn.Set(nativeSupplyKey(), next.Bytes())
}

// RegisterToken registers a token. Only native token is auto-registered.
func (l *Ledger) RegisterToken(meta TokenMeta) error {
	data, err := encodeTokenMeta(meta)
	if err != nil {
		return err
	}
	return l.db.Update(func(txn *badger.Txn) error {
		return txn.Set(tokenMetaKey(meta.ID), data)
	})
}

func (l *Ledger) GetTokenMeta(tok TokenID) (*TokenMeta, error) {
	var meta *TokenMeta
	err := l.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(tokenMetaKey(tok))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrTokenNotRegistered
			}
			return err
		}
		return item.Value(func(val []byte) error {
			m, decErr := decodeTokenMeta(val)
			meta = m
			return decErr
		})
	})
	return meta, err
}

// GetBalance reads the balance for (addr, token) from DB.
func (l *Ledger) GetBalance(addr [32]byte, tok TokenID) (*big.Int, error) {
	var out *big.Int
	err := l.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(balanceKey(addr, tok))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				out = big.NewInt(0)
				return nil
			}
			return err
		}
		return item.Value(func(val []byte) error {
			out = new(big.Int).SetBytes(val)
			return nil
		})
	})
	return out, err
}

// GetNonce reads the nonce for addr.
func (l *Ledger) GetNonce(addr [32]byte) (uint64, error) {
	var out uint64
	err := l.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(nonceKey(addr))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return nil
			}
			return err
		}
		return item.Value(func(val []byte) error {
			if len(val) != 8 {
				return errors.New("bad nonce encoding")
			}
			out = binary.BigEndian.Uint64(val)
			return nil
		})
	})
	return out, err
}

func (l *Ledger) GetPubKey(addr [32]byte) ([]byte, error) {
	var out []byte
	err := l.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(pubkeyKey(addr))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrAccountNotFound
			}
			return err
		}
		return item.Value(func(val []byte) error {
			out = append([]byte(nil), val...)
			return nil
		})
	})
	return out, err
}

// Mint creates new tokens for the native UCN token only. Used for block rewards.
func (l *Ledger) Mint(pub []byte, amount *big.Int) error {
	if amount == nil {
		return ErrZeroAmount
	}
	if amount.Sign() < 0 {
		return ErrZeroAmount
	}
	if amount.Sign() == 0 {
		return nil
	}
	addr := AddressFromPubKey(pub)
	return l.db.Update(func(txn *badger.Txn) error {
		// read current
		cur := big.NewInt(0)
		item, err := txn.Get(balanceKey(addr, NativeTokenID))
		if err == nil {
			_ = item.Value(func(val []byte) error { cur = new(big.Int).SetBytes(val); return nil })
		} else if !errors.Is(err, badger.ErrKeyNotFound) {
			return err
		}
		newBal := new(big.Int).Add(cur, amount)
		if err := addNativeSupplyTxn(txn, amount); err != nil {
			return err
		}
		if err := txn.Set(balanceKey(addr, NativeTokenID), newBal.Bytes()); err != nil {
			return err
		}
		// store pubkey
		if err := txn.Set(pubkeyKey(addr), pub); err != nil {
			return err
		}
		return nil
	})
}

// MintToken mints any registered token (for testing; not exposed in production RPC).
func (l *Ledger) MintToken(pub []byte, tok TokenID, amount *big.Int) error {
	if amount == nil || amount.Sign() < 0 {
		return ErrZeroAmount
	}
	if amount.Sign() == 0 {
		return nil
	}
	addr := AddressFromPubKey(pub)
	return l.db.Update(func(txn *badger.Txn) error {
		if _, err := txn.Get(tokenMetaKey(tok)); err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrTokenNotRegistered
			}
			return err
		}
		cur := big.NewInt(0)
		item, err := txn.Get(balanceKey(addr, tok))
		if err == nil {
			_ = item.Value(func(val []byte) error { cur = new(big.Int).SetBytes(val); return nil })
		} else if !errors.Is(err, badger.ErrKeyNotFound) {
			return err
		}
		newBal := new(big.Int).Add(cur, amount)
		if tok == NativeTokenID {
			if err := addNativeSupplyTxn(txn, amount); err != nil {
				return err
			}
		}
		return txn.Set(balanceKey(addr, tok), newBal.Bytes())
	})
}

// ApplyTransaction atomically applies a transaction to canonical state.
func (l *Ledger) ApplyTransaction(tx *Transaction) error {
	if err := ValidateTransaction(tx, l.chainID); err != nil {
		return err
	}
	return l.db.Update(func(txn *badger.Txn) error { return applyTransactionTxn(txn, tx) })
}

// ApplyBlock commits every transaction and the unique block reward in one Badger transaction.
// A block hash marker makes replay/re-submission idempotent across RPC and P2P paths.
func (l *Ledger) ApplyBlock(blockHash [32]byte, txs []*Transaction, rewardPub []byte, reward *big.Int) error {
	return l.ApplyBlockWithCommit(blockHash, txs, rewardPub, reward, nil)
}

// ApplyBlockWithCommit atomically applies ledger effects, persists the canonical
// block record through persist, and records the idempotency marker.
func (l *Ledger) ApplyBlockWithCommit(blockHash [32]byte, txs []*Transaction, rewardPub []byte, reward *big.Int, persist func(*badger.Txn) error) error {
	marker := []byte("applied-block/" + hex.EncodeToString(blockHash[:]))
	return l.db.Update(func(txn *badger.Txn) error {
		if _, err := txn.Get(marker); err == nil {
			// A retry must still be able to repair a missing canonical block
			// record without applying its financial effects twice.
			if persist != nil {
				return persist(txn)
			}
			return nil
		} else if !errors.Is(err, badger.ErrKeyNotFound) {
			return err
		}
		for _, tx := range txs {
			if err := ValidateTransaction(tx, l.chainID); err != nil {
				return err
			}
			if err := applyTransactionTxnWithFee(txn, tx, rewardPub); err != nil {
				return err
			}
		}
		if reward != nil && reward.Sign() > 0 {
			if len(rewardPub) == 0 {
				return errors.New("missing reward public key")
			}
			addr := AddressFromPubKey(rewardPub)
			cur := big.NewInt(0)
			if item, err := txn.Get(balanceKey(addr, NativeTokenID)); err == nil {
				if err := item.Value(func(v []byte) error { cur = new(big.Int).SetBytes(v); return nil }); err != nil {
					return err
				}
			} else if !errors.Is(err, badger.ErrKeyNotFound) {
				return err
			}
			next := new(big.Int).Add(cur, reward)
			if err := addNativeSupplyTxn(txn, reward); err != nil {
				return err
			}
			if err := txn.Set(balanceKey(addr, NativeTokenID), next.Bytes()); err != nil {
				return err
			}
			if err := txn.Set(pubkeyKey(addr), rewardPub); err != nil {
				return err
			}
		}
		if persist != nil {
			if err := persist(txn); err != nil {
				return err
			}
		}
		return txn.Set(marker, []byte{1})
	})
}

func applyTransactionTxn(txn *badger.Txn, tx *Transaction) error {
    return applyTransactionTxnWithFee(txn, tx, nil)
}

// applyTransactionTxnWithFee applies tx; if feeRecipient != nil, tx.Fee is credited to it.
func applyTransactionTxnWithFee(txn *badger.Txn, tx *Transaction, feeRecipient []byte) error {
	if _, err := txn.Get(tokenMetaKey(tx.TokenID)); err != nil {
		if errors.Is(err, badger.ErrKeyNotFound) {
			return ErrTokenNotRegistered
		}
		return err
	}
	item, err := txn.Get(pubkeyKey(tx.From))
	if err != nil && !errors.Is(err, badger.ErrKeyNotFound) {
		return err
	}
	if err == nil {
		var stored []byte
		if err := item.Value(func(v []byte) error { stored = append([]byte(nil), v...); return nil }); err != nil {
			return err
		}
		if string(stored) != string(tx.PubKey) {
			return ErrAccountNotFound
		}
	} else if err := txn.Set(pubkeyKey(tx.From), tx.PubKey); err != nil {
		return err
	}

	var nonce uint64
	if item, err := txn.Get(nonceKey(tx.From)); err == nil {
		if err := item.Value(func(v []byte) error {
			if len(v) != 8 {
				return errors.New("bad nonce encoding")
			}
			nonce = binary.BigEndian.Uint64(v)
			return nil
		}); err != nil {
			return err
		}
	} else if !errors.Is(err, badger.ErrKeyNotFound) {
		return err
	}
	if nonce == ^uint64(0) {
		return ErrInvalidNonce
	}
	if tx.Nonce != nonce+1 {
		return fmt.Errorf("%w: got %d, want %d", ErrInvalidNonce, tx.Nonce, nonce+1)
	}

	fromBal := big.NewInt(0)
	if item, err := txn.Get(balanceKey(tx.From, tx.TokenID)); err == nil {
		if err := item.Value(func(v []byte) error { fromBal = new(big.Int).SetBytes(v); return nil }); err != nil {
			return err
		}
	} else if !errors.Is(err, badger.ErrKeyNotFound) {
		return err
	}
	total := new(big.Int).Add(tx.Amount, tx.Fee)
	if fromBal.Cmp(total) < 0 {
		return ErrInsufficientBalance
	}

	toBal := big.NewInt(0)
	if item, err := txn.Get(balanceKey(tx.To, tx.TokenID)); err == nil {
		if err := item.Value(func(v []byte) error { toBal = new(big.Int).SetBytes(v); return nil }); err != nil {
			return err
		}
	} else if !errors.Is(err, badger.ErrKeyNotFound) {
		return err
	}
	if err := txn.Set(balanceKey(tx.From, tx.TokenID), new(big.Int).Sub(fromBal, total).Bytes()); err != nil {
		return err
	}
	if err := txn.Set(balanceKey(tx.To, tx.TokenID), new(big.Int).Add(toBal, tx.Amount).Bytes()); err != nil {
		return err
	}
	if feeRecipient != nil && tx.Fee.Sign() > 0 {
		feeAddr := AddressFromPubKey(feeRecipient)
		feeBal := new(big.Int)
		if item, err := txn.Get(balanceKey(feeAddr, tx.TokenID)); err == nil {
			if err := item.Value(func(v []byte) error { feeBal.SetBytes(v); return nil }); err != nil {
				return err
			}
		} else if !errors.Is(err, badger.ErrKeyNotFound) {
			return err
		}
		feeBal.Add(feeBal, tx.Fee)
		if err := txn.Set(balanceKey(feeAddr, tx.TokenID), feeBal.Bytes()); err != nil {
			return err
		}
		if err := txn.Set(pubkeyKey(feeAddr), feeRecipient); err != nil {
			return err
		}
	}
	return txn.Set(nonceKey(tx.From), crypto.Uint64ToBytes(tx.Nonce))
}

// --- encoding helpers ---

func encodeTokenMeta(m TokenMeta) ([]byte, error) {
	buf := make([]byte, 0, 64)
	buf = append(buf, m.ID[:]...)
	buf = append(buf, m.Decimals)
	buf = appendUvarint(buf, uint64(len(m.Symbol)))
	buf = append(buf, []byte(m.Symbol)...)
	buf = appendUvarint(buf, uint64(len(m.Name)))
	buf = append(buf, []byte(m.Name)...)
	buf = appendUvarint(buf, uint64(len(m.Supply)))
	buf = append(buf, []byte(m.Supply)...)
	return buf, nil
}

func decodeTokenMeta(b []byte) (*TokenMeta, error) {
	m := &TokenMeta{}
	off := 0
	copy(m.ID[:], b[off:off+8])
	off += 8
	m.Decimals = b[off]
	off++
	n, k := binary.Uvarint(b[off:])
	off += k
	m.Symbol = string(b[off : off+int(n)])
	off += int(n)
	n, k = binary.Uvarint(b[off:])
	off += k
	m.Name = string(b[off : off+int(n)])
	off += int(n)
	n, k = binary.Uvarint(b[off:])
	off += k
	m.Supply = string(b[off : off+int(n)])
	return m, nil
}

func appendUvarint(b []byte, v uint64) []byte {
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(tmp[:], v)
	return append(b, tmp[:n]...)
}
