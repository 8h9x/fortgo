package avatars

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// ErrNotFound is returned by [Client.GetOne] when no avatar exists for the account.
var ErrNotFound = errors.New("avatars: not found")

// Get returns the Fortnite avatars of the given accounts.
func (c *Client) Get(ctx context.Context, accountIDs ...string) (GetAvatarsResponse, error) {
	if len(accountIDs) == 0 {
		return nil, nil
	}
	return request.Do[GetAvatarsResponse](ctx, c.HTTPClient, http.MethodGet, consts.AvatarService,
		"v1/avatar/fortnite/ids",
		request.WithQueryParameters(url.Values{"accountIds": {strings.Join(accountIDs, ",")}}))
}

// GetOne returns the Fortnite avatar of a single account, or [ErrNotFound].
func (c *Client) GetOne(ctx context.Context, accountID string) (AccountAvatarData, error) {
	res, err := c.Get(ctx, accountID)
	if err != nil {
		return AccountAvatarData{}, err
	}
	if len(res) == 0 {
		return AccountAvatarData{}, ErrNotFound
	}
	return res[0], nil
}
