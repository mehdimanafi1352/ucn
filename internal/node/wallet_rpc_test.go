package node

import (
	"path/filepath"
	"testing"
)

func TestWalletFilePathRejectsTraversalAndAbsolutePaths(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "wallets")
	for _, name := range []string{
		"../outside.dat",
		"..\\outside.dat",
		"/tmp/outside.dat",
		"C:\\Windows\\win.ini",
		"C:outside.dat",
		".",
		"..",
	} {
		if path, err := walletFilePath(dir, name); err == nil {
			t.Errorf("wallet filename %q accepted as %q", name, path)
		}
	}
}

func TestWalletFilePathUsesDefaultAndKeepsSimpleNamesInsideDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "wallets")
	path, err := walletFilePath(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "wallet.dat") {
		t.Fatalf("got %q, want default wallet path", path)
	}
	path, err = walletFilePath(dir, "cold-storage.wallet")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "cold-storage.wallet") {
		t.Fatalf("got %q, want path inside wallet directory", path)
	}
}
