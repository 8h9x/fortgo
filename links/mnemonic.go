package links

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func getMnemonicInfoRaw[T MnemonicData | MnemonicDataWithActivationHistory](ctx context.Context, httpClient *http.Client, namespace Namespace, mnemonic string, mnemonicType MnemonicType, version int) (T, error) {
	includeActivationHistory := false

	var data T
	switch any(data).(type) {
	case MnemonicDataWithActivationHistory:
		includeActivationHistory = true
	}

	query := url.Values{}
	if mnemonicType != "" {
		query.Set("type", string(mnemonicType))
	}
	if version != -1 {
		query.Set("v", strconv.Itoa(version))
	}
	if includeActivationHistory {
		query.Set("includeActivationHistory", "true")
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.LinksService,
		fmt.Sprintf("links/api/%s/mnemonic/%s", url.PathEscape(string(namespace)), url.PathEscape(mnemonic)),
		request.WithQueryParameters(query),
	)
	if err != nil {
		return data, err
	}

	res, err := httpClient.Do(req)
	if err != nil {
		return data, err
	}

	if err = request.DecodeResponse(res, &data); err != nil {
		return data, err
	}

	return data, err
}

// GetMnemonicInfo fetches information about provided mnemonic on the namespace given a matching mnemonicType,
// set version to '-1' in order to fetch latest
func (c *Client) GetMnemonicInfo(ctx context.Context, namespace Namespace, mnemonic string, mnemonicType MnemonicType, version int) (MnemonicData, error) {
	return getMnemonicInfoRaw[MnemonicData](ctx, c.HTTPClient, namespace, mnemonic, mnemonicType, version)
}

// GetMnemonicInfoWithActivationHistory fetches information with activation history and extended metadata about provided mnemonic on the namespace given a matching mnemonicType,
// set version to '-1' in order to fetch latest
func (c *Client) GetMnemonicInfoWithActivationHistory(ctx context.Context, namespace Namespace, mnemonic string, mnemonicType MnemonicType, version int) (MnemonicDataWithActivationHistory, error) {
	return getMnemonicInfoRaw[MnemonicDataWithActivationHistory](ctx, c.HTTPClient, namespace, mnemonic, mnemonicType, version)
}

func (c *Client) GetRelatedMnemonics(ctx context.Context, namespace Namespace, mnemonic string, version int) (GetRelatedMnemonicsResponse, error) {
	query := url.Values{}
	if version != -1 {
		query.Set("v", strconv.Itoa(version))
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.LinksService,
		fmt.Sprintf("links/api/%s/mnemonic/%s/related", url.PathEscape(string(namespace)), url.PathEscape(mnemonic)),
		request.WithQueryParameters(query),
	)
	if err != nil {
		return GetRelatedMnemonicsResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return GetRelatedMnemonicsResponse{}, err
	}

	var data GetRelatedMnemonicsResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return GetRelatedMnemonicsResponse{}, err
	}

	return data, err
}

func (c *Client) GetMnemonicInfoBulk(ctx context.Context, namespace Namespace, mnemonics []GetMnemonicInfoBulkPayload, ignoreFailures bool) ([]MnemonicData, error) {
	query := url.Values{}
	if ignoreFailures {
		query.Set("ignoreFailures", "true")
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.LinksService,
		fmt.Sprintf("links/api/%s/mnemonic", url.PathEscape(string(namespace))),
		request.WithQueryParameters(query),
		request.WithJSONBody(&mnemonics),
	)
	if err != nil {
		return []MnemonicData{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return []MnemonicData{}, err
	}

	var data []MnemonicData
	if err = request.DecodeResponse(res, &data); err != nil {
		return []MnemonicData{}, err
	}

	return data, err
}
