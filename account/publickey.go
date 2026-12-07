package account

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) GetPublicKey(thumbprint string) (GetPublicKeyResponse, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.AccountService,
		fmt.Sprintf("account/api/publickeys/%s", url.PathEscape(thumbprint)),
		request.WithoutAuth(),
	)
	if err != nil {
		return GetPublicKeyResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return GetPublicKeyResponse{}, err
	}

	var data GetPublicKeyResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return GetPublicKeyResponse{}, err
	}

	return data, err
}

func (c *Client) GetEpicIDPublicKeys() (JWKSResponse, error) {
	req, err := request.NewRequest(
		http.MethodGet,
		consts.EOSServiceAuth,
		".well-known/jwks.json",
		request.WithoutAuth(),
	)
	if err != nil {
		return JWKSResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return JWKSResponse{}, err
	}

	var data JWKSResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return JWKSResponse{}, err
	}

	return data, nil
}
