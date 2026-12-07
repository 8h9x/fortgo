package fortgo

import (
	"context"

	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/friends"
)

type ClientUser struct {
	client *Client
	account.GetUserResponseExtended
}

func (u *ClientUser) FetchFriends(ctx context.Context) ([]friends.Friend, error) {
	return u.client.Services.Friend.GetFriendsList(ctx, u.ID)
}
