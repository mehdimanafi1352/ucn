package node

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrDatabaseQuarantined = errors.New("node database quarantined; manual recovery is required")

func sanitizeBadgerDir(dbPath string) error {
	entries, err := os.ReadDir(dbPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sst") {
			continue
		}
		zero, err := isAllZeroFile(filepath.Join(dbPath, e.Name()))
		if err != nil {
			return fmt.Errorf("inspect database file %q: %w", e.Name(), err)
		}
		if zero {
			qpath, err := quarantineBadgerDir(dbPath)
			if err != nil {
				return fmt.Errorf("corrupt SST %q detected and database quarantine failed: %w", e.Name(), err)
			}
			return fmt.Errorf("%w: %s (corrupt SST: %s)", ErrDatabaseQuarantined, qpath, e.Name())
		}
	}
	return nil
}

func quarantineBadgerDir(dbPath string) (string, error) {
	if _, err := os.Stat(dbPath); err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	qpath := fmt.Sprintf("%s.corrupted_%d", dbPath, time.Now().UnixNano())
	if err := os.Rename(dbPath, qpath); err != nil {
		return "", err
	}
	log.Printf("[recovery] DB quarantined to %s; node startup must stop for manual recovery", qpath)
	return qpath, nil
}

func isAllZeroFile(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	size := info.Size()
	if size == 0 || size > 10*1024*1024 {
		return false, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	buf := make([]byte, 4096)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			for i := 0; i < n; i++ {
				if buf[i] != 0 {
					return false, nil
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				return true, nil
			}
			return false, err
		}
	}
}
