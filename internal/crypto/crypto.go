package crypto

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/hkdf"
    "crypto/mlkem"
    "crypto/mldsa"
    "crypto/rand"
    "crypto/sha3"
    "encoding/binary"
    "errors"
    "fmt"

    "golang.org/x/crypto/argon2"
    "lukechampine.com/blake3"
)

type MLDSAKeyPair struct {
    Private *mldsa.PrivateKey
    Public  *mldsa.PublicKey
}

func GenerateMLDSA65KeyPair() (*MLDSAKeyPair, error) {
    sk, err := mldsa.GenerateKey(mldsa.MLDSA65())
    if err != nil {
        return nil, fmt.Errorf("generate ML-DSA-65: %w", err)
    }
    return &MLDSAKeyPair{Private: sk, Public: sk.PublicKey()}, nil
}

func MLDSA65Sign(kp *MLDSAKeyPair, msg []byte, context string) ([]byte, error) {
    opts := &mldsa.Options{Context: context}
    return kp.Private.Sign(nil, msg, opts)
}

func MLDSA65Verify(pub *mldsa.PublicKey, msg, sig []byte, context string) error {
    opts := &mldsa.Options{Context: context}
    return mldsa.Verify(pub, msg, sig, opts)
}

func MLDSA65SignDeterministic(kp *MLDSAKeyPair, msg []byte, context string) ([]byte, error) {
    opts := &mldsa.Options{Context: context}
    return kp.Private.SignDeterministic(msg, opts)
}

func MLDSA65PublicKeyFromBytes(b []byte) (*mldsa.PublicKey, error) {
    return mldsa.NewPublicKey(mldsa.MLDSA65(), b)
}

func MLDSA65PrivateKeyFromSeed(seed []byte) (*mldsa.PrivateKey, error) {
    return mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
}

type MLKEM768KeyPair struct {
    Decapsulation *mlkem.DecapsulationKey768
    Encapsulation *mlkem.EncapsulationKey768
}

func GenerateMLKEM768KeyPair() (*MLKEM768KeyPair, error) {
    dk, err := mlkem.GenerateKey768()
    if err != nil {
        return nil, fmt.Errorf("generate ML-KEM-768: %w", err)
    }
    return &MLKEM768KeyPair{Decapsulation: dk, Encapsulation: dk.EncapsulationKey()}, nil
}

func MLKEM768Encapsulate(ek *mlkem.EncapsulationKey768) (sharedKey, ciphertext []byte) {
    return ek.Encapsulate()
}

func MLKEM768Decapsulate(dk *mlkem.DecapsulationKey768, ciphertext []byte) ([]byte, error) {
    if len(ciphertext) != mlkem.CiphertextSize768 {
        return nil, fmt.Errorf("invalid ciphertext size: got %d, want %d", len(ciphertext), mlkem.CiphertextSize768)
    }
    return dk.Decapsulate(ciphertext)
}

func SHA3_256(data []byte) [32]byte { return sha3.Sum256(data) }
func SHA3_512(data []byte) [64]byte { return sha3.Sum512(data) }

func DeriveKeyFromSecret(secret, salt, info []byte, keyLen int) ([]byte, error) {
    if keyLen <= 0 {
        return nil, errors.New("keyLen must be positive")
    }
    return hkdf.Key(sha3.New256, secret, salt, string(info), keyLen)
}

func AESGCMEncrypt(key, plaintext, aad []byte) ([]byte, error) {
    if len(key) != 32 {
        return nil, fmt.Errorf("AES-256 key must be 32 bytes, got %d", len(key))
    }
    block, err := aes.NewCipher(key)
    if err != nil { return nil, err }
    gcm, err := cipher.NewGCM(block)
    if err != nil { return nil, err }
    nonce := make([]byte, gcm.NonceSize())
    if _, err := rand.Read(nonce); err != nil { return nil, err }
    return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

func AESGCMDecrypt(key, ciphertext, aad []byte) ([]byte, error) {
    if len(key) != 32 {
        return nil, fmt.Errorf("AES-256 key must be 32 bytes, got %d", len(key))
    }
    block, err := aes.NewCipher(key)
    if err != nil { return nil, err }
    gcm, err := cipher.NewGCM(block)
    if err != nil { return nil, err }
    if len(ciphertext) < gcm.NonceSize() {
        return nil, errors.New("ciphertext too short")
    }
    nonce, ct := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
    return gcm.Open(nil, nonce, ct, aad)
}

type Argon2idParams struct {
    Time    uint32
    Memory  uint32
    Threads uint8
    KeyLen  uint32
}

var DefaultArgon2idParams = Argon2idParams{Time: 3, Memory: 64 * 1024, Threads: 4, KeyLen: 32}

func DeriveWalletKey(password, salt []byte, params Argon2idParams) []byte {
    return argon2.IDKey(password, salt, params.Time, params.Memory, params.Threads, params.KeyLen)
}

func GenerateSalt() ([]byte, error) {
    salt := make([]byte, 16)
    if _, err := rand.Read(salt); err != nil { return nil, err }
    return salt, nil
}

func Blake3_256(data []byte) [32]byte { return blake3.Sum256(data) }

const (
	domainCommitment = "UCN/v2/task-commitment"
	MaxCommitmentNonceBytes = 64
)

func TaskCommitment(nonce []byte, payload, meta []byte) ([32]byte, error) {
	return TaskCommitmentFromHashes(nonce, Blake3_256(payload), Blake3_256(meta))
}

// TaskCommitmentFromHashes verifies the commitment using the payload and
// metadata hashes carried by a task, without requiring the original metadata.
func TaskCommitmentFromHashes(nonce []byte, payloadHash, metaHash [32]byte) ([32]byte, error) {
	if err := ValidateCommitmentNonce(nonce); err != nil {
		return [32]byte{}, err
	}
	h := sha3.New256()
	_, _ = h.Write([]byte(domainCommitment))
	_, _ = h.Write(nonce)
	_, _ = h.Write(payloadHash[:])
	_, _ = h.Write(metaHash[:])
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}

func ValidateCommitmentNonce(nonce []byte) error {
	if len(nonce) < 16 {
		return errors.New("commitment nonce too short")
	}
	if len(nonce) > MaxCommitmentNonceBytes {
		return fmt.Errorf("commitment nonce too long: %d bytes (maximum %d)", len(nonce), MaxCommitmentNonceBytes)
	}
	return nil
}

func Uint64ToBytes(v uint64) []byte {
    b := make([]byte, 8)
    binary.BigEndian.PutUint64(b, v)
    return b
}
