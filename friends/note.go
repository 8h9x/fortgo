package friends

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/rest"
)

func (c *Client) EditNote(accountID string, friendID string, note string) error {
	req, err := rest.NewRequest(
		http.MethodPut,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s/note", url.PathEscape(accountID), url.PathEscape(friendID)),
		rest.WithTextBody(note),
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

func (c *Client) RemoveNote(accountID string, friendID string) error {
	req, err := rest.NewRequest(
		http.MethodDelete,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s/note", url.PathEscape(accountID), url.PathEscape(friendID)),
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
