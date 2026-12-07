package friends

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) EditAlias(ctx context.Context, accountID string, friendID string, alias string) error {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPut,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s/alias", url.PathEscape(accountID), url.PathEscape(friendID)),
		request.WithTextBody(alias),
	)
	if err != nil {
		return err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}

	return request.CheckResponse(res)
}

func (c *Client) RemoveAlias(ctx context.Context, accountID string, friendID string) error {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s/alias", url.PathEscape(accountID), url.PathEscape(friendID)),
		request.WithHeader("Content-Type", "text/plain"),
	)
	if err != nil {
		return err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}

	return request.CheckResponse(res)
}
