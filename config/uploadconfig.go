package config

import (
	"flag"

	"github.com/cshum/imagor"
	"go.uber.org/zap"
)

func withUploadLoader(fs *flag.FlagSet, cb func() (*zap.Logger, bool)) imagor.Option {
	_ = "STUB: not implemented"
	return *new(imagor.Option)
}
