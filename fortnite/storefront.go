package fortnite

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// CatalogPrice is the price of an offer in one currency.
type CatalogPrice struct {
	CurrencyType        string    `json:"currencyType"`
	CurrencySubType     string    `json:"currencySubType"`
	RegularPrice        int       `json:"regularPrice"`
	DynamicRegularPrice int       `json:"dynamicRegularPrice"`
	FinalPrice          int       `json:"finalPrice"`
	BasePrice           int       `json:"basePrice"`
	SaleExpiration      time.Time `json:"saleExpiration"`
}

// CatalogRequirement must be met to purchase an offer.
type CatalogRequirement struct {
	RequirementType string `json:"requirementType"`
	RequiredID      string `json:"requiredId"`
	MinQuantity     int    `json:"minQuantity"`
}

// CatalogGiftInfo tells whether an offer can be gifted.
type CatalogGiftInfo struct {
	Enabled                 bool                 `json:"bIsEnabled"`
	ForcedGiftBoxTemplateID string               `json:"forcedGiftBoxTemplateId"`
	PurchaseRequirements    []CatalogRequirement `json:"purchaseRequirements"`
	GiftRecordIDs           []string             `json:"giftRecordIds"`
}

// CatalogItemGrant is an item that is part of an offer.
type CatalogItemGrant struct {
	TemplateID string `json:"templateId"`
	Quantity   int    `json:"quantity"`
}

// CatalogEntry is an offer that can be purchased.
type CatalogEntry struct {
	OfferID              string               `json:"offerId"`
	DevName              string               `json:"devName"`
	OfferType            string               `json:"offerType"`
	Title                string               `json:"title"`
	ShortDescription     string               `json:"shortDescription"`
	Description          string               `json:"description"`
	DisplayAssetPath     string               `json:"displayAssetPath"`
	Prices               []CatalogPrice       `json:"prices"`
	Categories           []string             `json:"categories"`
	FulfillmentIDs       []string             `json:"fulfillmentIds"`
	DailyLimit           int                  `json:"dailyLimit"` // -1 if unlimited
	WeeklyLimit          int                  `json:"weeklyLimit"`
	MonthlyLimit         int                  `json:"monthlyLimit"`
	Meta                 map[string]string    `json:"meta"`
	MatchFilter          string               `json:"matchFilter"`
	FilterWeight         float64              `json:"filterWeight"`
	AppStoreID           []string             `json:"appStoreId"`
	Requirements         []CatalogRequirement `json:"requirements"`
	GiftInfo             CatalogGiftInfo      `json:"giftInfo"`
	Refundable           bool                 `json:"refundable"`
	ItemGrants           []CatalogItemGrant   `json:"itemGrants"`
	AdditionalGrants     []CatalogItemGrant   `json:"additionalGrants"`
	SortPriority         int                  `json:"sortPriority"`
	CatalogGroup         string               `json:"catalogGroup"`
	CatalogGroupPriority int                  `json:"catalogGroupPriority"`
}

// Storefront is a section of the [Catalog].
type Storefront struct {
	Name    string         `json:"name"`
	Entries []CatalogEntry `json:"catalogEntries"`
}

// Catalog contains everything that can currently be purchased, including the
// item shop.
type Catalog struct {
	RefreshIntervalHours int          `json:"refreshIntervalHrs"`
	DailyPurchaseHours   int          `json:"dailyPurchaseHrs"`
	Expiration           time.Time    `json:"expiration"`
	Storefronts          []Storefront `json:"storefronts"`
}

// GiftEligibility contains what has to be paid to gift an offer.
type GiftEligibility struct {
	Price CatalogPrice       `json:"price"`
	Items []CatalogItemGrant `json:"items"`
}

// Receipt belongs to a real money purchase.
type Receipt struct {
	AppStore    string `json:"appStore"`
	AppStoreID  string `json:"appStoreId"`
	ReceiptID   string `json:"receiptId"`
	ReceiptInfo string `json:"receiptInfo"`
}

// GetCatalog returns all storefronts except the ignored ones. language, such as
// "de", may be empty.
func (c *Client) GetCatalog(ctx context.Context, language string, ignoredStorefronts ...string) (Catalog, error) {
	query := url.Values{}
	if len(ignoredStorefronts) > 0 {
		query.Set("ignoreStorefronts", strings.Join(ignoredStorefronts, ","))
	}
	opts := []request.Option{request.WithQueryParameters(query)}
	if language != "" {
		opts = append(opts, request.WithHeader("X-EpicGames-Language", language))
	}
	return request.Do[Catalog](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/storefront/v2/catalog", opts...)
}

// GetKeychain returns the keys of encrypted game files. An entry consists of
// the GUID, the base64 encoded key and optionally a name, separated by colons.
func (c *Client) GetKeychain(ctx context.Context) ([]string, error) {
	return request.Do[[]string](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/storefront/v2/keychain")
}

// CheckGiftEligibility returns an error if an offer can not be gifted to a friend.
func (c *Client) CheckGiftEligibility(ctx context.Context, friendID, offerID string) (GiftEligibility, error) {
	return request.Do[GiftEligibility](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/storefront/v2/gift/check_eligibility/recipient/%s/offer/%s", friendID, offerID))
}

// GetReceipts returns the real money purchases of the authenticated account.
func (c *Client) GetReceipts(ctx context.Context, accountID string) ([]Receipt, error) {
	return request.Do[[]Receipt](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/game/v2/receipts/%s", accountID))
}
