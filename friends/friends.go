package friends

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) AcceptBulk(accountID string, targetIDs []string) ([]string, error) {
	query := url.Values{}
	query.Set("targetIds", strings.Join(targetIDs, ","))

	req, err := request.NewRequest(
		http.MethodPost,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/incoming/accept", url.PathEscape(accountID)),
		request.WithQueryParameters(query),
	)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	var data []string
	if err = request.DecodeResponse(res, &data); err != nil {
		return nil, err
	}

	return data, err
}

func (c *Client) AddFriend(accountID string, targetID string, parentalControlsPin string) error {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s", url.PathEscape(accountID), url.PathEscape(targetID)),
		request.WithJSONBody(&ParentalControlsPinPayload{
			Pin: parentalControlsPin,
		}),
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

func (c *Client) GetFriend(accountID string, friendID string) (Friend, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s", url.PathEscape(accountID), url.PathEscape(friendID)),
	)
	if err != nil {
		return Friend{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return Friend{}, err
	}

	var data Friend
	if err = request.DecodeResponse(res, &data); err != nil {
		return Friend{}, err
	}

	return data, err
}

func (c *Client) GetFriendsList(accountID string) ([]Friend, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends", url.PathEscape(accountID)),
	)
	if err != nil {
		return []Friend{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []Friend{}, err
	}

	var data []Friend
	if err = request.DecodeResponse(res, &data); err != nil {
		return []Friend{}, err
	}

	return data, err
}

func (c *Client) GetMutual(accountID string, friendID string) ([]string, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s/mutual", url.PathEscape(accountID), url.PathEscape(friendID)),
	)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	var data []string
	if err = request.DecodeResponse(res, &data); err != nil {
		return nil, err
	}

	return data, err
}

func (c *Client) GetSummary(accountID string) (FriendSummaryResponse, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/summary", url.PathEscape(accountID)),
	)
	if err != nil {
		return FriendSummaryResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return FriendSummaryResponse{}, err
	}

	var data FriendSummaryResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return FriendSummaryResponse{}, err
	}

	return data, err
}

func (c *Client) GetSuggested(accountID string) ([]SuggestedFriend, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/suggested", url.PathEscape(accountID)),
	)
	if err != nil {
		return []SuggestedFriend{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []SuggestedFriend{}, err
	}

	var data []SuggestedFriend
	if err = request.DecodeResponse(res, &data); err != nil {
		return []SuggestedFriend{}, err
	}

	return data, err
}

// IDK if there is even any client that has friends:relations:{accountId} READ to get this resp
func (c *Client) GetRelations(accountID string, friendIDs []string) (Relation, error) {
	query := url.Values{}
	query.Set("accounts", strings.Join(friendIDs, ","))

	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/relations", url.PathEscape(accountID)),
		request.WithQueryParameters(query),
	)
	if err != nil {
		return Relation{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return Relation{}, err
	}

	var data Relation
	if err = request.DecodeResponse(res, &data); err != nil {
		return Relation{}, err
	}

	return data, err
}

func (c *Client) GetRequestsIncoming(accountID string) ([]Friend, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/incoming", url.PathEscape(accountID)),
	)
	if err != nil {
		return []Friend{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []Friend{}, err
	}

	var data []Friend
	if err = request.DecodeResponse(res, &data); err != nil {
		return []Friend{}, err
	}

	return data, err
}

func (c *Client) GetRequestsOutgoing(accountID string) ([]Friend, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/outgoing", url.PathEscape(accountID)),
	)
	if err != nil {
		return []Friend{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []Friend{}, err
	}

	var data []Friend
	if err = request.DecodeResponse(res, &data); err != nil {
		return []Friend{}, err
	}

	return data, err
}

func (c *Client) RemoveAllFriends(accountID string) error {
	req, err := request.NewRequest(
		http.MethodDelete,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends", url.PathEscape(accountID)),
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

func (c *Client) RemoveFriend(accountID string, targetID string) error {
	req, err := request.NewRequest(
		http.MethodDelete,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/friends/%s", url.PathEscape(accountID), url.PathEscape(targetID)),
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
