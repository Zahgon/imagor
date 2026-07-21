package gcloudstorage

import (
	"context"
	"net/http"
	"time"

	"cloud.google.com/go/storage"
	"github.com/cshum/imagor"
	"github.com/cshum/imagor/imagorpath"
)

type GCloudStorage struct {
	BaseDir    string
	PathPrefix string
	ACL        string
	SafeChars  string
	Expiration time.Duration
	client     *storage.Client
	Bucket     string

	safeChars imagorpath.SafeChars
}

func New(client *storage.Client, bucket string, options ...Option) *GCloudStorage {
	_ = "STUB: not implemented"
	return nil
}

func (s *GCloudStorage) resolve(image string) (bucket, key string, ok bool) {
	_ = "STUB: not implemented"
	return "", "", false
}

func (s *GCloudStorage) pathFromNormalized(image string) (string, bool) {
	_ = "STUB: not implemented"
	return "", false
}

func (s *GCloudStorage) Get(r *http.Request, image string) (imageData *imagor.Blob, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *GCloudStorage) Put(ctx context.Context, image string, blob *imagor.Blob) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (s *GCloudStorage) Delete(ctx context.Context, image string) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *GCloudStorage) Path(image string) (string, bool) {
	_ = "STUB: not implemented"
	return "", false
}

func (s *GCloudStorage) Stat(ctx context.Context, image string) (stat *imagor.Stat, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}
