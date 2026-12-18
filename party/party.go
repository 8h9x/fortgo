package party

import (
	"context"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

const basePath = "party/api/v1/Fortnite/"

// NewJoinPayload returns the payload the game itself sends. jid is the full
// JID of an XMPP connection that is open, see the xmpp package.
func NewJoinPayload(accountID, displayName, jid string, platform consts.Platform) (JoinPayload, error) {
	type requestUserData struct {
		CrossplayPreference string `json:"CrossplayPreference"`
		SubGame             string `json:"SubGame_u"`
	}
	type requestUser struct {
		ID          string          `json:"id"`
		DisplayName string          `json:"dn"`
		Platform    consts.Platform `json:"plat"`
		Data        requestUserData `json:"data"`
	}
	type requestUsers struct {
		Users []requestUser `json:"users"`
	}

	meta := Meta{MetaDisplayName: displayName}
	err := meta.SetJSON(MetaJoinRequestUsers, requestUsers{[]requestUser{{
		ID:          accountID,
		DisplayName: displayName,
		Platform:    platform,
		Data:        requestUserData{CrossplayPreference: "1", SubGame: "1"},
	}}})
	if err != nil {
		return JoinPayload{}, err
	}

	return JoinPayload{
		Connection: Connection{
			ID: jid,
			Meta: Meta{
				MetaConnectionPlatform: string(platform),
				MetaConnectionType:     "game",
			},
		},
		Meta: meta,
	}, nil
}

// Get returns a party the authenticated account has access to.
func (c *Client) Get(ctx context.Context, partyID string) (Party, error) {
	return request.Do[Party](ctx, c.HTTPClient, http.MethodGet, consts.PartyService,
		request.Path(basePath+"parties/%s", partyID))
}

// GetUser returns the current party and the pending invites of an account.
func (c *Client) GetUser(ctx context.Context, accountID string) (UserState, error) {
	return request.Do[UserState](ctx, c.HTTPClient, http.MethodGet, consts.PartyService,
		request.Path(basePath+"user/%s", accountID))
}

// GetPinged returns the parties that pingerID has invited accountID to.
func (c *Client) GetPinged(ctx context.Context, accountID, pingerID string) ([]Party, error) {
	return request.Do[[]Party](ctx, c.HTTPClient, http.MethodGet, consts.PartyService,
		request.Path(basePath+"user/%s/pings/%s/parties", accountID, pingerID))
}

// Join makes accountID a member of a party. See [NewJoinPayload].
func (c *Client) Join(ctx context.Context, partyID, accountID string, payload JoinPayload) (JoinResponse, error) {
	return request.Do[JoinResponse](ctx, c.HTTPClient, http.MethodPost, consts.PartyService,
		request.Path(basePath+"parties/%s/members/%s/join", partyID, accountID),
		request.WithJSONBody(payload))
}

// Invite invites a friend. sendPing must be set if the party is invite only.
func (c *Client) Invite(ctx context.Context, buildID, partyID, friendID string, platform consts.Platform, senderDisplayName string, sendPing bool) error {
	query := url.Values{}
	if sendPing {
		query.Set("sendPing", "true")
	}
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.PartyService,
		request.Path(basePath+"parties/%s/invites/%s", partyID, friendID),
		request.WithQueryParameters(query),
		request.WithJSONBody(InvitePayload{
			BuildID:        buildID,
			Platform:       platform,
			ConnectionType: "game",
			DisplayName:    senderDisplayName,
		}))
}

// RequestToJoin asks a friend for an invite to their party.
func (c *Client) RequestToJoin(ctx context.Context, accountID, friendID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.PartyService,
		request.Path(basePath+"members/%s/intentions/%s", friendID, accountID),
		request.WithJSONBody(Meta{MetaInvitePlatformData: ""}))
}

// Remove removes a member. Members can remove themselves to leave the party.
func (c *Client) Remove(ctx context.Context, partyID, memberID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.PartyService,
		request.Path(basePath+"parties/%s/members/%s", partyID, memberID))
}

// ConfirmMember lets an account that is waiting for confirmation join a party
// whose config requires it, which only the captain can do.
func (c *Client) ConfirmMember(ctx context.Context, partyID, memberID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.PartyService,
		request.Path(basePath+"parties/%s/members/%s/confirm", partyID, memberID))
}

// RejectMember is the opposite of [Client.ConfirmMember].
func (c *Client) RejectMember(ctx context.Context, partyID, memberID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.PartyService,
		request.Path(basePath+"parties/%s/members/%s/reject", partyID, memberID))
}

// Promote makes a member the captain of the party.
func (c *Client) Promote(ctx context.Context, partyID, memberID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.PartyService,
		request.Path(basePath+"parties/%s/members/%s/promote", partyID, memberID))
}

// Update changes a party. It fails with [consts.ErrorSocialPartyStaleRevision]
// if the party was changed since payload.Revision.
func (c *Client) Update(ctx context.Context, partyID string, payload UpdatePayload) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPatch, consts.PartyService,
		request.Path(basePath+"parties/%s", partyID),
		request.WithJSONBody(payload))
}

// UpdateMember changes the metadata of a member. revision is the current
// revision of the member rather than that of the party.
func (c *Client) UpdateMember(ctx context.Context, partyID, accountID string, revision int, meta MetaUpdate) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPatch, consts.PartyService,
		request.Path(basePath+"parties/%s/members/%s/meta", partyID, accountID),
		request.WithJSONBody(updateMemberPayload{Revision: revision, MetaUpdate: meta}))
}
