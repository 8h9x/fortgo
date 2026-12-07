package friends

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) GetExternalSettings(ctx context.Context, accountID string, source ExternalSource) (ExternalSourcesSettings, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/settings/externalSources/%s", url.PathEscape(accountID), url.PathEscape(string(source))),
	)
	if err != nil {
		return ExternalSourcesSettings{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return ExternalSourcesSettings{}, err
	}

	var data ExternalSourcesSettings
	if err = request.DecodeResponse(res, &data); err != nil {
		return ExternalSourcesSettings{}, err
	}

	return data, err
}

func (c *Client) SetExternalSettings(ctx context.Context, accountID string, source ExternalSource, doNotShowLinkingProposal bool) (ExternalSourcesSettings, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPut,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/settings/externalSources/%s", url.PathEscape(accountID), url.PathEscape(string(source))),
		request.WithJSONBody(&ExternalSourcesSettings{doNotShowLinkingProposal}),
	)
	if err != nil {
		return ExternalSourcesSettings{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return ExternalSourcesSettings{}, err
	}

	var data ExternalSourcesSettings
	if err = request.DecodeResponse(res, &data); err != nil {
		return ExternalSourcesSettings{}, err
	}

	return data, err
}

func (c *Client) GetPrivacySettings(ctx context.Context, accountID string) (FriendsPrivacySettings, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/settings", url.PathEscape(accountID)),
	)
	if err != nil {
		return FriendsPrivacySettings{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return FriendsPrivacySettings{}, err
	}

	var data FriendsPrivacySettings
	if err = request.DecodeResponse(res, &data); err != nil {
		return FriendsPrivacySettings{}, err
	}

	return data, err
}

func (c *Client) SetPrivacySettings(ctx context.Context, accountID string, acceptInvites PrivacySettingAcceptInvites, mutualPrivacy PrivacySettingMutualPrivacy) (FriendsPrivacySettings, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPatch,
		consts.FriendsService,
		fmt.Sprintf("friends/api/v1/%s/settings", url.PathEscape(accountID)),
		request.WithJSONBody(&FriendsPrivacySettings{acceptInvites, mutualPrivacy}),
	)
	if err != nil {
		return FriendsPrivacySettings{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return FriendsPrivacySettings{}, err
	}

	var data FriendsPrivacySettings
	if err = request.DecodeResponse(res, &data); err != nil {
		return FriendsPrivacySettings{}, err
	}

	return data, err
}
