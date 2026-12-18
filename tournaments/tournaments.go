// Package tournaments wraps Epic's events service, which runs Fortnite
// tournaments: their schedules, rules, leaderboards and the tokens that grant
// access to them.
package tournaments

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

const gameID = "Fortnite"

// Client calls the events service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}

// EventsOptions filter the events returned by [Client.GetEvents].
type EventsOptions struct {
	Region            string // such as "EU", or empty for all regions
	ShowPastEvents    bool
	ShowPrivateEvents bool // requires special access
}

// GetEvents returns the events visible to accountID, which must be the
// authenticated account, along with its player info.
func (c *Client) GetEvents(ctx context.Context, accountID string, opts EventsOptions) (Events, error) {
	query := url.Values{
		"showPastEvents":    {strconv.FormatBool(opts.ShowPastEvents)},
		"showPrivateEvents": {strconv.FormatBool(opts.ShowPrivateEvents)},
	}
	if opts.Region != "" {
		query.Set("region", opts.Region)
	}
	return request.Do[Events](ctx, c.HTTPClient, http.MethodGet, consts.EventsService,
		request.Path("api/v1/events/%s/data/%s", gameID, accountID),
		request.WithQueryParameters(query))
}

// DownloadEvents returns the events of a region, such as "EU", and platform,
// such as "Windows", that a team can participate in. accountID must be the
// authenticated account.
func (c *Client) DownloadEvents(ctx context.Context, accountID, region, platform string, teamAccountIDs ...string) (Events, error) {
	return request.Do[Events](ctx, c.HTTPClient, http.MethodGet, consts.EventsService,
		request.Path("api/v1/events/%s/download/%s", gameID, accountID),
		request.WithQueryParameters(url.Values{
			"region":         {region},
			"platform":       {platform},
			"teamAccountIds": {strings.Join(teamAccountIDs, ",")},
		}))
}

// GetPlayer returns the player info of an account.
func (c *Client) GetPlayer(ctx context.Context, accountID string) (Player, error) {
	return request.Do[Player](ctx, c.HTTPClient, http.MethodGet, consts.EventsService,
		request.Path("api/v1/players/%s/%s", gameID, accountID))
}

// GetTokens returns the tokens of several accounts.
func (c *Client) GetTokens(ctx context.Context, accountIDs ...string) ([]AccountTokens, error) {
	if len(accountIDs) == 0 {
		return nil, nil
	}
	resp, err := request.Do[struct {
		Accounts []AccountTokens `json:"accounts"`
	}](ctx, c.HTTPClient, http.MethodGet, consts.EventsService,
		request.Path("api/v1/players/%s/tokens", gameID),
		request.WithQueryParameters(url.Values{"teamAccountIds": {strings.Join(accountIDs, ",")}}))
	return resp.Accounts, err
}

// GetHistory returns the scores of accountID in all windows of an event.
// teamAccountIDs may be empty.
func (c *Client) GetHistory(ctx context.Context, eventID, accountID string, teamAccountIDs ...string) ([]Score, error) {
	query := url.Values{}
	if len(teamAccountIDs) > 0 {
		query.Set("teamAccountIds", strings.Join(teamAccountIDs, ","))
	}
	return request.Do[[]Score](ctx, c.HTTPClient, http.MethodGet, consts.EventsService,
		request.Path("api/v1/events/%s/%s/history/%s", gameID, eventID, accountID),
		request.WithQueryParameters(query))
}

// GetWindowHistory returns the scores of accountID in a single event window.
func (c *Client) GetWindowHistory(ctx context.Context, eventID, windowID, accountID string) ([]Score, error) {
	return request.Do[[]Score](ctx, c.HTTPClient, http.MethodGet, consts.EventsService,
		request.Path("api/v1/events/%s/%s/%s/history/%s", gameID, eventID, windowID, accountID))
}

// LeaderboardOptions select a page of a leaderboard.
type LeaderboardOptions struct {
	Page             int // from 0 to 100
	ShowLiveSessions bool
	TeamAccountIDs   []string
}

// GetLeaderboard returns a page of the leaderboard of an event window as seen
// by accountID, which must be the authenticated account.
func (c *Client) GetLeaderboard(ctx context.Context, eventID, windowID, accountID string, opts LeaderboardOptions) (Leaderboard, error) {
	return request.Do[Leaderboard](ctx, c.HTTPClient, http.MethodGet, consts.EventsService,
		request.Path("api/v1/leaderboards/%s/%s/%s/%s", gameID, eventID, windowID, accountID),
		request.WithQueryParameters(url.Values{
			"page":             {strconv.Itoa(opts.Page)},
			"rank":             {"0"},
			"showLiveSessions": {strconv.FormatBool(opts.ShowLiveSessions)},
			"teamAccountIds":   {strings.Join(opts.TeamAccountIDs, ",")},
			"appId":            {gameID},
		}))
}

// ScoresOptions locate the scores returned by [Client.GetLeaderboardScores].
type ScoresOptions struct {
	// FromIndex is the rank to start at. It is ignored if AroundTeams is set.
	FromIndex int
	// AroundTeams returns the scores near those of these teams instead. All of
	// their members must also be among the teams that are queried.
	AroundTeams [][]string
	// FindTeams finds the whole team of accounts that are queried alone.
	FindTeams bool
}

// GetLeaderboardScores returns the scores of teams in an event window, as is
// done for the leaderboard of friends in the game. It does not work for events
// before season 22. accountID must be the authenticated account.
func (c *Client) GetLeaderboardScores(ctx context.Context, eventID, windowID, accountID string, teams [][]string, opts ScoresOptions) ([]Score, error) {
	query := url.Values{
		"accountId": {accountID},
		"findTeams": {strconv.FormatBool(opts.FindTeams)},
	}
	if len(opts.AroundTeams) == 0 {
		query.Set("fromIndex", strconv.Itoa(opts.FromIndex))
	}
	for _, team := range opts.AroundTeams {
		query.Add("aroundTeamId", strings.Join(team, ":"))
	}
	return request.Do[[]Score](ctx, c.HTTPClient, http.MethodPost, consts.EventsService,
		request.Path("api/v2/games/%s/leaderboards/%s/%s/scores", gameID, eventID, windowID),
		request.WithQueryParameters(query),
		request.WithJSONBody(map[string][][]string{"teams": teams}))
}
