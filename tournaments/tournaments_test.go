package tournaments

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRequests(t *testing.T) {
	var got *http.Request
	var body []byte
	client := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r
		if r.Body != nil {
			body, _ = io.ReadAll(r.Body)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("null")), Request: r}, nil
	})})

	tests := []struct {
		name     string
		call     func() error
		method   string
		path     string
		query    url.Values
		wantBody string
	}{
		{
			name: "events",
			call: func() error {
				_, err := client.GetEvents(t.Context(), "acc", EventsOptions{Region: "EU", ShowPastEvents: true})
				return err
			},
			method: http.MethodGet,
			path:   "/api/v1/events/Fortnite/data/acc",
			query:  url.Values{"region": {"EU"}, "showPastEvents": {"true"}, "showPrivateEvents": {"false"}},
		},
		{
			name: "download",
			call: func() error {
				_, err := client.DownloadEvents(t.Context(), "acc", "EU", "Windows", "a", "b")
				return err
			},
			method: http.MethodGet,
			path:   "/api/v1/events/Fortnite/download/acc",
			query:  url.Values{"region": {"EU"}, "platform": {"Windows"}, "teamAccountIds": {"a,b"}},
		},
		{
			name: "window history escapes IDs",
			call: func() error {
				_, err := client.GetWindowHistory(t.Context(), "event/1", "window", "acc")
				return err
			},
			method: http.MethodGet,
			path:   "/api/v1/events/Fortnite/event/1/window/history/acc",
			query:  url.Values{},
		},
		{
			name: "scores from index",
			call: func() error {
				_, err := client.GetLeaderboardScores(t.Context(), "e", "w", "acc", [][]string{{"a", "b"}}, ScoresOptions{FromIndex: 5})
				return err
			},
			method:   http.MethodPost,
			path:     "/api/v2/games/Fortnite/leaderboards/e/w/scores",
			query:    url.Values{"accountId": {"acc"}, "findTeams": {"false"}, "fromIndex": {"5"}},
			wantBody: `{"teams":[["a","b"]]}`,
		},
		{
			name: "scores around teams",
			call: func() error {
				_, err := client.GetLeaderboardScores(t.Context(), "e", "w", "acc", [][]string{{"a", "b"}}, ScoresOptions{AroundTeams: [][]string{{"a", "b"}}})
				return err
			},
			method:   http.MethodPost,
			path:     "/api/v2/games/Fortnite/leaderboards/e/w/scores",
			query:    url.Values{"accountId": {"acc"}, "findTeams": {"false"}, "aroundTeamId": {"a:b"}},
			wantBody: `{"teams":[["a","b"]]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, body = nil, nil
			if err := tt.call(); err != nil {
				t.Fatal(err)
			}
			if got.Method != tt.method || got.URL.Path != tt.path {
				t.Errorf("request = %s %s, want %s %s", got.Method, got.URL.Path, tt.method, tt.path)
			}
			if q := got.URL.Query(); !reflect.DeepEqual(q, tt.query) {
				t.Errorf("query = %v, want %v", q, tt.query)
			}
			if string(body) != tt.wantBody {
				t.Errorf("body = %s, want %s", body, tt.wantBody)
			}
		})
	}
}

func TestDecodeScore(t *testing.T) {
	const data = `{
		"scoreKey": {"gameId": "Fortnite", "eventId": "e", "eventWindowId": "w", "_scoreId": null},
		"teamId": "a", "teamAccountIds": ["a"], "liveSessionId": null,
		"pointsEarned": 944, "score": 1548398805990442, "rank": 4, "percentile": 0.12,
		"pointBreakdown": {"PLACEMENT_STAT_INDEX:14": {"timesAchieved": 7, "pointsEarned": 14}},
		"sessionHistory": [{"sessionId": "s", "endTime": "2023-05-18T21:17:42.614Z", "trackedStats": {"PLACEMENT_STAT_INDEX": 1}}],
		"unscoredSessions": []
	}`
	var s Score
	if err := json.Unmarshal([]byte(data), &s); err != nil {
		t.Fatal(err)
	}
	if s.Score != 1548398805990442 || s.PointBreakdown["PLACEMENT_STAT_INDEX:14"].TimesAchieved != 7 ||
		s.SessionHistory[0].TrackedStats["PLACEMENT_STAT_INDEX"] != 1 || s.SessionHistory[0].EndTime.IsZero() {
		t.Errorf("decoded %+v", s)
	}
}
