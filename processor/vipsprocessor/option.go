package vipsprocessor

import (
	"time"

	"github.com/cshum/imagor"
	"go.uber.org/zap"
)

type Option func(v *Processor)

func WithFilter(name string, filter FilterFunc) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDetector(d imagor.Detector) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDetectors(ds ...imagor.Detector) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDetectorProbeSize(size int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDisableBlur(disabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDisableFilters(filters ...string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMozJPEG(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithStripMetadata(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithStripColorProfile(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAvifSpeed(avifSpeed int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithVectorDisableTargets(targets int64) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxFilterOps(num int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxAnimationFrames(num int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithConcurrency(num int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxCacheFiles(num int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxCacheSize(num int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxCacheMem(num int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLogger(logger *zap.Logger) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDebug(debug bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxWidth(width int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxHeight(height int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMaxResolution(res int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithForceBmpFallback() Option { _ = "STUB: not implemented"; return *new(Option) }

func WithUnlimited(unlimited bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCacheSize(size int64) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCacheMaxWidth(width int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCacheMaxHeight(height int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCacheFormat(format imagor.BlobType) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCacheTTL(ttl time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }
