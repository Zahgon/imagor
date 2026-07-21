package httploader

import (
	"net/http"
	"net/url"
)

func randomProxyFunc(proxyURLs, hosts string) func(*http.Request) (*url.URL, error) {
	_ = "STUB: not implemented"
	return nil
}

func isURLAllowed(u *url.URL, allowedSources []AllowedSource) bool {
	_ = "STUB: not implemented"
	return false
}

func parseContentType(contentType string) string { _ = "STUB: not implemented"; return "" }

func validateContentType(contentType string, accepts []string) bool {
	_ = "STUB: not implemented"
	return false
}
