package server

import (
	"log"
	"net/http"

	"go.uber.org/zap"
)

type errResp struct {
	Message string `json:"message,omitempty"`
	Code    int    `json:"status,omitempty"`
}

func handleOk(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func isNoopRequest(r *http.Request) bool { _ = "STUB: not implemented"; return false }

func (s *Server) panicHandler(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

func noopHandler(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

func stripQueryStringHandler(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

func writeJSON(w http.ResponseWriter, r *http.Request, v interface{}) {
	_ = "STUB: not implemented"
	return
}

type statusRecorder struct {
	http.ResponseWriter
	Status int
}

func (r *statusRecorder) WriteHeader(status int) { _ = "STUB: not implemented"; return }

func (s *Server) accessLogHandler(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

type serverErrorLogWriter struct {
	Logger *zap.Logger
}

func (s *serverErrorLogWriter) Write(p []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func newServerErrorLog(logger *zap.Logger) *log.Logger { _ = "STUB: not implemented"; return nil }
