package fortnite

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

type ProfileRoute string

const (
	ProfileRouteClient          ProfileRoute = "client"
	ProfileRoutePublic          ProfileRoute = "public"
	ProfileRouteDedicatedServer ProfileRoute = "dedicated_server"
)

func (c *Client) GetMCPVersion(ctx context.Context) (MCPVersionResponse, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteMCPService,
		"fortnite/api/version",
	)
	if err != nil {
		return MCPVersionResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return MCPVersionResponse{}, err
	}

	var data MCPVersionResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return MCPVersionResponse{}, err
	}

	return data, err
}

func (c *Client) ComposeProfileOperation(ctx context.Context, accountID string, operation string, profileID string, payload string) (*http.Response, error) {
	return c.ComposeProfileOperationWithRoute(ctx, accountID, ProfileRouteClient, operation, profileID, payload)
}

func (c *Client) ProfileOperation(ctx context.Context, accountID string, operation string, profileID string, payload any) (*http.Response, error) {
	return c.ProfileOperationWithRoute(ctx, accountID, ProfileRouteClient, operation, profileID, payload)
}

func (c *Client) ComposeProfileOperationWithRoute(ctx context.Context, accountID string, route ProfileRoute, operation string, profileID string, payload string) (*http.Response, error) {
	if route == "" {
		route = ProfileRouteClient
	}
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.FortniteMCPService,
		fmt.Sprintf("fortnite/api/game/v2/profile/%s/%s/%s", url.PathEscape(accountID), url.PathEscape(string(route)), url.PathEscape(operation)),
		request.WithQueryParameters(url.Values{
			"profileId": {profileID},
			"rvn":       {"-1"},
		}),
		request.WithRawJSONBody(payload),
	)
	if err != nil {
		return nil, err
	}

	return c.HTTPClient.Do(req)
}

func (c *Client) ProfileOperationWithRoute(ctx context.Context, accountID string, route ProfileRoute, operation string, profileID string, payload any) (*http.Response, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return c.ComposeProfileOperationWithRoute(ctx, accountID, route, operation, profileID, string(bodyBytes))
}
