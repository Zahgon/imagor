package vipsprocessor

import (
	"context"

	"github.com/cshum/imagor"
	"github.com/cshum/vipsgen/vips"
)

var detectionPalette = []string{
	"ff3333",
	"33aaff",
	"aa33ff",
	"ffaa00",
	"33ff66",
	"ff33aa",
	"00cccc",
	"ffff33",
	"ff6600",
	"0066ff",
	"66ff00",
	"cc0066",
}

func paletteColorForName(name string) string { _ = "STUB: not implemented"; return "" }

func (v *Processor) drawDetectionsFilter(
	ctx context.Context, img *vips.Image, _ imagor.LoadFunc, _ ...string,
) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func applyEllipseMask(patch *vips.Image) error { _ = "STUB: not implemented"; return nil }

func parseRedactArgs(args []string) (mode string, strength int) {
	_ = "STUB: not implemented"
	return "", 0
}

func applyRedactRegion(img *vips.Image, left, top, rw, rh int, mode string, strength int, oval bool) error {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) doRedact(ctx context.Context, img *vips.Image, oval bool, args ...string) error {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) redactFilter(
	ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string,
) error {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) redactOvalFilter(
	ctx context.Context, img *vips.Image, _ imagor.LoadFunc, args ...string,
) error {
	_ = "STUB: not implemented"
	return nil
}
