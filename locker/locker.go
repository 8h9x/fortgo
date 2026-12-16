package locker

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// QueryItems returns the active loadout group and all presets of an account.
func (c *Client) QueryItems(ctx context.Context, accountID string) (LockerItems, error) {
	return request.Do[LockerItems](ctx, c.HTTPClient, http.MethodGet, consts.FortniteLockerService,
		request.Path("api/locker/v4/%s/account/%s/items", c.deploymentID(), accountID))
}

// UpdateActiveLoadoutGroup equips cosmetics.
func (c *Client) UpdateActiveLoadoutGroup(ctx context.Context, accountID string, payload UpdateActiveLockerLoadoutPayload) (ActiveLoadoutGroup, error) {
	return request.Do[ActiveLoadoutGroup](ctx, c.HTTPClient, http.MethodPut, consts.FortniteLockerService,
		request.Path("api/locker/v4/%s/account/%s/active-loadout-group", c.deploymentID(), accountID),
		request.WithJSONBody(payload))
}

// FetchCosmeticData returns a page of owned cosmetics. limit may be zero to
// use the default, and nextToken is empty for the first page.
func (c *Client) FetchCosmeticData(ctx context.Context, accountID string, limit uint8, nextToken string) (CosmeticData, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(int(limit)))
	}
	if nextToken != "" {
		query.Set("nextToken", nextToken)
	}
	return request.Do[CosmeticData](ctx, c.HTTPClient, http.MethodGet, consts.FortniteLockerService,
		request.Path("api/locker/v4/%s/account/%s/cosmetic-data", c.deploymentID(), accountID),
		request.WithQueryParameters(query))
}

// FetchCosmeticUsage returns how often and when cosmetics were last used.
func (c *Client) FetchCosmeticUsage(ctx context.Context, accountID string) (CosmeticUsageResponse, error) {
	return request.Do[CosmeticUsageResponse](ctx, c.HTTPClient, http.MethodGet, consts.FortniteLockerService,
		request.Path("api/locker/v4/%s/account/%s/cosmetic-usage", c.deploymentID(), accountID))
}

// ChangeCompanionName renames a companion.
func (c *Client) ChangeCompanionName(ctx context.Context, accountID, cosmeticItemID, companionName string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPatch, consts.FortniteLockerService,
		request.Path("api/locker/v4/%s/account/%s/companion-name", c.deploymentID(), accountID),
		request.WithJSONBody(ChangeCompanionNamePayload{
			CosmeticItemID: cosmeticItemID,
			CompanionName:  companionName,
		}))
}

// LockInImmutableItem permanently sets the variants of an item.
func (c *Client) LockInImmutableItem(ctx context.Context, accountID, templateID, itemGUID string, variants map[string]CosmeticItemVariant) error {
	if variants == nil {
		variants = map[string]CosmeticItemVariant{}
	}
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.FortniteLockerService,
		request.Path("api/locker/v4/%s/account/%s/lock-in-immutable-item/%s", c.deploymentID(), accountID, templateID+":"+itemGUID),
		request.WithJSONBody(LockInImmutableItemPayload{Variants: variants}))
}
