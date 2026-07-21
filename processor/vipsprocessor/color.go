package vipsprocessor

import (
	"image/color"

	"github.com/cshum/vipsgen/vips"
)

func normalizeSrgb(img *vips.Image) { _ = "STUB: not implemented"; return }

func newColorImage(width, height int, c []float64) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getColor(img *vips.Image, color string) []float64 { _ = "STUB: not implemented"; return nil }

func parseHexColor(s string) (c color.RGBA, ok bool) {
	_ = "STUB: not implemented"
	return *new(color.RGBA), false
}

func hexToByte(b byte) byte { _ = "STUB: not implemented"; return 0 }

func getColorRGBA(name string) (c []float64, ok bool) { _ = "STUB: not implemented"; return nil, false }

const colorImagePrefix = "color:"

func parseColorImage(image string) (c []float64, ok bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func isBlack(c []float64) bool { _ = "STUB: not implemented"; return false }

func isWhite(c []float64) bool { _ = "STUB: not implemented"; return false }
