package wallet

import (
	"path/filepath"
	"testing"
)

func TestCreateRestore24Words(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "w.dat")
	w, err := Create(path, "pass1")
	if err != nil { t.Fatal(err) }
	if n := len(splitWords(w.Mnemonic)); n != 24 {
		t.Fatalf("expected 24 words, got %d", n)
	}
	addr1 := w.Address()

	path2 := filepath.Join(dir, "w2.dat")
	w2, err := Restore(path2, "pass2", w.Mnemonic)
	if err != nil { t.Fatal(err) }
	if w2.Address() != addr1 {
		t.Fatal("restored wallet address mismatch")
	}
}

func TestWrongMnemonic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "w.dat")
	if _, err := Restore(path, "x", "not a valid mnemonic at all blah blah blah blah blah"); err == nil {
		t.Fatal("invalid mnemonic accepted")
	}
}

func TestOwnershipProof(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "w.dat")
	w, err := Create(path, "pass")
	if err != nil { t.Fatal(err) }
	sig, err := w.SignOwnershipProof()
	if err != nil { t.Fatal(err) }
	if err := VerifyOwnershipProof(w.PubKeyHex(), sig); err != nil {
		t.Fatalf("valid proof rejected: %v", err)
	}
	// tampered signature
	sig[0] ^= 0xFF
	if err := VerifyOwnershipProof(w.PubKeyHex(), sig); err == nil {
		t.Fatal("tampered proof accepted")
	}
}

func TestLoadWrongPass(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "w.dat")
	if _, err := Create(path, "correct"); err != nil { t.Fatal(err) }
	if _, err := Load(path, "wrong"); err == nil {
		t.Fatal("wrong passphrase accepted")
	}
}

func splitWords(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' {
			if cur != "" { out = append(out, cur); cur = "" }
		} else { cur += string(r) }
	}
	if cur != "" { out = append(out, cur) }
	return out
}
