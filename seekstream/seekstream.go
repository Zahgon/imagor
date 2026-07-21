package seekstream

import (
	"io"
)

type SeekStream struct {
	source io.ReadCloser
	buffer Buffer
	size   int64
	curr   int64
	loaded bool
}

func New(source io.ReadCloser, buffer Buffer) *SeekStream { _ = "STUB: not implemented"; return nil }

func (s *SeekStream) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (s *SeekStream) Seek(offset int64, whence int) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (s *SeekStream) Close() (err error) { _ = "STUB: not implemented"; return nil }

func (s *SeekStream) Len() int { _ = "STUB: not implemented"; return 0 }

func (s *SeekStream) Size() int64 { _ = "STUB: not implemented"; return 0 }
