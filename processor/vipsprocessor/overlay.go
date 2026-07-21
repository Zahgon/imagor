package vipsprocessor

import (
	"context"
	"regexp"

	"github.com/cshum/imagor"
	"github.com/cshum/imagor/imagorpath"
	"github.com/cshum/vipsgen/vips"
)

func (v *Processor) loadOverlayImage(
	ctx context.Context, load imagor.LoadFunc,
	url string, w, h, n int, size vips.Size,
) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) loadFilterImage(
	ctx context.Context, blob *imagor.Blob, params imagorpath.Params, load imagor.LoadFunc,
	url string,
) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var fullDimRegex = regexp.MustCompile(`^(-?)(?:full|f)(-\d+)?$`)

var dimSegmentRegex = regexp.MustCompile(`^(-?(?:(?:full|f)(?:-\d+)?|\d*))x(-?(?:(?:full|f)(?:-\d+)?|\d*))$`)

func resolveFullDim(token string, parentDim int) string { _ = "STUB: not implemented"; return "" }

func resolveFullDimensions(imagorPath string, parentW, parentH int) string {
	_ = "STUB: not implemented"
	return ""
}

var blendModeMap = map[string]vips.BlendMode{
	"normal":      vips.BlendModeOver,
	"multiply":    vips.BlendModeMultiply,
	"color-burn":  vips.BlendModeColourBurn,
	"darken":      vips.BlendModeDarken,
	"screen":      vips.BlendModeScreen,
	"color-dodge": vips.BlendModeColourDodge,
	"lighten":     vips.BlendModeLighten,
	"add":         vips.BlendModeAdd,
	"overlay":     vips.BlendModeOverlay,
	"soft-light":  vips.BlendModeSoftLight,
	"hard-light":  vips.BlendModeHardLight,
	"difference":  vips.BlendModeDifference,
	"exclusion":   vips.BlendModeExclusion,
	"mask":        vips.BlendModeDestIn,
	"mask-out":    vips.BlendModeDestOut,
}

func parseOverlayPosition(arg string, canvasSize, overlaySize int, hAlign, vAlign string) (pos int, repeat int) {
	_ = "STUB: not implemented"
	return 0, 0
}

func ensureCompositeSRGB(img *vips.Image) error { _ = "STUB: not implemented"; return nil }

func compositeOverlay(img *vips.Image, overlay *vips.Image, xArg, yArg string, alpha float64, blendMode vips.BlendMode) error {
	_ = "STUB: not implemented"
	return nil
}

func getBlendMode(mode string) vips.BlendMode {
	_ = "STUB: not implemented"
	return *new(vips.BlendMode)
}
