package s3storage

import (
	"context"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/cshum/imagor"
	"github.com/cshum/imagor/imagorpath"
)

type S3Storage struct {
	Client *s3.Client
	Bucket string

	BaseDir        string
	PathPrefix     string
	ACL            string
	Tagging        string
	SafeChars      string
	StorageClass   string
	Expiration     time.Duration
	Endpoint       string
	ForcePathStyle bool

	safeChars imagorpath.SafeChars
}

func New(cfg aws.Config, bucket string, options ...Option) *S3Storage {
	_ = "STUB: not implemented"
	return nil
}

func (s *S3Storage) resolve(image string) (bucket, key string, ok bool) {
	_ = "STUB: not implemented"
	return "", "", false
}

func (s *S3Storage) pathFromNormalized(image string) (string, bool) {
	_ = "STUB: not implemented"
	return "", false
}

func (s *S3Storage) Path(image string) (string, bool) { _ = "STUB: not implemented"; return "", false }

func (s *S3Storage) Get(r *http.Request, image string) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *S3Storage) Put(ctx context.Context, image string, blob *imagor.Blob) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *S3Storage) Delete(ctx context.Context, image string) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *S3Storage) Stat(ctx context.Context, image string) (stat *imagor.Stat, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func isNotFoundError(err error) bool { _ = "STUB: not implemented"; return false }
