package friends

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) Block(accountID string, targetID string) error {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/blocklist/%s", url.PathEscape(accountID), url.PathEscape(targetID)),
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

func (c *Client) GetBlockedList(accountID string) ([]BlockedPlayer, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/blocklist", url.PathEscape(accountID)),
	)
	if err != nil {
		return []BlockedPlayer{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []BlockedPlayer{}, err
	}

	var data []BlockedPlayer
	if err = request.DecodeResponse(res, &data); err != nil {
		return []BlockedPlayer{}, err
	}

	return data, err
}

func (c *Client) Unblock(accountID string, targetID string) error {
	req, err := request.NewRequest(
		http.MethodDelete,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/blocklist/%s", url.PathEscape(accountID), url.PathEscape(targetID)),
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
