package vipsprocessor

import (
	"github.com/cshum/vipsgen/vips"
)

func linearRGB(img *vips.Image, a, b []float64) error { _ = "STUB: not implemented"; return nil }

func isAnimated(img *vips.Image) bool { _ = "STUB: not implemented"; return false }

func decodeTextArg(s string) string { _ = "STUB: not implemented"; return "" }

func parseFontArg(s string) string { _ = "STUB: not implemented"; return "" }

func parseTextWidth(arg string, canvasWidth int) int { _ = "STUB: not implemented"; return 0 }

func getAngle(angle int) vips.Angle { _ = "STUB: not implemented"; return *new(vips.Angle) }
