package fulfillment

import (
	"context"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// RedeemCodeForAccount redeems a code for an Epic Games account.
func (c *Client) RedeemCodeForAccount(ctx context.Context, accountID, code string) (RedeemCodeResponse, error) {
	return request.Do[RedeemCodeResponse](ctx, c.HTTPClient, http.MethodPost, consts.FulfillmentService,
		request.Path("fulfillment/api/public/accounts/%s/codes/%s", accountID, code))
}

// RedeemCodeForIdentity redeems a code for an identity.
func (c *Client) RedeemCodeForIdentity(ctx context.Context, identityID, code string) (RedeemCodeResponse, error) {
	return request.Do[RedeemCodeResponse](ctx, c.HTTPClient, http.MethodPost, consts.FulfillmentService,
		request.Path("fulfillment/api/public/identities/%s/codes/%s", identityID, code))
}
