package prometheusmetrics

import (
	"context"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
)

const DefaultNamespace = "imagor"

var httpRequestDuration *prometheus.HistogramVec

type PrometheusMetrics struct {
	http.Server

	Path      string
	Namespace string
	Logger    *zap.Logger
}

func New(options ...Option) *PrometheusMetrics { _ = "STUB: not implemented"; return nil }

func (s *PrometheusMetrics) prepareMetrics() { _ = "STUB: not implemented"; return }

func (s *PrometheusMetrics) Startup(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (s *PrometheusMetrics) Handle(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

type Option func(s *PrometheusMetrics)

func WithAddr(addr string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithPath(path string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithNamespace(namespace string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithLogger(logger *zap.Logger) Option { _ = "STUB: not implemented"; return *new(Option) }
