package vipsprocessor

import (
	"github.com/cshum/imagor"
	"github.com/dgraph-io/ristretto/v2"
)

type imageCache = ristretto.Cache[string, *imagor.Blob]

func newImageCache(maxCost int64) (*imageCache, error) { _ = "STUB: not implemented"; return nil, nil }

type loadOrCacheResult struct {
	memBlob  *imagor.Blob
	origBlob *imagor.Blob
}

func (v *Processor) LoadFromCache(key string, w, h int) (*imagor.Blob, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (v *Processor) loadOrCache(
	blob *imagor.Blob, imagePath string, n int, load imagor.LoadFunc,
) (*imagor.Blob, *imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}
