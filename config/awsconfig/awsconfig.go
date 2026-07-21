package awsconfig

import (
	"flag"
	"net/http"

	"github.com/cshum/imagor"
	"go.uber.org/zap"
)

func WithAWS(fs *flag.FlagSet, cb func() (*zap.Logger, bool)) imagor.Option {
	_ = "STUB: not implemented"
	return *new(imagor.Option)
}

func createHTTPClient(maxIdleConnsPerHost int) *http.Client { _ = "STUB: not implemented"; return nil }
