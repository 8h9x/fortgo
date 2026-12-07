package auth

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/8h9x/fortgo/request"
)

type Transport struct {
	Base     http.RoundTripper
	Source   TokenSource
	Headers  http.Header
	HeaderMu *sync.RWMutex
}

func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}

	r = r.Clone(r.Context())

	if t.Headers != nil {
		if t.HeaderMu != nil {
			t.HeaderMu.RLock()
		}
		for k, vs := range t.Headers {
			if len(r.Header.Values(k)) == 0 {
				for _, v := range vs {
					r.Header.Add(k, v)
				}
			}
		}
		if t.HeaderMu != nil {
			t.HeaderMu.RUnlock()
		}
	}

	if r.Header.Get("Authorization") == "" && !request.IsNoAuth(r.Context()) && t.Source != nil {
		tok, err := t.Source.Token(r.Context())
		if err != nil {
			return nil, err
		}
		r.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tok.AccessToken))
	}

	return base.RoundTrip(r)
}

func NewHTTPClient(src TokenSource) *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &Transport{
			Base:   http.DefaultTransport,
			Source: src,
		},
	}
}

func WrapHTTPClient(base *http.Client, src TokenSource, headers http.Header, headerMu *sync.RWMutex) *http.Client {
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

	c.Transport = &Transport{
		Base:     baseRT,
		Source:   src,
		Headers:  headers,
		HeaderMu: headerMu,
	}
	return &c
}
