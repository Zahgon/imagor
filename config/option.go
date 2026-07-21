package config

import (
	"flag"

	"github.com/cshum/imagor"
	"go.uber.org/zap"
)

type Option func(fs *flag.FlagSet, cb func() (logger *zap.Logger, isDebug bool)) imagor.Option

func applyOptions(
	fs *flag.FlagSet, cb func() (*zap.Logger, bool), options ...Option,
) (imagorOptions []imagor.Option, logger *zap.Logger, isDebug bool) {
	_ = "STUB: not implemented"
	return nil, nil, false
}
