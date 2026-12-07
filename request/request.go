package request

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func NewRequestWithContext(ctx context.Context, method, baseURL, pathname string, opts ...Option) (*http.Request, error) {
	if baseURL == "" {
		return nil, errors.New("base url is required")
	}

	cfg := &requestConfig{headers: make(map[string]string)}
	for _, opt := range opts {
		if err := opt(cfg); err != nil {
			return nil, fmt.Errorf("failed to apply request option: %w", err)
		}
	}

	reqURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base url %q: %w", baseURL, err)
	}
	reqURL = reqURL.JoinPath(pathname)
	if len(cfg.query) > 0 {
		reqURL.RawQuery = cfg.query.Encode()
	}

	if cfg.noAuth && ctx != nil {
		ctx = context.WithValue(ctx, noAuthContextKey{}, true)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL.String(), cfg.body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	for k, v := range cfg.headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

func parseErrorResponse(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("unexpected HTTP status %d (failed to read body: %w)", resp.StatusCode, err)
	}

	var apiErr EpicGamesRestError
	if len(body) > 0 && json.Unmarshal(body, &apiErr) == nil && (apiErr.ErrorCode != "" || apiErr.ErrorMessage != "") {
		apiErr.StatusCode = resp.StatusCode
		return &apiErr
	}

	return fmt.Errorf("unexpected HTTP status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

func CheckResponse(resp *http.Response) error {
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseErrorResponse(resp)
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func DecodeResponse[T any](resp *http.Response, out *T) error {
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseErrorResponse(resp)
	}

	if resp.StatusCode == http.StatusNoContent || out == nil {
		return nil
	}

	err := json.NewDecoder(resp.Body).Decode(out)
	if err != nil {
		return err
	}

	return nil
}
