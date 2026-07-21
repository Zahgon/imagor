package imagor

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/cshum/imagor/imagorpath"
	"go.uber.org/zap"
	"golang.org/x/sync/semaphore"
	"golang.org/x/sync/singleflight"
)

const Version = "1.9.2"

type Loader interface {
	Get(r *http.Request, key string) (*Blob, error)
}

type Storage interface {
	Get(r *http.Request, key string) (*Blob, error)

	Stat(ctx context.Context, key string) (*Stat, error)

	Put(ctx context.Context, key string, blob *Blob) error

	Delete(ctx context.Context, key string) error
}

type Stater interface {
	Stat(ctx context.Context, key string) (*Stat, error)
}

type Cacher interface {
	LoadFromCache(key string, w, h int) (*Blob, bool)
}

type LoadFunc func(string) (*Blob, error)

type Processor interface {
	Startup(ctx context.Context) error

	Process(ctx context.Context, blob *Blob, params imagorpath.Params, load LoadFunc) (*Blob, error)

	Shutdown(ctx context.Context) error
}

type Imagor struct {
	Unsafe                 bool
	Signer                 imagorpath.Signer
	GetSigner              func(*http.Request) imagorpath.Signer
	GetResultKey           func(*http.Request, imagorpath.Params) string
	StoragePathStyle       imagorpath.StorageHasher
	ResultStoragePathStyle imagorpath.ResultStorageHasher
	BasePathRedirect       string
	Loaders                []Loader
	Storages               []Storage
	ResultStorages         []Storage
	Processors             []Processor
	RequestTimeout         time.Duration
	LoadTimeout            time.Duration
	SaveTimeout            time.Duration
	ProcessTimeout         time.Duration
	CacheHeaderTTL         time.Duration
	CacheHeaderSWR         time.Duration
	ProcessConcurrency     int64
	ProcessQueueSize       int64
	AutoWebP               bool
	AutoAVIF               bool
	AutoJPEG               bool
	ModifiedTimeCheck      bool
	DisableErrorBody       bool
	DisableParamsEndpoint  bool
	EnablePostRequests     bool
	ResponseRawOnError     bool
	BaseParams             string
	Logger                 *zap.Logger
	Debug                  bool

	g          singleflight.Group
	sema       *semaphore.Weighted
	queueSema  *semaphore.Weighted
	baseParams imagorpath.Params
}

func New(options ...Option) *Imagor { _ = "STUB: not implemented"; return nil }

func (app *Imagor) Startup(ctx context.Context) (err error) { _ = "STUB: not implemented"; return nil }

func (app *Imagor) Shutdown(ctx context.Context) (err error) { _ = "STUB: not implemented"; return nil }

func (app *Imagor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (app *Imagor) Serve(ctx context.Context, p imagorpath.Params) (*Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (app *Imagor) ServeBlob(
	ctx context.Context, blob *Blob, p imagorpath.Params,
) (*Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (app *Imagor) Do(r *http.Request, p imagorpath.Params) (blob *Blob, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (app *Imagor) handlePostRequest(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (app *Imagor) requestWithLoadContext(r *http.Request) *http.Request {
	_ = "STUB: not implemented"
	return nil
}

func (app *Imagor) loadResult(r *http.Request, resultKey, imageKey string) *Blob {
	_ = "STUB: not implemented"
	return nil
}

func fromStorages(
	r *http.Request, storages []Storage, key string,
) (blob *Blob, origin Storage, err error) {
	_ = "STUB: not implemented"
	return nil, *new(Storage), nil
}

func (app *Imagor) loadStorage(r *http.Request, key string) (blob *Blob, shouldSave bool, err error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (app *Imagor) fromStoragesAndLoaders(
	r *http.Request, storages []Storage, loaders []Loader, image string,
) (blob *Blob, origin Storage, err error) {
	_ = "STUB: not implemented"
	return nil, *new(Storage), nil
}

func (app *Imagor) storageStat(ctx context.Context, key string) (stat *Stat, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (app *Imagor) loaderStat(ctx context.Context, key string) (stat *Stat, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (app *Imagor) saveWithErrorHandling(ctx context.Context, storages []Storage, key string, blob *Blob) {
	_ = "STUB: not implemented"
	return
}

func (app *Imagor) del(ctx context.Context, storages []Storage, key string) {
	_ = "STUB: not implemented"
	return
}

type suppressKey struct {
	Key string
}

func blobNoop(*Blob, error) { _ = "STUB: not implemented"; return }

func (app *Imagor) suppress(
	ctx context.Context,
	key string, fn func(ctx context.Context, cb func(*Blob, error)) (*Blob, error),
) (blob *Blob, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (app *Imagor) setResponseHeaders(w http.ResponseWriter, r *http.Request, blob *Blob, p imagorpath.Params) {
	_ = "STUB: not implemented"
	return
}

func (app *Imagor) handleErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	_ = "STUB: not implemented"
	return
}

func (app *Imagor) debugLog() { _ = "STUB: not implemented"; return }

func checkStatNotModified(w http.ResponseWriter, r *http.Request, stat *Stat) bool {
	_ = "STUB: not implemented"
	return false
}

func getTtl(p imagorpath.Params, defaultTtl time.Duration) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

func setCacheHeaders(w http.ResponseWriter, r *http.Request, ttl, swr time.Duration) {
	_ = "STUB: not implemented"
	return
}

func getCacheControl(isPrivate bool, ttl, swr time.Duration) string {
	_ = "STUB: not implemented"
	return ""
}

func writeJSON(w http.ResponseWriter, r *http.Request, v interface{}) {
	_ = "STUB: not implemented"
	return
}

func writeJSONIndent(w http.ResponseWriter, r *http.Request, v interface{}) {
	_ = "STUB: not implemented"
	return
}

func writeBody(w http.ResponseWriter, r *http.Request, reader io.ReadCloser, size int64) {
	_ = "STUB: not implemented"
	return
}

func getContentDisposition(p imagorpath.Params, blob *Blob) string {
	_ = "STUB: not implemented"
	return ""
}

func isColorImage(image string) bool { _ = "STUB: not implemented"; return false }

func getType(v interface{}) string { _ = "STUB: not implemented"; return "" }
