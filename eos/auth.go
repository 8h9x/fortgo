package eos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) GetExchangeCode(ctx context.Context) (ExchangeResponse, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.EOSServiceAuth,
		"exchange",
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

func (c *Client) CreateDeviceCode(ctx context.Context, clientToken Token) (GetDeviceCodeResponse, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.EOSServiceAuth,
		"deviceAuthorization",
		request.WithBearerToken(clientToken.AccessToken),
		request.WithFormBody(url.Values{"prompt": {"login"}}),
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

func (c *Client) GetToken(ctx context.Context, authClient *auth.AuthClient, tokenGrant auth.TokenGrant, scope ...string) (Token, error) {
	v := url.Values{}
	if tokenGrant != nil {
		v = tokenGrant.Clone()
	}
	if len(scope) > 0 {
		v.Set("scope", strings.Join(scope, " "))
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.EOSServiceAuth,
		"token",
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

func (c *Client) GetConnectToken(ctx context.Context, authClient *auth.AuthClient, accessToken string, deploymentID string, nonce string) (ConnectToken, error) {
	if nonce == "" {
		buf := make([]byte, 16)
		if _, err := rand.Read(buf); err == nil {
			nonce = hex.EncodeToString(buf)
		} else {
			nonce = "_"
		}
	}

	v := url.Values{
		"grant_type":          {"external_auth"},
		"external_auth_type":  {"epicgames_access_token"},
		"external_auth_token": {accessToken},
		"deployment_id":       {deploymentID},
		"nonce":               {nonce},
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.EOSConnectAuthService,
		"oauth/token",
		request.WithBasicToken(authClient.Base64()),
		request.WithFormBody(v),
	)
	if err != nil {
		return ConnectToken{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return ConnectToken{}, err
	}

	var data ConnectToken
	if err = request.DecodeResponse(res, &data); err != nil {
		return ConnectToken{}, err
	}

	return data, nil
}

//func (c Client) DeviceCodeLogin(clientId string, clientSecret string, deviceCode string) (credentials UserCredentials, err error) {
//	encodedClientToken := Base64Encode(clientId + ":" + clientSecret)
//
//	headers := http.Header{}
//	headers.Set("Content-Type", "application/x-www-form-urlencoded")
//	headers.Set("Authorization", fmt.Sprint("Basic ", encodedClientToken))
//
//	v := url.Values{}
//	v.Set("grant_type", "device_code")
//	v.Set("device_code", deviceCode)
//	body := v.Encode()
//
//	resp, err := c.Request("POST", consts.EOS_AUTH+"/token", headers, body)
//	if err != nil {
//		return
//	}
//
//	res, err := request.ResponseParser[UserCredentials](resp)
//
//	return res.Body, err
//}

//func (c Client) ExchangeCodeLogin(clientId string, clientSecret string, code string) (credentials UserCredentials, err error) {
//	encodedClientToken := Base64Encode(clientId + ":" + clientSecret)
//
//	headers := http.Header{}
//	headers.Set("Content-Type", "application/x-www-form-urlencoded")
//	headers.Set("Authorization", fmt.Sprint("Basic ", encodedClientToken))
//
//	v := url.Values{}
//	v.Set("grant_type", "exchange_code")
//	v.Set("exchange_code", code)
//	v.Set("scope", "offline_access")
//	body := v.Encode()
//
//	resp, err := c.Request("POST", consts.EOS_AUTH+"/token", headers, body)
//	if err != nil {
//		return
//	}
//
//	res, err := request.ResponseParser[UserCredentials](resp)
//
//	return res.Body, err
//}
//
//func (c Client) GetClientCredentials(clientId string, clientSecret string) (credentials ClientCredentials, err error) {
//	encodedClientToken := Base64Encode(clientId + ":" + clientSecret)
//
//	headers := http.Header{}
//	headers.Set("Content-Type", "application/x-www-form-urlencoded")
//	headers.Set("Authorization", fmt.Sprint("Basic ", encodedClientToken))
//
//	v := url.Values{}
//	v.Set("grant_type", "client_credentials")
//	body := v.Encode()
//
//	resp, err := c.Request("POST", consts.EOS_AUTH+"/token", headers, body)
//	if err != nil {
//		return
//	}
//
//	res, err := request.ResponseParser[ClientCredentials](resp)
//
//	return res.Body, err
//}
//
//func (c Client) GetExchangeCode(credentials UserCredentials) (exchange Exchange, err error) {
//	headers := http.Header{}
//	headers.Set("Authorization", fmt.Sprint("Bearer ", credentials.AccessToken))
//
//	resp, err := c.Request("GET", consts.EOS_AUTH+"/exchange", headers, "")
//	if err != nil {
//		return
//	}
//
//	res, err := request.ResponseParser[Exchange](resp)
//
//	return res.Body, err
//}
//
//func (c Client) GetDeviceCode(credentials ClientCredentials) (deviceAuth DeviceAuthorization, err error) {
//	headers := http.Header{}
//	headers.Set("Content-Type", "application/x-www-form-urlencoded")
//	headers.Set("Authorization", fmt.Sprint("Bearer ", credentials.AccessToken))
//
//	v := url.Values{}
//	v.Set("prompt", "login")
//	body := v.Encode()
//
//	resp, err := c.Request("POST", consts.EOS_AUTH+"/deviceAuthorization", headers, body)
//	if err != nil {
//		return
//	}
//
//	res, err := request.ResponseParser[DeviceAuthorization](resp)
//
//	return res.Body, err
//}
//
//func (c Client) WaitForDeviceCodeAccept(clientId string, clientSecret string, deviceCode string) (credentials UserCredentials, err error) {
//	credentials, err = c.DeviceCodeLogin(clientId, clientSecret, deviceCode)
//
//	if err != nil {
//		if err.(*request.Error[EpicErrorResponse]).Raw.ErrorCode == consts.ErrorAuthorizationPending {
//			time.Sleep(10 * time.Second)
//			return c.WaitForDeviceCodeAccept(clientId, clientSecret, deviceCode)
//		}
//
//		return
//	}
//
//	return
//}
//
//func Base64Encode(s string) string {
//	return base64.StdEncoding.EncodeToString([]byte(s))
//}
