package party

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) Invite(ctx context.Context, buildID, partyID, friendID string, platform consts.Platform, senderDisplayName string, sendPing bool) error {
	query := url.Values{}
	if sendPing {
		query.Set("sendPing", "true")
	}

	payload := &InvitePayload{
		BuildID:                    buildID,
		Platform:                   string(platform),
		UrnEpicConnTypeS:           "game",
		UrnEpicInvitePlatformdataS: "",
		DisplayName:                senderDisplayName,
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.PartyService,
		fmt.Sprintf("party/api/v1/Fortnite/parties/%s/invites/%s", url.PathEscape(partyID), url.PathEscape(friendID)),
		request.WithQueryParameters(query),
		request.WithJSONBody(payload),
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

func (c *Client) Remove(ctx context.Context, partyID string, memberID string) error {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		consts.PartyService,
		fmt.Sprintf("party/api/v1/Fortnite/parties/%s/members/%s", url.PathEscape(partyID), url.PathEscape(memberID)),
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

func (c *Client) Promote(ctx context.Context, partyID string, memberID string) error {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.PartyService,
		fmt.Sprintf("party/api/v1/Fortnite/parties/%s/members/%s/promote", url.PathEscape(partyID), url.PathEscape(memberID)),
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
