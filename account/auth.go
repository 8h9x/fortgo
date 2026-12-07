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

func (c *Client) GetDeviceAuth(accountID, deviceID string) (DeviceAuth, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/%s/deviceAuth/%s", url.PathEscape(accountID), url.PathEscape(deviceID)),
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

	return data, nil
}

func (c *Client) ListDeviceAuths(accountID string) ([]DeviceAuth, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/%s/deviceAuth", url.PathEscape(accountID)),
	)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	var data []DeviceAuth
	if err = request.DecodeResponse(res, &data); err != nil {
		return nil, err
	}

	return data, nil
}

func (c *Client) DeleteDeviceAuth(accountID, deviceID string) error {
	req, err := request.NewRequest(
		http.MethodDelete,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/%s/deviceAuth/%s", url.PathEscape(accountID), url.PathEscape(deviceID)),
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

func (c *Client) GetExchangeCode(cfg *ExchangeCodePayload) (ExchangeResponse, error) {
	query := url.Values{}
	if cfg.ConsumingClientID != "" {
		query.Set("consumingClientId", cfg.ConsumingClientID)
	}
	if cfg.CodeChallenge != "" {
		query.Set("codeChallenge", cfg.CodeChallenge)
	}
	if cfg.CodeChallengeMethod != "" {
		query.Set("codeChallengeMethod", string(cfg.CodeChallengeMethod))
	}

	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		"account/api/oauth/exchange",
		request.WithQueryParameters(query),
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

func (c *Client) DeleteDeviceCode(userCode string) error {
	req, err := request.NewRequest(
		http.MethodDelete,
		consts.AccountService,
		fmt.Sprintf("account/api/oauth/deviceAuthorization/%s", url.PathEscape(userCode)),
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

func (c *Client) KillSession(session string, killAllWithSameSource bool) error {
	query := url.Values{}
	if killAllWithSameSource {
		query.Set("killAllWithSameSource", "true")
	}

	req, err := request.NewRequest(
		http.MethodDelete,
		consts.AccountService,
		fmt.Sprintf("account/api/oauth/sessions/kill/%s", url.PathEscape(session)),
		request.WithQueryParameters(query),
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

func (c *Client) KillSessions(killType KillSessionType) error {
	query := url.Values{}
	if killType != "" {
		query.Set("killType", string(killType))
	}

	req, err := request.NewRequest(
		http.MethodDelete,
		consts.AccountService,
		"account/api/oauth/sessions/kill",
		request.WithQueryParameters(query),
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

func (c *Client) GetContinuationTokenInfo(continuationToken string) (ContinuationTokenInfo, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		fmt.Sprintf("account/api/oauth/continuationToken/%s", url.PathEscape(continuationToken)),
	)
	if err != nil {
		return ContinuationTokenInfo{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return ContinuationTokenInfo{}, err
	}

	var data ContinuationTokenInfo
	if err = request.DecodeResponse(res, &data); err != nil {
		return ContinuationTokenInfo{}, err
	}

	return data, nil
}

func (c *Client) GetTokenInfo(token string) (TokenInfoResponse, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.AccountService,
		"account/api/epicid/v1/oauth/tokenInfo",
		request.WithoutAuth(),
		request.WithFormBody(url.Values{"token": {token}}),
	)
	if err != nil {
		return TokenInfoResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return TokenInfoResponse{}, err
	}

	var data TokenInfoResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return TokenInfoResponse{}, err
	}

	return data, nil
}

func (c *Client) GetPlatformToken(accountID, externalAuthType, clientID, exchangeCode string) (PlatformTokenResponse, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.AccountService,
		fmt.Sprintf("account/api/public/account/%s/platformToken/%s/%s", url.PathEscape(accountID), url.PathEscape(externalAuthType), url.PathEscape(clientID)),
		request.WithJSONBody(&platformTokenPayload{ExchangeCode: exchangeCode}),
	)
	if err != nil {
		return PlatformTokenResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return PlatformTokenResponse{}, err
	}

	var data PlatformTokenResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return PlatformTokenResponse{}, err
	}

	return data, nil
}

func (c *Client) GetSSODomains() ([]string, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		"account/api/epicdomains/ssodomains",
		request.WithoutAuth(),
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

	return data, nil
}
