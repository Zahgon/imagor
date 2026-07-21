package server

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type Service interface {
	http.Handler

	Startup(ctx context.Context) error

	Shutdown(ctx context.Context) error
}

type Metrics interface {
	Handle(next http.Handler) http.Handler

	Startup(ctx context.Context) error

	Shutdown(ctx context.Context) error
}

type Server struct {
	http.Server
	App             Service
	Address         string
	Port            int
	CertFile        string
	KeyFile         string
	PathPrefix      string
	SentryDsn       string
	StartupTimeout  time.Duration
	ShutdownTimeout time.Duration
	Logger          *zap.Logger
	Debug           bool
	Metrics         Metrics
}

func New(app Service, options ...Option) *Server { _ = "STUB: not implemented"; return nil }

func (s *Server) Run() { _ = "STUB: not implemented"; return }

func (s *Server) RunContext(ctx context.Context) { _ = "STUB: not implemented"; return }

func isNil(c any) bool { _ = "STUB: not implemented"; return false }

func (s *Server) startup(ctx context.Context) { _ = "STUB: not implemented"; return }

func (s *Server) shutdown(ctx context.Context) { _ = "STUB: not implemented"; return }

func (s *Server) listenAndServe() error { _ = "STUB: not implemented"; return nil }
