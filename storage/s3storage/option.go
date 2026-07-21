package s3storage

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Option func(h *S3Storage)

func WithBaseDir(baseDir string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithPathPrefix(prefix string) Option { _ = "STUB: not implemented"; return *new(Option) }

var aclValuesMap = (func() map[string]bool {
	m := map[string]bool{}
	for _, acl := range types.ObjectCannedACL("").Values() {
		m[string(acl)] = true
	}
	return m
})()

func WithACL(acl string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithTagging(tagging string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithSafeChars(chars string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithExpiration(exp time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithStorageClass(storageClass string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithEndpoint(endpoint string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithForcePathStyle(forcePathStyle bool) Option { _ = "STUB: not implemented"; return *new(Option) }
