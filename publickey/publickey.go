package publickey

import (
	"context"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// RegisterKeyED25519 certifies an Ed25519 key for the authenticated account.
func (c *Client) RegisterKeyED25519(ctx context.Context, key ed25519.PublicKey) (RegisterPublicKeyResponse, error) {
	if len(key) != ed25519.PublicKeySize {
		return RegisterPublicKeyResponse{}, fmt.Errorf("publickey: invalid Ed25519 public key length %d", len(key))
	}
	return c.registerKey(ctx, "ed25519", key)
}

// RegisterKeyRSA certifies an RSA key for the authenticated account.
func (c *Client) RegisterKeyRSA(ctx context.Context, key *rsa.PublicKey) (RegisterPublicKeyResponse, error) {
	if key == nil {
		return RegisterPublicKeyResponse{}, errors.New("publickey: RSA public key is required")
	}
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return RegisterPublicKeyResponse{}, fmt.Errorf("publickey: marshal RSA public key: %w", err)
	}
	return c.registerKey(ctx, "rsa", der)
}

func (c *Client) registerKey(ctx context.Context, algorithm string, key []byte) (RegisterPublicKeyResponse, error) {
	return request.Do[RegisterPublicKeyResponse](ctx, c.HTTPClient, http.MethodPost, consts.PublicKeyService,
		"publickey/v2/publickey/",
		request.WithJSONBody(registerKeyPayload{
			Algorithm: algorithm,
			PublicKey: base64.StdEncoding.EncodeToString(key),
		}))
}
