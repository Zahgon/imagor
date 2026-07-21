package httploader

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"syscall"

	"github.com/cshum/imagor"
)

type AllowedSource struct {
	HostPattern string
	URLRegex    *regexp.Regexp
}

func NewRegexpAllowedSource(pattern string) (AllowedSource, error) {
	_ = "STUB: not implemented"
	return *new(AllowedSource), nil
}

func NewHostPatternAllowedSource(pattern string) AllowedSource {
	_ = "STUB: not implemented"
	return *new(AllowedSource)
}

func (s AllowedSource) Match(u *url.URL) bool { _ = "STUB: not implemented"; return false }

type HTTPLoader struct {
	Transport http.RoundTripper

	ForwardHeaders []string

	OverrideHeaders map[string]string

	OverrideResponseHeaders []string

	AllowedSources []AllowedSource

	Accept string

	MaxAllowedSize int

	DefaultScheme string

	UserAgent string

	BlockLoopbackNetworks bool

	BlockPrivateNetworks bool

	BlockLinkLocalNetworks bool

	BlockNetworks []*net.IPNet

	BaseURL *url.URL

	accepts []string
}

func New(options ...Option) *HTTPLoader { _ = "STUB: not implemented"; return nil }

func (h *HTTPLoader) parseAndValidateURL(image string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (h *HTTPLoader) Get(r *http.Request, image string) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *HTTPLoader) newRequest(r *http.Request, method, url string) (*http.Request, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *HTTPLoader) checkRedirect(r *http.Request, via []*http.Request) error {
	_ = "STUB: not implemented"
	return nil
}

var ErrUnauthorizedRequest = errors.New("unauthorized request")

func (h *HTTPLoader) DialControl(network string, address string, conn syscall.RawConn) error {
	_ = "STUB: not implemented"
	return nil
}

func (h *HTTPLoader) Stat(ctx context.Context, image string) (*imagor.Stat, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func containsPercentEncoding(s string) bool { _ = "STUB: not implemented"; return false }

func isHexDigit(c byte) bool { _ = "STUB: not implemented"; return false }
