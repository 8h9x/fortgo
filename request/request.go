// Package request builds, sends and decodes calls to Epic Games' HTTP services.
//
// The service packages are thin wrappers around [Do] and [Exec]. Both are
// exported so that endpoints fortgo does not cover can be called in the same way.
package request

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
)

// maxErrorBody bounds how much of a failed response is read into memory.
const maxErrorBody = 1 << 20

// Path formats an endpoint path, escaping every argument so that it always
// stays within a single path segment.
func Path(format string, segments ...string) string {
	escaped := make([]any, len(segments))
	for i, segment := range segments {
		switch segment {
		case ".", "..":
			// PathEscape leaves dots alone, but they would be resolved as
			// relative elements when the path is joined to the base URL.
			escaped[i] = strings.ReplaceAll(segment, ".", "%2E")
		default:
			escaped[i] = url.PathEscape(segment)
		}
	}
	return fmt.Sprintf(format, escaped...)
}

// NewRequestWithContext creates a request for path, which must already be
// escaped (see [Path]), relative to baseURL.
func NewRequestWithContext(ctx context.Context, method, baseURL, path string, opts ...Option) (*http.Request, error) {
	if baseURL == "" {
		return nil, errors.New("base url is required")
	}

	cfg := &requestConfig{header: make(http.Header), query: make(url.Values)}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(cfg); err != nil {
			return nil, fmt.Errorf("apply request option: %w", err)
		}
	}

	reqURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base url %q: %w", baseURL, err)
	}
	reqURL = reqURL.JoinPath(path)
	if len(cfg.query) > 0 {
		query := reqURL.Query()
		maps.Copy(query, cfg.query)
		reqURL.RawQuery = query.Encode()
	}

	if cfg.noAuth {
		ctx = context.WithValue(ctx, noAuthContextKey{}, true)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL.String(), cfg.body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header = cfg.header
	return req, nil
}

// Do sends a request and decodes its JSON response into a T. Responses without
// content yield the zero value.
func Do[T any](ctx context.Context, client *http.Client, method, baseURL, path string, opts ...Option) (T, error) {
	var out T
	resp, err := send(ctx, client, method, baseURL, path, opts...)
	if err != nil {
		return out, err
	}
	err = DecodeResponse(resp, &out)
	return out, err
}

// Exec sends a request whose response body is of no interest.
func Exec(ctx context.Context, client *http.Client, method, baseURL, path string, opts ...Option) error {
	resp, err := send(ctx, client, method, baseURL, path, opts...)
	if err != nil {
		return err
	}
	return CheckResponse(resp)
}

// Bytes sends a request and returns its response body undecoded.
func Bytes(ctx context.Context, client *http.Client, method, baseURL, path string, opts ...Option) ([]byte, error) {
	resp, err := send(ctx, client, method, baseURL, path, opts...)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if !isSuccess(resp) {
		return nil, parseErrorResponse(resp)
	}
	return io.ReadAll(resp.Body)
}

func send(ctx context.Context, client *http.Client, method, baseURL, path string, opts ...Option) (*http.Response, error) {
	req, err := NewRequestWithContext(ctx, method, baseURL, path, opts...)
	if err != nil {
		return nil, err
	}

	resp, err := cmp.Or(client, http.DefaultClient).Do(req)
	if err != nil {
		// url.Error prints the whole URL, which for some endpoints contains
		// credentials. Report only the host.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("%s %s: %w", method, req.URL.Host, err)
	}
	return resp, nil
}

// CheckResponse closes resp and returns an error unless it was successful.
func CheckResponse(resp *http.Response) error {
	defer resp.Body.Close()

	if !isSuccess(resp) {
		return parseErrorResponse(resp)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBody)) // allows the connection to be reused
	return nil
}

// DecodeResponse closes resp after decoding its JSON body into out, or returns
// an error if it was not successful.
func DecodeResponse[T any](resp *http.Response, out *T) error {
	defer resp.Body.Close()

	if !isSuccess(resp) {
		return parseErrorResponse(resp)
	}
	if resp.StatusCode == http.StatusNoContent || out == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBody))
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("decode response: %w", err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBody))
	return nil
}

func isSuccess(resp *http.Response) bool {
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func parseErrorResponse(resp *http.Response) error {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	if err != nil {
		return fmt.Errorf("unexpected HTTP status %d (failed to read body: %w)", resp.StatusCode, err)
	}

	// Decoding is best effort: proxies in front of the services answer with
	// HTML or plain text, in which case the body itself is the message.
	var apiErr EpicGamesRestError
	_ = json.Unmarshal(body, &apiErr)
	if apiErr.ErrorCode == "" && apiErr.ErrorMessage == "" {
		apiErr.ErrorMessage = strings.TrimSpace(string(body))
	}
	apiErr.StatusCode = resp.StatusCode
	return &apiErr
}

// File unreviewed
