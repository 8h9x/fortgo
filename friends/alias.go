package friends

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/rest"
)

func (c *Client) EditAlias(accountID string, friendID string, alias string) error {
	req, err := rest.NewRequest(
		http.MethodPut,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s/alias", url.PathEscape(accountID), url.PathEscape(friendID)),
		rest.WithTextBody(alias),
	)
	if err != nil {
		return err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}

	return rest.CheckResponse(res)
}

func (c *Client) RemoveAlias(accountID string, friendID string) error {
	req, err := rest.NewRequest(
		http.MethodDelete,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s/alias", url.PathEscape(accountID), url.PathEscape(friendID)),
		rest.WithHeader("Content-Type", "text/plain"),
	)
	if err != nil {
		return err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}

	return rest.CheckResponse(res)
}
