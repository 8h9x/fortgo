package links

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// LatestVersion selects the currently active version of a mnemonic.
const LatestVersion = -1

func versionQuery(version int) url.Values {
	query := url.Values{}
	if version > 0 {
		query.Set("v", strconv.Itoa(version))
	}
	return query
}

func mnemonicQuery(mnemonicType MnemonicType, version int) url.Values {
	query := versionQuery(version)
	if mnemonicType != "" {
		query.Set("type", string(mnemonicType))
	}
	return query
}

// GetMnemonicInfo returns a version of a mnemonic, or the active one if
// version is [LatestVersion]. mnemonicType may be empty.
func (c *Client) GetMnemonicInfo(ctx context.Context, namespace Namespace, mnemonic string, mnemonicType MnemonicType, version int) (MnemonicData, error) {
	return request.Do[MnemonicData](ctx, c.HTTPClient, http.MethodGet, consts.LinksService,
		request.Path("links/api/%s/mnemonic/%s", string(namespace), mnemonic),
		request.WithQueryParameters(mnemonicQuery(mnemonicType, version)))
}

// GetMnemonicInfoWithActivationHistory is like [Client.GetMnemonicInfo], but
// includes when each version was activated.
func (c *Client) GetMnemonicInfoWithActivationHistory(ctx context.Context, namespace Namespace, mnemonic string, mnemonicType MnemonicType, version int) (MnemonicDataWithActivationHistory, error) {
	query := mnemonicQuery(mnemonicType, version)
	query.Set("includeActivationHistory", "true")
	return request.Do[MnemonicDataWithActivationHistory](ctx, c.HTTPClient, http.MethodGet, consts.LinksService,
		request.Path("links/api/%s/mnemonic/%s", string(namespace), mnemonic),
		request.WithQueryParameters(query))
}

// GetMnemonicVersions returns every version of a mnemonic.
func (c *Client) GetMnemonicVersions(ctx context.Context, namespace Namespace, mnemonic string) ([]MnemonicData, error) {
	return request.Do[[]MnemonicData](ctx, c.HTTPClient, http.MethodGet, consts.LinksService,
		request.Path("links/api/%s/mnemonic/%s/all", string(namespace), mnemonic))
}

// GetRelatedMnemonics returns a mnemonic together with its parents and children.
// Use [LatestVersion] for the currently active version.
func (c *Client) GetRelatedMnemonics(ctx context.Context, namespace Namespace, mnemonic string, version int) (GetRelatedMnemonicsResponse, error) {
	return request.Do[GetRelatedMnemonicsResponse](ctx, c.HTTPClient, http.MethodGet, consts.LinksService,
		request.Path("links/api/%s/mnemonic/%s/related", string(namespace), mnemonic),
		request.WithQueryParameters(versionQuery(version)))
}

// GetMnemonicInfoBulk returns several mnemonics at once. If ignoreFailures is
// set, unknown mnemonics are omitted instead of failing the request.
func (c *Client) GetMnemonicInfoBulk(ctx context.Context, namespace Namespace, mnemonics []GetMnemonicInfoBulkPayload, ignoreFailures bool) ([]MnemonicData, error) {
	if len(mnemonics) == 0 {
		return nil, nil
	}
	query := url.Values{}
	if ignoreFailures {
		query.Set("ignoreFailures", "true")
	}
	return request.Do[[]MnemonicData](ctx, c.HTTPClient, http.MethodPost, consts.LinksService,
		request.Path("links/api/%s/mnemonic", string(namespace)),
		request.WithQueryParameters(query),
		request.WithJSONBody(mnemonics))
}

// CreateUserMnemonic publishes a new mnemonic.
func (c *Client) CreateUserMnemonic(ctx context.Context, namespace Namespace, accountID string, payload CreateUserMnemonicPayload) (MnemonicDataWithActivationHistory, error) {
	return request.Do[MnemonicDataWithActivationHistory](ctx, c.HTTPClient, http.MethodPost, consts.LinksService,
		request.Path("links/api/%s/author/%s", string(namespace), accountID),
		request.WithJSONBody(payload))
}

// GetUserMnemonics returns every mnemonic accountID has published.
func (c *Client) GetUserMnemonics(ctx context.Context, namespace Namespace, accountID string) ([]MnemonicData, error) {
	return request.Do[[]MnemonicData](ctx, c.HTTPClient, http.MethodGet, consts.LinksService,
		request.Path("links/api/%s/author/%s", string(namespace), accountID))
}

// ActivateUserMnemonic makes version the active version of a mnemonic.
func (c *Client) ActivateUserMnemonic(ctx context.Context, namespace Namespace, accountID, mnemonic string, version int) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPut, consts.LinksService,
		request.Path("links/api/%s/author/%s/%s/%s/activate", string(namespace), accountID, mnemonic, strconv.Itoa(version)))
}
