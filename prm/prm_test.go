package prm

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetChannelTarget(t *testing.T) {
	var body []byte
	status := http.StatusNoContent
	client := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/v1/fortnite-br/channel/motd/target" || r.Method != http.MethodPost {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		body, _ = io.ReadAll(r.Body)
		resp := `{"tcId":"t","contentItems":[{"contentSchemaName":"DynamicMotd","contentFields":{"TeaserTitle":"x"},"placements":[{"tag":"Product.BR","position":4}]}]}`
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(resp)), Request: r}, nil
	})})

	payload := TargetPayload{Parameters: map[string]any{"platform": "Windows"}, Tags: []string{TagBattleRoyale}}
	target, err := client.GetChannelTarget(t.Context(), ChannelMOTD, payload)
	if err != nil || len(target.ContentItems) != 0 {
		t.Errorf("without content: %+v, %v", target, err)
	}
	if want := `{"parameters":{"platform":"Windows"},"tags":["Product.BR"]}`; string(body) != want {
		t.Errorf("body = %s, want %s", body, want)
	}

	status = http.StatusOK
	target, err = client.GetChannelTarget(t.Context(), ChannelMOTD, payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(target.ContentItems) != 1 || target.ContentItems[0].Placements[0].Position != 4 ||
		string(target.ContentItems[0].ContentFields) != `{"TeaserTitle":"x"}` {
		t.Errorf("target = %+v", target)
	}
}
