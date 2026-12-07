package account

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) GetUserByID(accountID string) (GetUserResponseExtended, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/%s", url.PathEscape(accountID)),
	)
	if err != nil {
		return GetUserResponseExtended{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return GetUserResponseExtended{}, err
	}

	var data GetUserResponseExtended
	if err = request.DecodeResponse(res, &data); err != nil {
		return GetUserResponseExtended{}, err
	}

	return data, err
}

func (c *Client) GetUsersByIDBulk(accountIDs []string) ([]GetUserResponse, error) {
	query := url.Values{}
	for _, accountID := range accountIDs {
		query.Add("accountId", accountID)
	}

	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		"account/api/public/account",
		request.WithQueryParameters(query),
	)
	if err != nil {
		return []GetUserResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []GetUserResponse{}, err
	}

	var data []GetUserResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return []GetUserResponse{}, err
	}

	return data, err
}

func (c *Client) GetUserByDisplayName(displayName string) (GetUserResponse, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/displayName/%s", url.PathEscape(displayName)),
	)
	if err != nil {
		return GetUserResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return GetUserResponse{}, err
	}

	var data GetUserResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return GetUserResponse{}, err
	}

	return data, err
}

func (c *Client) GetUserByExternalDisplayName(externalAuthType ExternalAuthType, displayName string, caseInsensitive bool) ([]GetUserResponse, error) {
	v := url.Values{}

	if caseInsensitive {
		v.Set("caseInsensitive", "true")
	}

	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/lookup/externalAuth/%s/displayName/%s", url.PathEscape(string(externalAuthType)), url.PathEscape(displayName)),
		request.WithQueryParameters(v),
	)
	if err != nil {
		return []GetUserResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []GetUserResponse{}, err
	}

	var data []GetUserResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return []GetUserResponse{}, err
	}

	return data, err
}

func (c *Client) GetUsersByExternalDisplayNameBulk(externalAuthType ExternalAuthType, displayNames []string) (map[string][]ExternalAuth, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.AccountService,
		"account/api/public/account/lookup/externalDisplayName",
		request.WithJSONBody(&getUsersByExternalDisplayNameBulkPayload{externalAuthType, displayNames}),
	)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	var data map[string][]ExternalAuth
	if err = request.DecodeResponse(res, &data); err != nil {
		return nil, err
	}

	return data, err
}

func (c *Client) GetUsersByExternalIDBulk(externalAuthType ExternalAuthType, ids []string) (map[string]ExternalAuth, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.AccountService,
		"account/api/public/account/lookup/externalId",
		request.WithJSONBody(&getUsersByExternalIDBulkPayload{externalAuthType, ids}),
	)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	var data map[string]ExternalAuth
	if err = request.DecodeResponse(res, &data); err != nil {
		return nil, err
	}

	return data, err
}
