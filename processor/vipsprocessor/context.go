package vipsprocessor

import (
	"context"
)

type contextResourceKey struct{}

type contextResource struct {
	cbs []func()
}

func (r *contextResource) Defer(cb func()) { _ = "STUB: not implemented"; return }

func (r *contextResource) Done() { _ = "STUB: not implemented"; return }

func contextDefer(ctx context.Context, cb func()) { _ = "STUB: not implemented"; return }

func contextDone(ctx context.Context) { _ = "STUB: not implemented"; return }

type contextRotateKey struct{}

type contextRotate struct {
	Rotate90 bool
}

func setRotate90(ctx context.Context) { _ = "STUB: not implemented"; return }

func isRotate90(ctx context.Context) bool { _ = "STUB: not implemented"; return false }

func withContext(ctx context.Context) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}
