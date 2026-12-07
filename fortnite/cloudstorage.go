package fortnite

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) GetSystemCloudstorageConfig(ctx context.Context) (CloudstorageConfig, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteMCPService,
		"fortnite/api/cloudstorage/system/config",
	)
	if err != nil {
		return CloudstorageConfig{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return CloudstorageConfig{}, err
	}

	var data CloudstorageConfig
	if err = request.DecodeResponse(res, &data); err != nil {
		return CloudstorageConfig{}, err
	}

	return data, err
}

func (c *Client) GetUserCloudstorageConfig(ctx context.Context) (CloudstorageConfig, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteMCPService,
		"fortnite/api/cloudstorage/user/config",
	)
	if err != nil {
		return CloudstorageConfig{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return CloudstorageConfig{}, err
	}

	var data CloudstorageConfig
	if err = request.DecodeResponse(res, &data); err != nil {
		return CloudstorageConfig{}, err
	}

	return data, err
}

func (c *Client) ListSystemCloudstorage(ctx context.Context) ([]CloudstorageFilePointerSystem, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteMCPService,
		"fortnite/api/cloudstorage/system",
	)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	var data []CloudstorageFilePointerSystem
	if err = request.DecodeResponse(res, &data); err != nil {
		return nil, err
	}

	return data, err
}

func (c *Client) ListUserCloudstorage(ctx context.Context, accountID string) ([]CloudstorageFilePointerUser, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.FortniteMCPService,
		fmt.Sprintf("fortnite/api/cloudstorage/user/%s", url.PathEscape(accountID)),
	)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	var data []CloudstorageFilePointerUser
	if err = request.DecodeResponse(res, &data); err != nil {
		return nil, err
	}

	return data, err
}

func (c *Client) UpdateUserFilePointer(ctx context.Context, accountID string, filename string, shouldMigrate bool, payload UpdateUserFilePointerPayload) (CloudstorageFilePointerUser, error) {
	query := url.Values{}
	if shouldMigrate {
		query.Set("shouldMigrate", "true")
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.FortniteMCPService,
		fmt.Sprintf("fortnite/api/cloudstorage/user/%s/%s/updatePointer", url.PathEscape(accountID), url.PathEscape(filename)),
		request.WithQueryParameters(query),
		request.WithJSONBody(&payload),
	)
	if err != nil {
		return CloudstorageFilePointerUser{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return CloudstorageFilePointerUser{}, err
	}

	var data CloudstorageFilePointerUser
	if err = request.DecodeResponse(res, &data); err != nil {
		return CloudstorageFilePointerUser{}, err
	}

	return data, err
}
