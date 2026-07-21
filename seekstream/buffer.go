package seekstream

import (
	"io"
	"os"
)

type Buffer interface {
	io.ReadWriteSeeker
	Clear()
}

type TempFileBuffer struct {
	*os.File
}

func (b *TempFileBuffer) Clear() { _ = "STUB: not implemented"; return }

func NewTempFileBuffer(dir, pattern string) (*TempFileBuffer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type MemoryBuffer struct {
	buf []byte
	i   int64
	s   int64
}

func NewMemoryBuffer(size int64) *MemoryBuffer { _ = "STUB: not implemented"; return nil }

func (r *MemoryBuffer) Read(b []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *MemoryBuffer) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *MemoryBuffer) Seek(offset int64, whence int) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (r *MemoryBuffer) Clear() { _ = "STUB: not implemented"; return }
