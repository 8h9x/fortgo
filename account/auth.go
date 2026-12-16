package account

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// CreateDeviceAuth creates credentials for [auth.TokenGrantDeviceAuth]. The
// secret is only ever part of this response.
func (c *Client) CreateDeviceAuth(ctx context.Context, accountID string) (DeviceAuth, error) {
	return request.Do[DeviceAuth](ctx, c.HTTPClient, http.MethodPost, consts.AccountService,
		request.Path("account/api/public/account/%s/deviceAuth", accountID))
}

func (c *Client) GetDeviceAuth(ctx context.Context, accountID, deviceID string) (DeviceAuth, error) {
	return request.Do[DeviceAuth](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		request.Path("account/api/public/account/%s/deviceAuth/%s", accountID, deviceID))
}

func (c *Client) ListDeviceAuths(ctx context.Context, accountID string) ([]DeviceAuth, error) {
	return request.Do[[]DeviceAuth](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		request.Path("account/api/public/account/%s/deviceAuth", accountID))
}

func (c *Client) DeleteDeviceAuth(ctx context.Context, accountID, deviceID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.AccountService,
		request.Path("account/api/public/account/%s/deviceAuth/%s", accountID, deviceID))
}

// GetExchangeCode creates a code that logs into the same account using another
// auth client. cfg may be nil.
func (c *Client) GetExchangeCode(ctx context.Context, cfg *ExchangeCodePayload) (ExchangeResponse, error) {
	query := url.Values{}
	if cfg != nil {
		if cfg.ConsumingClientID != "" {
			query.Set("consumingClientId", cfg.ConsumingClientID)
		}
		if cfg.CodeChallenge != "" {
			query.Set("codeChallenge", cfg.CodeChallenge)
		}
		if cfg.CodeChallengeMethod != "" {
			query.Set("codeChallengeMethod", string(cfg.CodeChallengeMethod))
		}
	}
	return request.Do[ExchangeResponse](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		"account/api/oauth/exchange",
		request.WithQueryParameters(query))
}

// CreateDeviceCode starts a device code login. clientToken is a token obtained
// using [auth.TokenGrantClientCredentials].
func (c *Client) CreateDeviceCode(ctx context.Context, clientToken Token) (GetDeviceCodeResponse, error) {
	return request.Do[GetDeviceCodeResponse](ctx, c.HTTPClient, http.MethodPost, consts.AccountService,
		"account/api/oauth/deviceAuthorization",
		request.WithBearerToken(clientToken.AccessToken))
}

func (c *Client) DeleteDeviceCode(ctx context.Context, userCode string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.AccountService,
		request.Path("account/api/oauth/deviceAuthorization/%s", userCode))
}

// GetToken exchanges tokenGrant for a token.
func (c *Client) GetToken(ctx context.Context, authClient *auth.AuthClient, tokenGrant auth.TokenGrant, tokenType auth.TokenType) (Token, error) {
	if authClient == nil {
		return Token{}, errors.New("account: auth client is required")
	}
	form := url.Values{}
	if tokenGrant != nil {
		form = tokenGrant.Clone()
	}
	if tokenType != "" {
		form.Set("token_type", string(tokenType))
	}
	return request.Do[Token](ctx, c.HTTPClient, http.MethodPost, consts.AccountService,
		"account/api/oauth/token",
		request.WithBasicToken(authClient.Base64()),
		request.WithFormBody(form))
}

// VerifyToken returns details about the token the client is authorized with.
func (c *Client) VerifyToken(ctx context.Context, includePerms bool) (VerifyTokenResponse, error) {
	query := url.Values{}
	if includePerms {
		query.Set("includePerms", "true")
	}
	return request.Do[VerifyTokenResponse](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		"account/api/oauth/verify",
		request.WithQueryParameters(query))
}

// KillSession revokes the session that the given access token belongs to.
func (c *Client) KillSession(ctx context.Context, accessToken string, killAllWithSameSource bool) error {
	query := url.Values{}
	if killAllWithSameSource {
		query.Set("killAllWithSameSource", "true")
	}
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.AccountService,
		request.Path("account/api/oauth/sessions/kill/%s", accessToken),
		request.WithBearerToken(accessToken),
		request.WithQueryParameters(query))
}

// KillSessions revokes several sessions of the authenticated account.
func (c *Client) KillSessions(ctx context.Context, killType KillSessionType) error {
	query := url.Values{}
	if killType != "" {
		query.Set("killType", string(killType))
	}
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.AccountService,
		"account/api/oauth/sessions/kill",
		request.WithQueryParameters(query))
}

func (c *Client) GetContinuationTokenInfo(ctx context.Context, continuationToken string) (ContinuationTokenInfo, error) {
	return request.Do[ContinuationTokenInfo](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		request.Path("account/api/oauth/continuationToken/%s", continuationToken))
}

func (c *Client) GetTokenInfo(ctx context.Context, token string) (TokenInfoResponse, error) {
	return request.Do[TokenInfoResponse](ctx, c.HTTPClient, http.MethodPost, consts.AccountService,
		"account/api/epicid/v1/oauth/tokenInfo",
		request.WithoutAuth(),
		request.WithFormBody(url.Values{"token": {token}}))
}

func (c *Client) GetPlatformToken(ctx context.Context, accountID, externalAuthType, clientID, exchangeCode string) (PlatformTokenResponse, error) {
	return request.Do[PlatformTokenResponse](ctx, c.HTTPClient, http.MethodPost, consts.AccountService,
		request.Path("account/api/public/account/%s/platformToken/%s/%s", accountID, externalAuthType, clientID),
		request.WithJSONBody(platformTokenPayload{ExchangeCode: exchangeCode}))
}

func (c *Client) GetSSODomains(ctx context.Context) ([]string, error) {
	return request.Do[[]string](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		"account/api/epicdomains/ssodomains",
		request.WithoutAuth())
}
