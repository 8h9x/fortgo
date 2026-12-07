package publickey

import (
	"context"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) RegisterKeyED25519(ctx context.Context, key ed25519.PublicKey) (RegisterPublicKeyResponse, error) {
	return c.registerKey(ctx, "ed25519", base64.StdEncoding.EncodeToString(key))
}

func (c *Client) RegisterKeyRSA(ctx context.Context, key *rsa.PublicKey) (RegisterPublicKeyResponse, error) {
	pubKeyBytes, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return RegisterPublicKeyResponse{}, err
	}
	return c.registerKey(ctx, "rsa", base64.StdEncoding.EncodeToString(pubKeyBytes))
}

func (c *Client) registerKey(ctx context.Context, algorithm, publicKey string) (RegisterPublicKeyResponse, error) {
	payload := registerKeyPayload{
		Algorithm: algorithm,
		PublicKey: publicKey,
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.PublicKeyService,
		"publickey/v2/publickey/",
		request.WithJSONBody(payload),
	)
	if err != nil {
		return RegisterPublicKeyResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return RegisterPublicKeyResponse{}, err
	}

	var data RegisterPublicKeyResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return RegisterPublicKeyResponse{}, err
	}

	return data, err
}
