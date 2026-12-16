package friends

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// GetSummary returns everything there is to know about an account's social graph.
func (c *Client) GetSummary(ctx context.Context, accountID string) (FriendSummaryResponse, error) {
	return request.Do[FriendSummaryResponse](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/summary", accountID))
}

func (c *Client) GetFriendsList(ctx context.Context, accountID string) ([]Friend, error) {
	return request.Do[[]Friend](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends", accountID))
}

func (c *Client) GetFriend(ctx context.Context, accountID, friendID string) (Friend, error) {
	return request.Do[Friend](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s", accountID, friendID))
}

// AddFriend sends a friend request, or accepts the one targetID has sent.
// parentalControlsPin may be empty unless parental controls require it.
func (c *Client) AddFriend(ctx context.Context, accountID, targetID, parentalControlsPin string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s", accountID, targetID),
		request.WithJSONBody(ParentalControlsPinPayload{Pin: parentalControlsPin}))
}

// AcceptBulk accepts several friend requests and returns the accepted account IDs.
func (c *Client) AcceptBulk(ctx context.Context, accountID string, targetIDs []string) ([]string, error) {
	if len(targetIDs) == 0 {
		return nil, nil
	}
	return request.Do[[]string](ctx, c.HTTPClient, http.MethodPost, consts.FriendsService,
		request.Path("friends/api/v1/%s/incoming/accept", accountID),
		request.WithQueryParameters(url.Values{"targetIds": {strings.Join(targetIDs, ",")}}))
}

// RemoveFriend removes a friend, or declines or cancels a friend request.
func (c *Client) RemoveFriend(ctx context.Context, accountID, targetID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s", accountID, targetID))
}

// RemoveAllFriends clears the whole friend list. This can not be undone.
func (c *Client) RemoveAllFriends(ctx context.Context, accountID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends", accountID))
}

// GetMutual returns the IDs of the friends both accounts have in common.
func (c *Client) GetMutual(ctx context.Context, accountID, friendID string) ([]string, error) {
	return request.Do[[]string](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s/mutual", accountID, friendID))
}

func (c *Client) GetSuggested(ctx context.Context, accountID string) ([]SuggestedFriend, error) {
	return request.Do[[]SuggestedFriend](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/suggested", accountID))
}

// GetRelations returns the relation to each of friendIDs. The shape of the
// response is not documented.
func (c *Client) GetRelations(ctx context.Context, accountID string, friendIDs []string) (json.RawMessage, error) {
	query := url.Values{}
	if len(friendIDs) > 0 {
		query.Set("accounts", strings.Join(friendIDs, ","))
	}
	return request.Do[json.RawMessage](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/relations", accountID),
		request.WithQueryParameters(query))
}

func (c *Client) GetRequestsIncoming(ctx context.Context, accountID string) ([]Friend, error) {
	return request.Do[[]Friend](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/incoming", accountID))
}

func (c *Client) GetRequestsOutgoing(ctx context.Context, accountID string) ([]Friend, error) {
	return request.Do[[]Friend](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/outgoing", accountID))
}

func (c *Client) EditAlias(ctx context.Context, accountID, friendID, alias string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPut, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s/alias", accountID, friendID),
		request.WithTextBody(alias))
}

func (c *Client) RemoveAlias(ctx context.Context, accountID, friendID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s/alias", accountID, friendID))
}

func (c *Client) EditNote(ctx context.Context, accountID, friendID, note string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPut, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s/note", accountID, friendID),
		request.WithTextBody(note))
}

func (c *Client) RemoveNote(ctx context.Context, accountID, friendID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.FriendsService,
		request.Path("friends/api/v1/%s/friends/%s/note", accountID, friendID))
}

func (c *Client) GetBlockedList(ctx context.Context, accountID string) ([]BlockedPlayer, error) {
	return request.Do[[]BlockedPlayer](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/blocklist", accountID))
}

func (c *Client) Block(ctx context.Context, accountID, targetID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.FriendsService,
		request.Path("friends/api/v1/%s/blocklist/%s", accountID, targetID))
}

func (c *Client) Unblock(ctx context.Context, accountID, targetID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.FriendsService,
		request.Path("friends/api/v1/%s/blocklist/%s", accountID, targetID))
}

func (c *Client) GetPrivacySettings(ctx context.Context, accountID string) (FriendsPrivacySettings, error) {
	return request.Do[FriendsPrivacySettings](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/settings", accountID))
}

func (c *Client) SetPrivacySettings(ctx context.Context, accountID string, acceptInvites PrivacySettingAcceptInvites, mutualPrivacy PrivacySettingMutualPrivacy) (FriendsPrivacySettings, error) {
	return request.Do[FriendsPrivacySettings](ctx, c.HTTPClient, http.MethodPatch, consts.FriendsService,
		request.Path("friends/api/v1/%s/settings", accountID),
		request.WithJSONBody(FriendsPrivacySettings{AcceptInvites: acceptInvites, MutualPrivacy: mutualPrivacy}))
}

func (c *Client) GetExternalSettings(ctx context.Context, accountID string, source ExternalSource) (ExternalSourcesSettings, error) {
	return request.Do[ExternalSourcesSettings](ctx, c.HTTPClient, http.MethodGet, consts.FriendsService,
		request.Path("friends/api/v1/%s/settings/externalSources/%s", accountID, string(source)))
}

func (c *Client) SetExternalSettings(ctx context.Context, accountID string, source ExternalSource, doNotShowLinkingProposal bool) (ExternalSourcesSettings, error) {
	return request.Do[ExternalSourcesSettings](ctx, c.HTTPClient, http.MethodPut, consts.FriendsService,
		request.Path("friends/api/v1/%s/settings/externalSources/%s", accountID, string(source)),
		request.WithJSONBody(ExternalSourcesSettings{DoNotShowLinkingProposal: doNotShowLinkingProposal}))
}
