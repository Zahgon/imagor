package config

import (
	"flag"

	"github.com/cshum/imagor"
	"github.com/cshum/imagor/server"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var baseConfig = []Option{
	withFileSystem,
	withUploadLoader,
	withHTTPLoader,
}

func NewImagor(
	fs *flag.FlagSet, cb func() (*zap.Logger, bool), funcs ...Option,
) *imagor.Imagor {
	_ = "STUB: not implemented"
	return nil
}

func CreateServer(args []string, funcs ...Option) (srv *server.Server) {
	_ = "STUB: not implemented"
	return nil
}

func newECSLogger(debug bool, w zapcore.WriteSyncer) *zap.Logger {
	_ = "STUB: not implemented"
	return nil
}
