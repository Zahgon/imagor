package seekstream

import (
	"io"
	"sync"
)

const asyncChunkSize = 32 << 10

type AsyncReadSeeker struct {
	source   io.ReadCloser
	expected int64
	pos      int64

	mu         sync.Mutex
	cond       *sync.Cond
	chunkStart []int64
	chunks     [][]byte
	bytesRead  int64
	finished   bool
	closed     bool
	sourceDone bool
	readErr    error
}

func NewAsync(source io.ReadCloser, expected int64) *AsyncReadSeeker {
	_ = "STUB: not implemented"
	return nil
}

func (s *AsyncReadSeeker) fill() { _ = "STUB: not implemented"; return }

func (s *AsyncReadSeeker) detachSourceLocked() io.ReadCloser {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser)
}

func (s *AsyncReadSeeker) copyLocked(dst []byte, off int64) int {
	_ = "STUB: not implemented"
	return 0
}

func (s *AsyncReadSeeker) Read(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (s *AsyncReadSeeker) Seek(offset int64, whence int) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (s *AsyncReadSeeker) Close() error { _ = "STUB: not implemented"; return nil }

func (s *AsyncReadSeeker) Len() int { _ = "STUB: not implemented"; return 0 }

func (s *AsyncReadSeeker) Size() int64 { _ = "STUB: not implemented"; return 0 }
