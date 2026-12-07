package fortgo

import (
	"context"

	"github.com/8h9x/fortgo/friends"
)

type ClientUser struct {
	client *Client
	id     string
}

func (u *ClientUser) ID() string {
	if u.client != nil {
		u.client.mu.RLock()
		defer u.client.mu.RUnlock()
	}
	return u.id
}

func (u *ClientUser) FetchFriends() ([]friends.Friend, error) {
	return u.client.Services.Friend.GetFriendsList(context.Background(), u.ID())
}
