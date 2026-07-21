package vipsprocessor

import (
	"context"

	"github.com/cshum/vipsgen/vips"

	"github.com/cshum/imagor"
)

func roundCorner(ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) padding(ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) error {
	_ = "STUB: not implemented"
	return nil
}

func backgroundColor(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func rotate(ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func proportion(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func grayscale(_ context.Context, img *vips.Image, _ imagor.LoadFunc, _ ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func brightness(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func contrast(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func hue(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func saturation(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func rgb(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func modulate(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func blur(ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func pixelateImage(img *vips.Image, blockSize int) error { _ = "STUB: not implemented"; return nil }

func pixelate(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func sharpen(ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func stripIcc(_ context.Context, img *vips.Image, _ imagor.LoadFunc, _ ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func toColorspace(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func stripExif(_ context.Context, img *vips.Image, _ imagor.LoadFunc, _ ...string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func trim(ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) error {
	_ = "STUB: not implemented"
	return nil
}

func crop(_ context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string) error {
	_ = "STUB: not implemented"
	return nil
}

func avgColorRGB(img *vips.Image) ([]float64, error) { _ = "STUB: not implemented"; return nil, nil }

func avgColor(_ context.Context, img *vips.Image) (*AvgColor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func blurHash(_ context.Context, img *vips.Image, xComponents, yComponents int) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func thumbHash(_ context.Context, img *vips.Image) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
