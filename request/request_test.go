package request

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPathIsEscaped(t *testing.T) {
	tests := []struct{ segment, want string }{
		{"v2:/offer", "/base/items/v2:%2Foffer/info"},
		{"..", "/base/items/%2E%2E/info"},
		{"a b?c#d%", "/base/items/a%20b%3Fc%23d%25/info"},
	}
	for _, tt := range tests {
		t.Run(tt.segment, func(t *testing.T) {
			req, err := NewRequestWithContext(t.Context(), http.MethodGet, "https://example.com/base", Path("items/%s/info", tt.segment))
			if err != nil {
				t.Fatal(err)
			}
			if got := req.URL.EscapedPath(); got != tt.want {
				t.Errorf("path = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestErrorResponse(t *testing.T) {
	tests := []struct {
		name, body, code, message string
	}{
		{"epic", `{"errorCode": "errors.com.epicgames.test", "errorMessage": "failed"}`, "errors.com.epicgames.test", "errors.com.epicgames.test: failed"},
		{"proxy", "upstream timed out\n", "", "unexpected HTTP status 504: upstream timed out"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusGatewayTimeout)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			_, err := Do[struct{}](t.Context(), srv.Client(), http.MethodGet, srv.URL, "")
			apiErr, ok := errors.AsType[*EpicGamesRestError](err)
			if !ok {
				t.Fatalf("err = %v", err)
			}
			if apiErr.StatusCode != http.StatusGatewayTimeout || !HasErrorCode(err, tt.code) || err.Error() != tt.message {
				t.Errorf("err = %v, status = %d", err, apiErr.StatusCode)
			}
		})
	}
}

func TestEmptyOKResponseAndBaseQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("a") != "1" || r.URL.Query().Get("b") != "2" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	type res struct{ Name string }
	got, err := Do[res](t.Context(), srv.Client(), http.MethodGet, srv.URL+"?a=1", "",
		nil, WithQueryParameters(map[string][]string{"b": {"2"}}))
	if err != nil || got != (res{}) {
		t.Errorf("got = %+v, err = %v", got, err)
	}
}

func TestReusableBodyOptionsAndEmptyContentType(t *testing.T) {
	formOpt := WithFormBody(url.Values{"a": {"1"}})
	textOpt := WithTextBody("hello")
	for range 2 {
		req, err := NewRequestWithContext(t.Context(), http.MethodPost, "https://example.com", "", formOpt)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(req.Body)
		if err != nil || string(data) != "a=1" {
			t.Errorf("form body = %q, %v", data, err)
		}

		req, err = NewRequestWithContext(t.Context(), http.MethodPost, "https://example.com", "", textOpt)
		if err != nil {
			t.Fatal(err)
		}
		data, err = io.ReadAll(req.Body)
		if err != nil || string(data) != "hello" {
			t.Errorf("text body = %q, %v", data, err)
		}
	}

	req, err := NewRequestWithContext(t.Context(), http.MethodPost, "https://example.com", "", WithBody(strings.NewReader("raw"), ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := req.Header["Content-Type"]; ok {
		t.Errorf("unexpected Content-Type header: %v", req.Header)
	}
}
