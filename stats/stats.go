package stats

import (
	"context"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// Category is a predefined collection of stats.
type Category string

const (
	CategoryCollectionFish      Category = "collection_fish"
	CategoryCollectionCharacter Category = "collection_character"
)

// Window restricts stats to a period of time. A zero bound is unlimited, so
// the zero Window covers all time.
type Window struct {
	Start, End time.Time
}

func (w Window) unix() (start, end int64) {
	end = math.MaxInt64
	if !w.Start.IsZero() {
		start = w.Start.Unix()
	}
	if !w.End.IsZero() {
		end = w.End.Unix()
	}
	return start, end
}

// AccountStats maps the stats of an account, such as
// "br_placetop1_keyboardmouse_m0_playlist_defaultsolo", to their values.
type AccountStats struct {
	AccountID string           `json:"accountId"`
	StartTime int64            `json:"startTime"`
	EndTime   int64            `json:"endTime"`
	Stats     map[string]int64 `json:"stats"`
}

// LeaderboardEntry is a single account on a leaderboard.
type LeaderboardEntry struct {
	AccountID string `json:"account"`
	Value     int64  `json:"value"`
}

// Leaderboard lists the accounts with the highest value of a stat.
type Leaderboard struct {
	Entries []LeaderboardEntry `json:"entries"`
	MaxSize int                `json:"maxSize"`
}

type queryPayload struct {
	AppID     string   `json:"appId"`
	StartDate int64    `json:"startDate"`
	EndDate   int64    `json:"endDate"`
	Owners    []string `json:"owners"`
	Stats     []string `json:"stats,omitempty"`
}

// GetStats returns the stats of an account. If they are private the result is
// empty, including its AccountID.
func (c *Client) GetStats(ctx context.Context, accountID string, window Window) (AccountStats, error) {
	start, end := window.unix()
	return request.Do[AccountStats](ctx, c.HTTPClient, http.MethodGet, consts.StatsService,
		request.Path("statsproxy/api/statsv2/account/%s", accountID),
		request.WithQueryParameters(url.Values{
			"startTime": {strconv.FormatInt(start, 10)},
			"endTime":   {strconv.FormatInt(end, 10)},
		}))
}

// Query returns the given stats, or all of them if there are none, of several
// accounts. Accounts whose stats are private are omitted.
func (c *Client) Query(ctx context.Context, accountIDs []string, window Window, stats ...string) ([]AccountStats, error) {
	start, end := window.unix()
	return c.query(ctx, nil, queryPayload{
		AppID:     "Fortnite",
		StartDate: start,
		EndDate:   end,
		Owners:    accountIDs,
		Stats:     stats,
	})
}

// QueryCategory is like [Client.Query], but returns all stats of a category.
func (c *Client) QueryCategory(ctx context.Context, accountIDs []string, window Window, category Category) ([]AccountStats, error) {
	start, end := window.unix()
	return c.query(ctx, url.Values{"category": {string(category)}}, queryPayload{
		AppID:     "Fortnite",
		StartDate: start,
		EndDate:   end,
		Owners:    accountIDs,
	})
}

func (c *Client) query(ctx context.Context, query url.Values, payload queryPayload) ([]AccountStats, error) {
	if payload.Owners == nil {
		payload.Owners = []string{}
	}
	return request.Do[[]AccountStats](ctx, c.HTTPClient, http.MethodPost, consts.StatsService,
		"statsproxy/api/statsv2/query",
		request.WithQueryParameters(query),
		request.WithJSONBody(payload))
}

// GetLeaderboard returns the leaderboard of a stat. Few stats have one.
func (c *Client) GetLeaderboard(ctx context.Context, stat string) (Leaderboard, error) {
	return request.Do[Leaderboard](ctx, c.HTTPClient, http.MethodGet, consts.StatsService,
		request.Path("statsproxy/api/statsv2/leaderboards/%s", stat))
}
