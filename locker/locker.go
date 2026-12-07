package locker

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) ChangeCompanionName(ctx context.Context, accountID string, cosmeticItemID string, companionName string) error {
	payload := &ChangeCompanionNamePayload{cosmeticItemID, companionName}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPatch,
		consts.FortniteLockerService,
		fmt.Sprintf("api/locker/v4/%s/account/%s/companion-name", consts.DeploymentIDLiveFN, url.PathEscape(accountID)),
		request.WithJSONBody(payload),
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

func (c *Client) FetchCosmeticData(ctx context.Context, accountID string, limit uint8, nextToken string) (CosmeticData, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(int(limit)))
	}
	if nextToken != "" {
		query.Set("nextToken", nextToken)
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteLockerService,
		fmt.Sprintf("api/locker/v4/%s/account/%s/cosmetic-data", consts.DeploymentIDLiveFN, url.PathEscape(accountID)),
		request.WithQueryParameters(query),
	)
	if err != nil {
		return CosmeticData{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return CosmeticData{}, err
	}

	var data CosmeticData
	if err = request.DecodeResponse(res, &data); err != nil {
		return CosmeticData{}, err
	}

	return data, err
}

func (c *Client) FetchCosmeticUsage(ctx context.Context, accountID string) (CosmeticUsageResponse, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteLockerService,
		fmt.Sprintf("api/locker/v4/%s/account/%s/cosmetic-usage", consts.DeploymentIDLiveFN, url.PathEscape(accountID)),
	)
	if err != nil {
		return CosmeticUsageResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return CosmeticUsageResponse{}, err
	}

	var data CosmeticUsageResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return CosmeticUsageResponse{}, err
	}

	return data, err
}

func (c *Client) LockInImmutableItem(ctx context.Context, accountID string, templateID string, itemGUID string, variants map[string]CosmeticItemVariant) error {
	payload := &LockInImmutableItemPayload{variants}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.FortniteLockerService,
		fmt.Sprintf("api/locker/v4/%s/account/%s/lock-in-immutable-item/%s", consts.DeploymentIDLiveFN, url.PathEscape(accountID), url.PathEscape(templateID+":"+itemGUID)),
		request.WithJSONBody(payload),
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

func (c *Client) QueryItems(ctx context.Context, accountID string) (LockerItems, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteLockerService,
		fmt.Sprintf("api/locker/v4/%s/account/%s/items", consts.DeploymentIDLiveFN, url.PathEscape(accountID)),
	)
	if err != nil {
		return LockerItems{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return LockerItems{}, err
	}

	var data LockerItems
	if err = request.DecodeResponse(res, &data); err != nil {
		return LockerItems{}, err
	}

	return data, err
}

func (c *Client) UpdateActiveLoadoutGroup(ctx context.Context, accountID string, payload UpdateActiveLockerLoadoutPayload) (ActiveLoadoutGroup, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPut,
		consts.FortniteLockerService,
		fmt.Sprintf("api/locker/v4/%s/account/%s/active-loadout-group", consts.DeploymentIDLiveFN, url.PathEscape(accountID)),
		request.WithJSONBody(payload),
	)
	if err != nil {
		return ActiveLoadoutGroup{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return ActiveLoadoutGroup{}, err
	}

	var data ActiveLoadoutGroup
	if err = request.DecodeResponse(res, &data); err != nil {
		return ActiveLoadoutGroup{}, err
	}

	return data, err
}
