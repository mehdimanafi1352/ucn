package p2p

import (
	"bytes"
	"io"
	"testing"
)

type chunkWriter struct {
	buf []byte
	max int
}

func (w *chunkWriter) Write(p []byte) (int, error) {
	if w.max <= 0 {
		return 0, nil
	}
	n := len(p)
	if n > w.max {
		n = w.max
	}
	w.buf = append(w.buf, p[:n]...)
	return n, nil
}

func TestWriteFullCompletesShortWrites(t *testing.T) {
	want := []byte("complete framed p2p message")
	w := &chunkWriter{max: 3}
	if err := writeFull(w, want); err != nil {
		t.Fatalf("writeFull returned error: %v", err)
	}
	if !bytes.Equal(w.buf, want) {
		t.Fatalf("written bytes %q, want %q", w.buf, want)
	}
}

func TestWriteFullRejectsNoProgress(t *testing.T) {
	w := &chunkWriter{}
	if err := writeFull(w, []byte("x")); err != io.ErrShortWrite {
		t.Fatalf("got %v, want io.ErrShortWrite", err)
	}
}
