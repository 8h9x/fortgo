package request

import (
	"io"
	"net/url"
)

type Option func(*requestConfig) error

type requestConfig struct {
	body    io.Reader
	headers map[string]string
	query   url.Values
	noAuth  bool
}

type noAuthContextKey struct{}
