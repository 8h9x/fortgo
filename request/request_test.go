package request

import (
	"errors"
	"net/http"
	"net/http/httptest"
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
