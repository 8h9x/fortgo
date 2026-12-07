package fulfillment

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) RedeemCodeForAccount(accountID string, code string) (RedeemCodeResponse, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.FulfillmentService,
		fmt.Sprintf("fulfillment/api/public/accounts/%s/codes/%s", url.PathEscape(accountID), url.PathEscape(code)),
	)
	if err != nil {
		return RedeemCodeResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return RedeemCodeResponse{}, err
	}

	var data RedeemCodeResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return RedeemCodeResponse{}, err
	}

	return data, err
}

func (c *Client) RedeemCodeForIdentity(identityID string, code string) (RedeemCodeResponse, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.FulfillmentService,
		fmt.Sprintf("fulfillment/api/public/identities/%s/codes/%s", url.PathEscape(identityID), url.PathEscape(code)),
	)
	if err != nil {
		return RedeemCodeResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return RedeemCodeResponse{}, err
	}

	var data RedeemCodeResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return RedeemCodeResponse{}, err
	}

	return data, err
}
