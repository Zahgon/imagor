package httploader

import (
	"net"
	"net/http"
)

type Option func(h *HTTPLoader)

func WithTransport(transport http.RoundTripper) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithProxyTransport(proxyURLs, hosts string) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithInsecureSkipVerifyTransport(enabled bool) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithForwardHeaders(headers ...string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithOverrideResponseHeaders(headers ...string) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithForwardClientHeaders(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithOverrideHeader(name, value string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAllowedSources(hosts ...string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAllowedSourceRegexps(patterns ...string) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMaxAllowedSize(maxAllowedSize int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithUserAgent(userAgent string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithAccept(contentType string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithDefaultScheme(scheme string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithBaseURL(baseURL string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithBlockLoopbackNetworks(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithBlockLinkLocalNetworks(enabled bool) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithBlockPrivateNetworks(enabled bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithBlockNetworks(networks ...*net.IPNet) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}
