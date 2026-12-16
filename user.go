package fortgo

import (
	"context"
	"fmt"

	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/friends"
)

// ClientUser is the account of a [Client].
type ClientUser struct {
	client *Client
	account.GetUserResponseExtended
}

// Me returns the account of the client. It is only fetched once.
func (c *Client) Me(ctx context.Context) (*ClientUser, error) {
	if me := c.me.Load(); me != nil {
		return me, nil
	}
	accountID, err := c.accountID(ctx)
	if err != nil {
		return nil, err
	}
	return c.fetchMe(ctx, accountID)
}

func (c *Client) fetchMe(ctx context.Context, accountID string) (*ClientUser, error) {
	user, err := c.Services.Account.GetUserByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("fetch authenticated user: %w", err)
	}
	me := &ClientUser{c, user}
	c.me.Store(me)
	return me, nil
}

// accountID returns the ID of the account without fetching it, if possible.
func (c *Client) accountID(ctx context.Context) (string, error) {
	if me := c.me.Load(); me != nil {
		return me.ID, nil
	}
	tok, err := c.Token(ctx)
	if err != nil {
		return "", err
	}
	if tok.AccountID != "" {
		return tok.AccountID, nil
	}
	verified, err := c.Services.Account.VerifyToken(ctx, false)
	if err != nil {
		return "", fmt.Errorf("verify token: %w", err)
	}
	if verified.AccountID == "" {
		return "", fmt.Errorf("token does not belong to an account: %w", auth.ErrNotAuthenticated)
	}
	return verified.AccountID, nil
}

// FetchFriends returns the friends of the account.
func (u *ClientUser) FetchFriends(ctx context.Context) ([]friends.Friend, error) {
	return u.client.Services.Friend.GetFriendsList(ctx, u.ID)
}

// FetchFriendRequests returns the requests the account has received.
func (u *ClientUser) FetchFriendRequests(ctx context.Context) ([]friends.Friend, error) {
	return u.client.Services.Friend.GetRequestsIncoming(ctx, u.ID)
}

// AddFriend sends a friend request, or accepts the one of accountID.
func (u *ClientUser) AddFriend(ctx context.Context, accountID string) error {
	return u.client.Services.Friend.AddFriend(ctx, u.ID, accountID, "")
}

// RemoveFriend removes a friend, or declines or cancels a friend request.
func (u *ClientUser) RemoveFriend(ctx context.Context, accountID string) error {
	return u.client.Services.Friend.RemoveFriend(ctx, u.ID, accountID)
}

// FetchBlocked returns the accounts that are blocked.
func (u *ClientUser) FetchBlocked(ctx context.Context) ([]friends.BlockedPlayer, error) {
	return u.client.Services.Friend.GetBlockedList(ctx, u.ID)
}

// Block blocks an account.
func (u *ClientUser) Block(ctx context.Context, accountID string) error {
	return u.client.Services.Friend.Block(ctx, u.ID, accountID)
}

// Unblock unblocks an account.
func (u *ClientUser) Unblock(ctx context.Context, accountID string) error {
	return u.client.Services.Friend.Unblock(ctx, u.ID, accountID)
}

// CreateDeviceAuth creates credentials that can be used to log in later, using
// [auth.TokenGrantDeviceAuth]. They are valid until deleted and have to be kept
// secret.
func (u *ClientUser) CreateDeviceAuth(ctx context.Context) (account.DeviceAuth, error) {
	return u.client.Services.Account.CreateDeviceAuth(ctx, u.ID)
}
