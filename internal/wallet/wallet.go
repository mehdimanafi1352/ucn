package wallet

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/tyler-smith/go-bip39"
	"github.com/ucn/ucn/internal/crypto"
	"github.com/ucn/ucn/internal/ledger"
)

var (
	ErrWrongPassphrase = errors.New("wallet: wrong passphrase or corrupted file")
	ErrNoFile          = errors.New("wallet: wallet file not found")
	ErrBadMnemonic     = errors.New("wallet: invalid 24-word mnemonic")
)

type encryptedFile struct {
	Version    uint8  `json:"version"`
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
	PubKey     []byte `json:"pubkey"`
}

const seedLen = 32

type Wallet struct {
	KeyPair  *crypto.MLDSAKeyPair
	Mnemonic string
	Path     string
}

func Create(path, passphrase string) (*Wallet, error) {
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return nil, err
	}
	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return nil, err
	}
	return createFromMnemonic(path, passphrase, mnemonic)
}

func Restore(path, passphrase, mnemonic string) (*Wallet, error) {
	if !bip39.IsMnemonicValid(mnemonic) {
		return nil, ErrBadMnemonic
	}
	return createFromMnemonic(path, passphrase, mnemonic)
}

func createFromMnemonic(path, passphrase, mnemonic string) (*Wallet, error) {
	bip39Seed := bip39.NewSeed(mnemonic, "")
	if len(bip39Seed) < seedLen {
		return nil, errors.New("wallet: bip39 seed too short")
	}
	mlSeed := bip39Seed[:seedLen]
	priv, err := crypto.MLDSA65PrivateKeyFromSeed(mlSeed)
	if err != nil {
		return nil, err
	}
	kp := &crypto.MLDSAKeyPair{Private: priv, Public: priv.PublicKey()}
	if err := save(kp, path, passphrase); err != nil {
		return nil, err
	}
	return &Wallet{KeyPair: kp, Mnemonic: mnemonic, Path: path}, nil
}

func Load(path, passphrase string) (*Wallet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("[wallet/Load] file not found: %s", path)
			return nil, ErrNoFile
		}
		return nil, err
	}
	var ef encryptedFile
	if err := json.Unmarshal(data, &ef); err != nil {
		return nil, fmt.Errorf("wallet file corrupt: %w", err)
	}
	if ef.Version != 1 {
		return nil, fmt.Errorf("unsupported wallet version %d", ef.Version)
	}
	log.Printf("[wallet/Load] path=%s passlen=%d salt=%d nonce=%d ct=%d pub=%d",
		path, len(passphrase), len(ef.Salt), len(ef.Nonce), len(ef.Ciphertext), len(ef.PubKey))

	key := crypto.DeriveWalletKey([]byte(passphrase), ef.Salt, crypto.DefaultArgon2idParams)
	if len(key) >= 4 {
		// (removed: debug log of key bytes)
	}

	combined := make([]byte, 0, len(ef.Nonce)+len(ef.Ciphertext))
	combined = append(combined, ef.Nonce...)
	combined = append(combined, ef.Ciphertext...)

	plain, err := crypto.AESGCMDecrypt(key, combined, []byte("ucn-wallet-v1"))
	if err != nil {
		log.Printf("[wallet/Load] AESGCMDecrypt FAILED: %v", err)
		return nil, ErrWrongPassphrase
	}
	log.Printf("[wallet/Load] decrypt OK, plain=%d expected=%d", len(plain), seedLen+len(ef.PubKey))

	if len(plain) != seedLen+len(ef.PubKey) {
		return nil, ErrWrongPassphrase
	}
	seed := plain[:seedLen]
	pubBytes := plain[seedLen:]
	priv, err := crypto.MLDSA65PrivateKeyFromSeed(seed)
	if err != nil {
		return nil, err
	}
	if string(priv.PublicKey().Bytes()) != string(pubBytes) {
		log.Printf("[wallet/Load] pubkey mismatch")
		return nil, ErrWrongPassphrase
	}
	log.Printf("[wallet/Load] SUCCESS: wallet loaded")
	return &Wallet{KeyPair: &crypto.MLDSAKeyPair{Private: priv, Public: priv.PublicKey()}, Path: path}, nil
}

func save(kp *crypto.MLDSAKeyPair, path, passphrase string) error {
	salt, err := crypto.GenerateSalt()
	if err != nil {
		return err
	}
	seed := kp.Private.Bytes()
	pub := kp.Public.Bytes()
	plain := append(append([]byte(nil), seed...), pub...)
	key := crypto.DeriveWalletKey([]byte(passphrase), salt, crypto.DefaultArgon2idParams)
	sealed, err := crypto.AESGCMEncrypt(key, plain, []byte("ucn-wallet-v1"))
	if err != nil {
		return err
	}
	if len(sealed) < 12 {
		return errors.New("wallet: sealed too short")
	}
	nonce := sealed[:12]
	ciphertext := sealed[12:]
	ef := encryptedFile{Version: 1, Salt: salt, Nonce: nonce, Ciphertext: ciphertext, PubKey: pub}
	data, err := json.MarshalIndent(&ef, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (w *Wallet) Address() [32]byte { return crypto.SHA3_256(w.KeyPair.Public.Bytes()) }

func (w *Wallet) PubKeyHex() string { return hex.EncodeToString(w.KeyPair.Public.Bytes()) }

func (w *Wallet) SignOwnershipProof() ([]byte, error) {
	msg := []byte("UCN-OWNERSHIP:" + w.PubKeyHex())
	sig, err := crypto.MLDSA65Sign(w.KeyPair, msg, "ucn/ownership/v1")
	if err != nil {
		return nil, err
	}
	return sig, nil
}

func VerifyOwnershipProof(pubHex string, sig []byte) error {
	pubBytes, err := hex.DecodeString(pubHex)
	if err != nil {
		return err
	}
	pub, err := crypto.MLDSA65PublicKeyFromBytes(pubBytes)
	if err != nil {
		return err
	}
	msg := []byte("UCN-OWNERSHIP:" + pubHex)
	return crypto.MLDSA65Verify(pub, msg, sig, "ucn/ownership/v1")
}

func (w *Wallet) SignTransaction(tx *ledger.Transaction) error {
	return ledger.SignTransaction(w.KeyPair, tx)
}

