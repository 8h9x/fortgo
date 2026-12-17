package hotconfig

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/8h9x/fortgo/request"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGet(t *testing.T) {
	client := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/hotconfigs/v2/livefn.json" || !request.IsNoAuth(r.Context()) {
			t.Errorf("path = %s, no auth = %t", r.URL.Path, request.IsNoAuth(r.Context()))
		}
		body := `{"HotConfigData": [{"AppId": "livefn", "EpicApp": "FortniteLivefn", "Modules": [
			{"ModuleName": "GameServiceMcp", "Endpoints": {"Default": "example.com"}}
		]}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})})

	got, err := client.Get(t.Context(), FilenameLiveFN)
	want := Config{Apps: []App{{
		AppID:   "livefn",
		EpicApp: "FortniteLivefn",
		Modules: []Module{{Name: ModuleGameServiceMCP, Endpoints: map[string]string{PlatformDefault: "example.com"}}},
	}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("config = %+v, %v", got, err)
	}
}
