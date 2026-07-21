package server

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

type Option func(s *Server)

func WithAddr(addr string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAddress(address string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithPort(port int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLogger(logger *zap.Logger) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMiddleware(middleware func(http.Handler) http.Handler) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithPathPrefix(prefix string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithCORS(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDebug(debug bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithSentry(dsn string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithStartupTimeout(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithShutdownTimeout(timeout time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithStripQueryString(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAccessLog(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMetrics(metrics Metrics) Option { _ = "STUB: not implemented"; return *new(Option) }
