package vipsconfig

import (
	"flag"

	"github.com/cshum/imagor"
	"go.uber.org/zap"
)

func WithVips(fs *flag.FlagSet, cb func() (*zap.Logger, bool)) imagor.Option {
	_ = "STUB: not implemented"
	return *new(imagor.Option)
}

func parseCacheFormat(s string) imagor.BlobType {
	_ = "STUB: not implemented"
	return *new(imagor.BlobType)
}
