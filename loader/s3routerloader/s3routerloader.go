package s3routerloader

import (
	"net/http"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/cshum/imagor"
	"github.com/cshum/imagor/storage/s3storage"
)

type S3RouterLoader struct {
	router         BucketRouter
	baseCfg        aws.Config
	storageFactory S3StorageFactory
	loaders        map[string]*s3storage.S3Storage
	fallbacks      []*s3storage.S3Storage
	dynamicLoaders sync.Map
}

type S3StorageFactory func(cfg aws.Config, bucket string, extraOpts ...s3storage.Option) *s3storage.S3Storage

func New(
	baseCfg aws.Config,
	router BucketRouter,
	storageFactory S3StorageFactory,
) *S3RouterLoader {
	_ = "STUB: not implemented"
	return nil
}

func createAWSConfig(baseCfg aws.Config, bucketCfg *BucketConfig) aws.Config {
	_ = "STUB: not implemented"
	return *new(aws.Config)
}

func (l *S3RouterLoader) getOrCreateDynamicLoader(bucket string) *s3storage.S3Storage {
	_ = "STUB: not implemented"
	return nil
}

func (l *S3RouterLoader) Get(r *http.Request, image string) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
