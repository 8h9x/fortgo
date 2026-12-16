package account

import (
	"context"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// GetPublicKey returns the key that EG1 tokens with the given key ID are signed with.
func (c *Client) GetPublicKey(ctx context.Context, thumbprint string) (GetPublicKeyResponse, error) {
	return request.Do[GetPublicKeyResponse](ctx, c.HTTPClient, http.MethodGet, consts.AccountService,
		request.Path("account/api/publickeys/%s", thumbprint),
		request.WithoutAuth())
}

// GetEpicIDPublicKeys returns the keys that epic_id tokens are signed with.
func (c *Client) GetEpicIDPublicKeys(ctx context.Context) (JWKSResponse, error) {
	return request.Do[JWKSResponse](ctx, c.HTTPClient, http.MethodGet, consts.EOSServiceAuth,
		".well-known/jwks.json",
		request.WithoutAuth())
}
