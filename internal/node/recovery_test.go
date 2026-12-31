package node

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSanitizeBadgerDirQuarantinesCorruptSSTAndStops(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "node.db")
	if err := os.MkdirAll(dbPath, 0o700); err != nil {
		t.Fatal(err)
	}
	sstPath := filepath.Join(dbPath, "000001.sst")
	if err := os.WriteFile(sstPath, []byte{0, 0, 0, 0}, 0o600); err != nil {
		t.Fatal(err)
	}

	err := sanitizeBadgerDir(dbPath)
	if !errors.Is(err, ErrDatabaseQuarantined) {
		t.Fatalf("got %v, want ErrDatabaseQuarantined", err)
	}
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("original database path still exists: %v", err)
	}
	matches, err := filepath.Glob(dbPath + ".corrupted_*")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("got %d quarantined directories, want exactly one", len(matches))
	}
	if _, err := os.Stat(filepath.Join(matches[0], "000001.sst")); err != nil {
		t.Fatalf("quarantined database file missing: %v", err)
	}
}

func TestSanitizeBadgerDirPreservesNonzeroSST(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "node.db")
	if err := os.MkdirAll(dbPath, 0o700); err != nil {
		t.Fatal(err)
	}
	sstPath := filepath.Join(dbPath, "000001.sst")
	if err := os.WriteFile(sstPath, []byte{0, 1, 0, 2}, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := sanitizeBadgerDir(dbPath); err != nil {
		t.Fatalf("valid SST rejected: %v", err)
	}
	if _, err := os.Stat(sstPath); err != nil {
		t.Fatalf("valid database was moved or deleted: %v", err)
	}
}

func TestSanitizeBadgerDirAllowsMissingDatabasePath(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "not-created")
	if err := sanitizeBadgerDir(dbPath); err != nil {
		t.Fatalf("missing database path should be initialized normally: %v", err)
	}
}
