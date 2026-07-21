package vipsprocessor

import (
	"io"

	"github.com/cshum/imagor"
	"github.com/cshum/vipsgen/vips"
)

type FallbackFunc func(blob *imagor.Blob, options *vips.LoadOptions) (*vips.Image, error)

func bufferFallbackFunc(blob *imagor.Blob, options *vips.LoadOptions) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func estimateMaxBMPFileSize(maxResolution int64) int64 { _ = "STUB: not implemented"; return 0 }

func (v *Processor) loadImageFromBMP(r io.Reader) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) bmpFallbackFunc(blob *imagor.Blob, _ *vips.LoadOptions) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
