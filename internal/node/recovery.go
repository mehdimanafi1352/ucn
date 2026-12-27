package node

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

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
			continue
		}
		if zero {
			log.Printf("[recovery] corrupt SST detected: %s - quarantining DB", e.Name())
			return quarantineBadgerDir(dbPath)
		}
	}
	return nil
}

func quarantineBadgerDir(dbPath string) error {
	if _, err := os.Stat(dbPath); err != nil {
		return nil
	}
	qpath := fmt.Sprintf("%s.corrupted_%d", dbPath, time.Now().Unix())
	if err := os.Rename(dbPath, qpath); err != nil {
		return err
	}
	log.Printf("[recovery] DB quarantined to %s - starting fresh", qpath)
	return nil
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
