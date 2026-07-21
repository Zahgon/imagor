package imagor

import (
	"context"
	"sync"
	"time"
)

type contextKey struct {
	Type int8
}

var imagorContextKey = contextKey{1}
var detachContextKey = contextKey{2}

type imagorContextRef struct {
	funcs []func()
	l     sync.Mutex

	Blob *Blob
}

func (r *imagorContextRef) Defer(fn func()) { _ = "STUB: not implemented"; return }

func (r *imagorContextRef) Done() { _ = "STUB: not implemented"; return }

func withContext(ctx context.Context) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func mustContextRef(ctx context.Context) *imagorContextRef { _ = "STUB: not implemented"; return nil }

func contextDefer(ctx context.Context, fn func()) { _ = "STUB: not implemented"; return }

type detachedContext struct {
	ctx context.Context
}

func (detachedContext) Deadline() (time.Time, bool) {
	_ = "STUB: not implemented"
	return *new(time.Time), false
}

func (detachedContext) Done() <-chan struct{} { _ = "STUB: not implemented"; return nil }

func (detachedContext) Err() error { _ = "STUB: not implemented"; return nil }

func (d detachedContext) Value(key any) any { _ = "STUB: not implemented"; return *new(any) }

func detachContext(ctx context.Context) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func isDetached(ctx context.Context) bool { _ = "STUB: not implemented"; return false }
