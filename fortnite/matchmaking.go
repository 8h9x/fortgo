package fortnite

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// MatchmakingPayload selects sessions.
type MatchmakingPayload struct {
	Criteria            []json.RawMessage `json:"criteria"`
	OpenPlayersRequired int               `json:"openPlayersRequired"`
	BuildUniqueID       string            `json:"buildUniqueId"`
	MaxResults          int               `json:"maxResults"`
}

// MatchmakingSession is a game server. There are more fields than this.
type MatchmakingSession struct {
	ID            string      `json:"id"`
	BuildUniqueID json.Number `json:"buildUniqueId"`
}

// FindMatchmakingSessions returns running sessions.
func (c *Client) FindMatchmakingSessions(ctx context.Context, payload MatchmakingPayload) ([]MatchmakingSession, error) {
	if payload.Criteria == nil {
		payload.Criteria = []json.RawMessage{}
	}
	return request.Do[[]MatchmakingSession](ctx, c.HTTPClient, http.MethodPost, consts.FortnitePublicService,
		"fortnite/api/matchmaking/session/matchMakingRequest",
		request.WithJSONBody(payload))
}

// GetNetCL returns the version of the game that clients need to have in common
// to play together. It is taken from a running session, as there is no
// endpoint for it.
func (c *Client) GetNetCL(ctx context.Context) (string, error) {
	sessions, err := c.FindMatchmakingSessions(ctx, MatchmakingPayload{OpenPlayersRequired: 1, MaxResults: 1})
	if err != nil {
		return "", err
	}
	if len(sessions) == 0 || sessions[0].BuildUniqueID == "" {
		return "", errors.New("fortnite: there is no session to get the version from")
	}
	return sessions[0].BuildUniqueID.String(), nil
}
