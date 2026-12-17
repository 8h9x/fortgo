package request

import (
	"bytes"
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"net/url"
	"strings"
)

// WithBody sets the request body and, if non-empty, its content type.
func WithBody(body io.Reader, contentType string) Option {
	return func(cfg *requestConfig) error {
		cfg.body = body
		if contentType != "" {
			cfg.header.Set("Content-Type", contentType)
		}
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
	encoded := values.Encode()
	return func(cfg *requestConfig) error {
		return WithBody(strings.NewReader(encoded), "application/x-www-form-urlencoded")(cfg)
	}
}

// jsonOptions make JSON bodies the same as those of [json.Marshal], except that
// nil slices and maps are empty instead of null, as the endpoints take arrays
// and objects there.
var jsonOptions = jsonv2.JoinOptions(
	json.DefaultOptionsV1(),
	jsonv2.FormatNilSliceAsNull(false),
	jsonv2.FormatNilMapAsNull(false),
)

// WithJSONBody sends v encoded as JSON. Nil slices and maps are sent as empty
// ones. Pass a [json.RawMessage] to send JSON that is already encoded.
func WithJSONBody(v any) Option {
	return func(cfg *requestConfig) error {
		data, err := jsonv2.Marshal(v, jsonOptions)
		if err != nil {
			return fmt.Errorf("marshal JSON body: %w", err)
		}
		return WithBody(bytes.NewReader(data), "application/json")(cfg)
	}
}

// WithTextBody sends text verbatim.
func WithTextBody(text string) Option {
	return func(cfg *requestConfig) error {
		return WithBody(strings.NewReader(text), "text/plain")(cfg)
	}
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
