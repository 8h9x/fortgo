package account

import (
	"context"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// GetUserByID returns an account. All but the basic fields are empty for
// accounts other than the authenticated one.
func (c *Client) GetUserByID(ctx context.Context, accountID string) (GetUserResponseExtended, error) {
	return request.Do[GetUserResponseExtended](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		request.Path("account/api/public/account/%s", accountID))
}

// GetUsersByIDBulk returns up to 100 accounts. Unknown accounts are omitted.
func (c *Client) GetUsersByIDBulk(ctx context.Context, accountIDs []string) ([]GetUserResponse, error) {
	if len(accountIDs) == 0 {
		return nil, nil
	}
	return request.Do[[]GetUserResponse](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		"account/api/public/account",
		request.WithQueryParameters(url.Values{"accountId": accountIDs}))
}

func (c *Client) GetUserByDisplayName(ctx context.Context, displayName string) (GetUserResponse, error) {
	return request.Do[GetUserResponse](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		request.Path("account/api/public/account/displayName/%s", displayName))
}

func (c *Client) GetUserByExternalDisplayName(ctx context.Context, externalAuthType ExternalAuthType, displayName string, caseInsensitive bool) ([]GetUserResponse, error) {
	query := url.Values{}
	if caseInsensitive {
		query.Set("caseInsensitive", "true")
	}
	return request.Do[[]GetUserResponse](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		request.Path("account/api/public/account/lookup/externalAuth/%s/displayName/%s", string(externalAuthType), displayName),
		request.WithQueryParameters(query))
}

func (c *Client) GetUsersByExternalDisplayNameBulk(ctx context.Context, externalAuthType ExternalAuthType, displayNames []string) (map[string][]ExternalAuth, error) {
	if len(displayNames) == 0 {
		return nil, nil
	}
	return request.Do[map[string][]ExternalAuth](ctx, c.HTTPClient, http.MethodPost, consts.AccountService,
		"account/api/public/account/lookup/externalDisplayName",
		request.WithJSONBody(getUsersByExternalDisplayNameBulkPayload{AuthType: externalAuthType, DisplayNames: displayNames}))
}

func (c *Client) GetUsersByExternalIDBulk(ctx context.Context, externalAuthType ExternalAuthType, ids []string) (map[string]ExternalAuth, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return request.Do[map[string]ExternalAuth](ctx, c.HTTPClient, http.MethodPost, consts.AccountService,
		"account/api/public/account/lookup/externalId",
		request.WithJSONBody(getUsersByExternalIDBulkPayload{AuthType: externalAuthType, IDs: ids}))
}
