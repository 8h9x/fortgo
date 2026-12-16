package request

import (
	"io"
	"net/http"
	"net/url"
)

// Option configures a request.
type Option func(*requestConfig) error

type requestConfig struct {
	body   io.Reader
	header http.Header
	query  url.Values
	noAuth bool
}

type noAuthContextKey struct{}
