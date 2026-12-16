package usersearch

import (
	"context"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// Search returns the accounts whose display name on platform starts with term,
// ranked by their relevance to accountID.
func (c *Client) Search(ctx context.Context, accountID string, platform Platform, term string) (SearchUsersResponse, error) {
	return request.Do[SearchUsersResponse](ctx, c.HTTPClient, http.MethodGet, consts.UserSearchService,
		request.Path("api/v1/search/%s", accountID),
		request.WithQueryParameters(url.Values{
			"platform": {string(platform)},
			"prefix":   {term},
		}))
}
