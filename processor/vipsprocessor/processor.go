package vipsprocessor

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/cshum/imagor"
	"github.com/cshum/vipsgen/vips"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
)

type FilterFunc func(ctx context.Context, img *vips.Image, load imagor.LoadFunc, args ...string) (err error)

type FilterMap map[string]FilterFunc

var processorLock sync.RWMutex
var processorCount int

type Processor struct {
	Filters              FilterMap
	FallbackFunc         FallbackFunc
	Detectors            []imagor.Detector
	DetectorProbeSize    int
	DisableBlur          bool
	DisableFilters       []string
	MaxFilterOps         int
	Logger               *zap.Logger
	Concurrency          int
	MaxCacheFiles        int
	MaxCacheMem          int
	MaxCacheSize         int
	MaxWidth             int
	MaxHeight            int
	MaxResolution        int
	MaxAnimationFrames   int
	MozJPEG              bool
	StripColorProfile    bool
	StripMetadata        bool
	AvifSpeed            int
	VectorDisableTargets int64
	Unlimited            bool
	Debug                bool

	CacheSize      int64
	CacheMaxWidth  int
	CacheMaxHeight int
	CacheTTL       time.Duration
	CacheFormat    imagor.BlobType

	disableFilters map[string]bool
	cache          *imageCache
	cacheSF        singleflight.Group
	hasDcrawload   bool
}

func NewProcessor(options ...Option) *Processor { _ = "STUB: not implemented"; return nil }

func (v *Processor) Startup(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (v *Processor) AddDetector(d imagor.Detector) { _ = "STUB: not implemented"; return }

func (v *Processor) Shutdown(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (v *Processor) newSourceReaderFromBlob(blob *imagor.Blob) (io.ReadCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser), nil
}

func (v *Processor) newSourceFromBlob(ctx context.Context, blob *imagor.Blob) (*vips.Source, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) newImageFromBlob(
	ctx context.Context, blob *imagor.Blob, options *vips.LoadOptions,
) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) dcrawloadFromBlob(ctx context.Context, blob *imagor.Blob) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) newThumbnailFromBlob(
	ctx context.Context, blob *imagor.Blob,
	width, height int, crop vips.Interesting, size vips.Size, options *vips.LoadOptions,
) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func unlimitedSupportedByLoader(blob *imagor.Blob) bool { _ = "STUB: not implemented"; return false }

func (v *Processor) NewThumbnail(
	ctx context.Context, blob *imagor.Blob, width, height int, crop vips.Interesting,
	size vips.Size, n, page int, dpi int,
) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) newThumbnailFallback(
	ctx context.Context, blob *imagor.Blob, width, height int, crop vips.Interesting, size vips.Size, options *vips.LoadOptions,
) (img *vips.Image, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) NewImage(ctx context.Context, blob *imagor.Blob, n, page int, dpi int) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) Thumbnail(
	img *vips.Image, width, height int, crop vips.Interesting, size vips.Size,
) error {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) FocalThumbnail(img *vips.Image, w, h int, imgAspect, fx, fy float64) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) animatedThumbnailWithCrop(
	img *vips.Image, w, h int, crop vips.Interesting, size vips.Size,
) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) CheckResolution(img *vips.Image, err error) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func isMultiPage(blob *imagor.Blob, n, page int) bool { _ = "STUB: not implemented"; return false }

func applyMultiPageOptions(params *vips.LoadOptions, n, page int) {
	_ = "STUB: not implemented"
	return
}

func recalculateImage(img *vips.Image, n, page int) (int, int) {
	_ = "STUB: not implemented"
	return 0, 0
}

func WrapErr(err error) error { _ = "STUB: not implemented"; return nil }
