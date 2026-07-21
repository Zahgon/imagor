package vipsprocessor

import (
	"context"

	"github.com/cshum/imagor"
	"github.com/cshum/vipsgen/vips"
)

func (v *Processor) image(ctx context.Context, img *vips.Image, load imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) watermark(ctx context.Context, img *vips.Image, load imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) fill(ctx context.Context, img *vips.Image, w, h int, pLeft, pTop, pRight, pBottom int, colour string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func label(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func text(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}
