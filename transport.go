package fortgo

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/8h9x/fortgo/request"
)

type authenticatedTransport struct {
	base     http.RoundTripper
	src      TokenSource
	headers  http.Header
	headerMu *sync.RWMutex
}

func (t *authenticatedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}

	r = r.Clone(r.Context()) // copy before applying so original req object doesnt get modified

	if t.headers != nil {
		if t.headerMu != nil {
			t.headerMu.RLock()
		}
		for k, vs := range t.headers {
			if len(r.Header.Values(k)) == 0 {
				for _, v := range vs {
					r.Header.Add(k, v)
				}
			}
		}
		if t.headerMu != nil {
			t.headerMu.RUnlock()
		}
	}

	if r.Header.Get("Authorization") == "" && !request.IsNoAuth(r.Context()) && t.src != nil {
		token, err := t.src.Token(r.Context())
		if err != nil {
			return nil, err
		}
		r.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	return base.RoundTrip(r)
}
