package discovery

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/8h9x/fortgo/fortnite"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetSurface(t *testing.T) {
	var got *http.Request
	var body []byte
	client := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r
		body, _ = io.ReadAll(r.Body)
		resp := `{"testVariantName":"Baseline","panels":[{"panelName":"Featured","firstPage":{"results":[{"linkCode":"playlist_juno","globalCCU":5,"lastVisited":null}],"hasMore":true}}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(resp)), Request: r}, nil
	})})

	access := fortnite.DiscoveryAccessToken{BranchName: "++Fortnite+Release-31.30", AppID: "Fortnite", Token: "tok"}
	surface, err := client.GetSurface(t.Context(), access, SurfaceFrontend, SurfaceQuery{PlayerID: "acc"})
	if err != nil {
		t.Fatal(err)
	}
	if got.URL.Path != "/api/v2/discovery/surface/"+SurfaceFrontend {
		t.Errorf("path = %s", got.URL.Path)
	}
	if got.Header.Get("X-Epic-Access-Token") != "tok" {
		t.Errorf("access token header = %q", got.Header.Get("X-Epic-Access-Token"))
	}
	// The branch must be escaped, as "+" would otherwise be read as a space.
	if !strings.Contains(got.URL.RawQuery, "stream=%2B%2BFortnite%2BRelease-31.30") || got.URL.Query().Get("appId") != "Fortnite" {
		t.Errorf("query = %s", got.URL.RawQuery)
	}
	if want := `{"playerId":"acc","partyMemberIds":[],"isCabined":false}`; string(body) != want {
		t.Errorf("body = %s, want %s", body, want)
	}
	if len(surface.Panels) != 1 || surface.Panels[0].FirstPage.Results[0].GlobalCCU != 5 {
		t.Errorf("surface = %+v", surface)
	}
}

func TestCheckFavoritesWithoutCodes(t *testing.T) {
	client := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Error("unexpected request")
		return nil, http.ErrHandlerTimeout
	})})
	if list, err := client.CheckFavorites(t.Context(), "acc"); err != nil || len(list.Results) != 0 {
		t.Errorf("CheckFavorites = %v, %v", list, err)
	}
}
