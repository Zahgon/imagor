package imagor

import (
	"net/http"
	"time"

	"github.com/cshum/imagor/imagorpath"
	"go.uber.org/zap"
)

type Option func(app *Imagor)

func WithOptions(options ...Option) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLogger(logger *zap.Logger) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLoaders(loaders ...Loader) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithStorages(savers ...Storage) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithResultStorages(savers ...Storage) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithProcessors(processors ...Processor) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithRequestTimeout(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithCacheHeaderTTL(ttl time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCacheHeaderSWR(swr time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCacheHeaderNoCache(nocache bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLoadTimeout(timeout time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithSaveTimeout(timeout time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithProcessTimeout(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithProcessConcurrency(concurrency int64) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithProcessQueueSize(size int64) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithUnsafe(unsafe bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAutoWebP(enable bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAutoAVIF(enable bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAutoJPEG(enable bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithBasePathRedirect(url string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithBaseParams(params string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithModifiedTimeCheck(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDisableErrorBody(disabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDisableParamsEndpoint(disabled bool) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDebug(debug bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithResultStoragePathStyle(hasher imagorpath.ResultStorageHasher) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithStoragePathStyle(hasher imagorpath.StorageHasher) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithSigner(signer imagorpath.Signer) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithGetSigner(fn func(*http.Request) imagorpath.Signer) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithGetResultKey(fn func(*http.Request, imagorpath.Params) string) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithEnablePostRequests(enable bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithResponseRawOnError(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDetector(d Detector) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDetectors(ds ...Detector) Option { _ = "STUB: not implemented"; return *new(Option) }
