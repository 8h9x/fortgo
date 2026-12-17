package auth

import (
	"errors"
	"net/http"
	"net/textproto"
	"slices"
	"strings"
	"time"

	"github.com/8h9x/fortgo/request"
)

const defaultTimeout = 30 * time.Second

// Transport is an [http.RoundTripper] that authorizes requests with a token
// from Source, unless they already carry an Authorization header or were made
// using [request.WithoutAuth].
type Transport struct {
	// Base performs the requests. Defaults to [http.DefaultTransport].
	Base http.RoundTripper
	// Source supplies the token. If nil, requests are sent as they are.
	Source TokenSource
	// Header returns default headers for requests that do not set them. It may
	// be called concurrently, and the result is not modified.
	Header func() http.Header
}

// RoundTrip implements [http.RoundTripper].
func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}

	r = r.Clone(r.Context())
	if r.Header == nil {
		r.Header = make(http.Header)
	}
	if t.Header != nil {
		for key, values := range t.Header() {
			key = textproto.CanonicalMIMEHeaderKey(key)
			if _, ok := r.Header[key]; !ok {
				r.Header[key] = slices.Clone(values)
			}
		}
	}

	if t.Source == nil || r.Header.Get("Authorization") != "" || request.IsNoAuth(r.Context()) || leftOrigin(r) {
		return base.RoundTrip(r)
	}

	token, err := t.Source.Token(r.Context())
	if err == nil && (token == nil || token.AccessToken == "") {
		err = errors.New("token source returned an empty token")
	}
	if err != nil {
		// RoundTrip must close the body even when it fails.
		if r.Body != nil {
			_ = r.Body.Close()
		}
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err := base.RoundTrip(r)
	if err == nil && resp.StatusCode == http.StatusUnauthorized {
		// The session was ended before the token expired. The next request
		// obtains a new one.
		Invalidate(t.Source, token.AccessToken)
	}
	return resp, err
}

// leftOrigin reports whether r was caused by a redirect away from the host the
// caller addressed. http.Client withholds credentials in this case, so the
// transport must not add them back.
func leftOrigin(r *http.Request) bool {
	if r.URL == nil {
		return false
	}
	for resp := r.Response; resp != nil; resp = resp.Request.Response {
		if resp.Request == nil || resp.Request.URL == nil ||
			!strings.EqualFold(resp.Request.URL.Scheme, r.URL.Scheme) ||
			!strings.EqualFold(resp.Request.URL.Host, r.URL.Host) {
			return true
		}
	}
	return false
}

// NewHTTPClient returns an [http.Client] authorized by src, which may be nil
// to make unauthorized requests.
func NewHTTPClient(src TokenSource) *http.Client {
	return WrapHTTPClient(nil, src, nil)
}

// WrapHTTPClient returns a copy of base, or of a default client if base is nil,
// that is authorized by src and sends the default headers returned by header.
func WrapHTTPClient(base *http.Client, src TokenSource, header func() http.Header) *http.Client {
	c := http.Client{Timeout: defaultTimeout}
	if base != nil {
		c = *base
	}
	c.Transport = &Transport{
		Base:   c.Transport,
		Source: src,
		Header: header,
	}
	return &c
}
