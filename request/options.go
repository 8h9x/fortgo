package request

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/url"
	"strings"
)

// WithBody sets the request body and its content type.
func WithBody(body io.Reader, contentType string) Option {
	return func(cfg *requestConfig) error {
		cfg.body = body
		cfg.header.Set("Content-Type", contentType)
		return nil
	}
}

// WithHeader sets a single header.
func WithHeader(key, value string) Option {
	return func(cfg *requestConfig) error {
		cfg.header.Set(key, value)
		return nil
	}
}

// WithQueryParameters adds query to the URL, replacing parameters of the same name.
func WithQueryParameters(query url.Values) Option {
	return func(cfg *requestConfig) error {
		maps.Copy(cfg.query, query)
		return nil
	}
}

// WithFormBody sends values as a URL encoded form.
func WithFormBody(values url.Values) Option {
	return WithBody(strings.NewReader(values.Encode()), "application/x-www-form-urlencoded")
}

// WithJSONBody sends v encoded as JSON. Pass a [json.RawMessage] to send JSON
// that is already encoded.
func WithJSONBody(v any) Option {
	return func(cfg *requestConfig) error {
		data, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("marshal JSON body: %w", err)
		}
		return WithBody(bytes.NewReader(data), "application/json")(cfg)
	}
}

// WithTextBody sends text verbatim.
func WithTextBody(text string) Option {
	return WithBody(strings.NewReader(text), "text/plain")
}

// WithBearerToken authorizes the request with accessToken instead of the
// client's own token.
func WithBearerToken(accessToken string) Option {
	return WithHeader("Authorization", "Bearer "+accessToken)
}

// WithBasicToken authorizes the request with base64 encoded client credentials.
func WithBasicToken(basicToken string) Option {
	return WithHeader("Authorization", "Basic "+basicToken)
}

// WithoutAuth prevents the client's token from being attached to the request.
func WithoutAuth() Option {
	return func(cfg *requestConfig) error {
		cfg.noAuth = true
		return nil
	}
}

// IsNoAuth reports whether ctx belongs to a request made using [WithoutAuth].
func IsNoAuth(ctx context.Context) bool {
	v, _ := ctx.Value(noAuthContextKey{}).(bool)
	return v
}
