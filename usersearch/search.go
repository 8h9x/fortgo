package usersearch

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) Search(ctx context.Context, accountID string, platform Platform, term string) (SearchUsersResponse, error) {
	query := url.Values{}
	query.Set("platform", string(platform))
	query.Set("prefix", term)

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.UserSearchService,
		fmt.Sprintf("api/v1/search/%s", url.PathEscape(accountID)),
		request.WithQueryParameters(query),
	)
	if err != nil {
		return SearchUsersResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return SearchUsersResponse{}, err
	}

	var data SearchUsersResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return SearchUsersResponse{}, err
	}

	return data, err
}
