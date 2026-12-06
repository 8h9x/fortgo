package fortgo

import (
	"net/http"
	"sync"
	"time"
)

func NewHTTPClient(src TokenSource) *http.Client {
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &authenticatedTransport{src: src, base: http.DefaultTransport},
	}
}

func wrapHTTPClient(base *http.Client, src TokenSource, headers http.Header, headerMu *sync.RWMutex) *http.Client {
	var c http.Client
	if base != nil {
		c = *base
	} else {
		c = http.Client{Timeout: 30 * time.Second}
	}

	baseRT := c.Transport
	if baseRT == nil {
		baseRT = http.DefaultTransport
	}

	c.Transport = &authenticatedTransport{
		base:     baseRT,
		src:      src,
		headers:  headers,
		headerMu: headerMu,
	}
	return &c
}
