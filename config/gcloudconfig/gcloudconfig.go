package gcloudconfig

import (
	"flag"

	"github.com/cshum/imagor"
	"go.uber.org/zap"
)

func WithGCloud(fs *flag.FlagSet, cb func() (*zap.Logger, bool)) imagor.Option {
	_ = "STUB: not implemented"
	return *new(imagor.Option)
}
