package content

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/8h9x/fortgo/request"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetSubpage(t *testing.T) {
	var got *http.Request
	client := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r
		resp := `{"_title":"shop-sections","sectionList":{"sections":[{"sectionId":"Featured"}]}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(resp)), Request: r}, nil
	})})

	page, err := client.GetSubpage(t.Context(), KeyFortniteGame, "shop-sections", "de")
	if err != nil {
		t.Fatal(err)
	}
	if got.URL.Path != "/content/api/pages/fortnite-game/shop-sections" || got.URL.Query().Get("lang") != "de" {
		t.Errorf("URL = %s", got.URL)
	}
	if !request.IsNoAuth(got.Context()) {
		t.Error("request is authorized")
	}

	var title string
	if err := page.Decode("_title", &title); err != nil || title != "shop-sections" {
		t.Errorf("title = %q, %v", title, err)
	}
	if err := page.Decode("missing", &title); err == nil {
		t.Error("decoding a missing field did not fail")
	}
}
