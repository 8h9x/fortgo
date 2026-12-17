package fortgo

import (
	"context"
	"fmt"

	"github.com/8h9x/fortgo/fortnite"
	"github.com/8h9x/fortgo/mcp"
)

// Profile returns a profile of the account, such as [fortnite.ProfileAthena].
// Use [Client.QueryProfile] for [fortnite.WithRevision], as the response may
// then not contain the profile.
func (c *Client) Profile(ctx context.Context, profileID mcp.ProfileID, opts ...fortnite.ProfileOption) (*mcp.Profile, error) {
	res, err := c.QueryProfile(ctx, profileID, opts...)
	if err != nil {
		return nil, err
	}
	profile, ok := res.Profile()
	if !ok {
		return nil, fmt.Errorf("profile %s is missing from the response", profileID)
	}
	return profile, nil
}

// ProfileOperation performs an operation on a profile of the account. payload
// may be nil if there are no parameters. Known operations have their own
// methods, see [fortnite.Client.ProfileOperation] for details.
func (c *Client) ProfileOperation(ctx context.Context, operation string, profileID mcp.ProfileID, payload any, opts ...fortnite.ProfileOption) (mcp.Response, error) {
	accountID, err := c.accountID(ctx)
	if err != nil {
		return mcp.Response{}, err
	}
	return c.Services.Fortnite.ProfileOperation(ctx, accountID, operation, profileID, payload, opts...)
}
