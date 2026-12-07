package account

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) CreateDeviceAuth(accountId string) (DeviceAuth, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/%s/deviceAuth", url.PathEscape(accountId)),
	)
	if err != nil {
		return DeviceAuth{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return DeviceAuth{}, err
	}

	var data DeviceAuth
	if err = request.DecodeResponse(res, &data); err != nil {
		return DeviceAuth{}, err
	}

	return data, err
}

func (c *Client) GetExchangeCode() (ExchangeResponse, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		"account/api/oauth/exchange",
	)
	if err != nil {
		return ExchangeResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return ExchangeResponse{}, err
	}

	var data ExchangeResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return ExchangeResponse{}, err
	}

	return data, err
}

func (c *Client) CreateDeviceCode(clientToken Token) (GetDeviceCodeResponse, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.AccountService,
		"account/api/oauth/deviceAuthorization",
		request.WithBearerToken(clientToken.AccessToken),
	)
	if err != nil {
		return GetDeviceCodeResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return GetDeviceCodeResponse{}, err
	}

	var data GetDeviceCodeResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return GetDeviceCodeResponse{}, err
	}

	return data, err
}

func (c *Client) GetToken(authClient *AuthClient, tokenGrant TokenGrant, tokenType TokenType) (Token, error) {
	v := url.Values{}
	if tokenGrant != nil {
		v = tokenGrant.Clone()
	}
	if tokenType != "" {
		v.Set("token_type", string(tokenType))
	}

	req, err := request.NewRequest(
		http.MethodPost,
		consts.AccountService,
		"account/api/oauth/token",
		request.WithBasicToken(authClient.Base64()),
		request.WithFormBody(v),
	)
	if err != nil {
		return Token{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return Token{}, err
	}

	var data Token
	if err = request.DecodeResponse(res, &data); err != nil {
		return Token{}, err
	}

	return data, err
}

func (c *Client) VerifyToken(includePerms bool) (VerifyTokenResponse, error) {
	v := url.Values{}

	if includePerms {
		v.Set("includePerms", "true")
	}

	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		"account/api/oauth/verify",
		request.WithQueryParameters(v),
	)
	if err != nil {
		return VerifyTokenResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return VerifyTokenResponse{}, err
	}

	var data VerifyTokenResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return VerifyTokenResponse{}, err
	}

	return data, err
}
