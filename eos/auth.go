package eos

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// GetExchangeCode creates a code that logs into the same account using another
// auth client.
func (c *Client) GetExchangeCode(ctx context.Context) (ExchangeResponse, error) {
	return request.Do[ExchangeResponse](ctx, c.HTTPClient, http.MethodGet, consts.EOSServiceAuth, "exchange")
}

// CreateDeviceCode starts a device code login. clientToken is a token obtained
// using [auth.TokenGrantClientCredentials].
func (c *Client) CreateDeviceCode(ctx context.Context, clientToken Token) (GetDeviceCodeResponse, error) {
	return request.Do[GetDeviceCodeResponse](ctx, c.HTTPClient, http.MethodPost, consts.EOSServiceAuth,
		"deviceAuthorization",
		request.WithBearerToken(clientToken.AccessToken),
		request.WithFormBody(url.Values{"prompt": {"login"}}))
}

func cloneGrant(tokenGrant auth.TokenGrant) url.Values {
	if tokenGrant == nil {
		return url.Values{}
	}
	return tokenGrant.Clone()
}

// GetToken exchanges tokenGrant for a token.
func (c *Client) GetToken(ctx context.Context, authClient *auth.AuthClient, tokenGrant auth.TokenGrant, scope ...string) (Token, error) {
	if authClient == nil {
		return Token{}, errors.New("eos: auth client is required")
	}
	form := cloneGrant(tokenGrant)
	if len(scope) > 0 {
		form.Set("scope", strings.Join(scope, " "))
	}
	return c.postToken(ctx, authClient, form)
}

func (c *Client) postToken(ctx context.Context, authClient *auth.AuthClient, form url.Values) (Token, error) {
	return request.Do[Token](ctx, c.HTTPClient, http.MethodPost, consts.EOSServiceAuth,
		"token",
		request.WithBasicToken(authClient.Base64()),
		request.WithFormBody(form))
}

// GetDeploymentToken is like [Client.GetToken], but returns an epic_id token
// for a deployment. EOS Connect and the social services require one.
func (c *Client) GetDeploymentToken(ctx context.Context, authClient *auth.AuthClient, tokenGrant auth.TokenGrant, deploymentID string) (Token, error) {
	if authClient == nil {
		return Token{}, errors.New("eos: auth client is required")
	}
	form := cloneGrant(tokenGrant)
	form.Set("token_type", string(auth.TokenTypeEpicID))
	form.Set("deployment_id", deploymentID)
	return c.postToken(ctx, authClient, form)
}

// RevokeToken invalidates an access or refresh token.
func (c *Client) RevokeToken(ctx context.Context, token string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSServiceAuth,
		"revoke",
		request.WithoutAuth(),
		request.WithFormBody(url.Values{"token": {token}}))
}

// GetConnectToken exchanges an account's access token for an EOS Connect one,
// which game services such as the locker require. An empty nonce is replaced
// by a random one.
func (c *Client) GetConnectToken(ctx context.Context, authClient *auth.AuthClient, accessToken, deploymentID, nonce string) (ConnectToken, error) {
	if authClient == nil {
		return ConnectToken{}, errors.New("eos: auth client is required")
	}
	form := auth.TokenGrantExternalAuth("epicgames_access_token", accessToken)
	form.Set("deployment_id", deploymentID)
	form.Set("nonce", cmp.Or(nonce, rand.Text()))
	return request.Do[ConnectToken](ctx, c.HTTPClient, http.MethodPost, consts.EOSConnectAuthService,
		"oauth/token",
		request.WithBasicToken(authClient.Base64()),
		request.WithFormBody(form))
}
