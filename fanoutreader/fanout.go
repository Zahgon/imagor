package fanoutreader

import (
	"io"
	"sync"
)

type Fanout struct {
	source   io.ReadCloser
	size     int
	current  int
	buf      []byte
	err      error
	lock     sync.RWMutex
	once     sync.Once
	readers  []*reader
	released bool
}

type reader struct {
	fanout       *Fanout
	channel      chan []byte
	closeChannel chan struct{}
	buf          []byte
	current      int
	readerClosed bool
}

func New(source io.ReadCloser, size int) *Fanout { _ = "STUB: not implemented"; return nil }

func (f *Fanout) do() { _ = "STUB: not implemented"; return }

func (f *Fanout) readAll() { _ = "STUB: not implemented"; return }

func (f *Fanout) NewReader() io.ReadCloser { _ = "STUB: not implemented"; return *new(io.ReadCloser) }

func (r *reader) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *reader) close(closeReader bool) (e error) { _ = "STUB: not implemented"; return nil }

func (r *reader) Close() error { _ = "STUB: not implemented"; return nil }

func (f *Fanout) Release() error { _ = "STUB: not implemented"; return nil }
