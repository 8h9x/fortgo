package affiliate

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// Affiliate is the owner of a Support-A-Creator code. Apply a code using the
// SetAffiliateName profile operation.
type Affiliate struct {
	ID          string `json:"id"` // account ID of the creator
	Slug        string `json:"slug"`
	DisplayName string `json:"displayName"`
	Status      string `json:"status"`
	Verified    bool   `json:"verified"`
}

// Active reports whether the code can be used.
func (a Affiliate) Active() bool {
	return a.Status == "ACTIVE"
}

// Paging locates a page within all results.
type Paging struct {
	Count int `json:"count"`
	Start int `json:"start"`
	Total int `json:"total"`
}

// SearchResult is a page of codes.
type SearchResult struct {
	Elements []Affiliate `json:"elements"`
	Paging   Paging      `json:"paging"`
}

// Get returns the affiliate of a code, which is case-insensitive. It fails
// with [consts.ErrorEcommerceAffiliateNotFound] if the code does not exist.
func (c *Client) Get(ctx context.Context, slug string) (Affiliate, error) {
	return request.Do[Affiliate](ctx, c.HTTPClient, http.MethodGet, consts.AffiliateService,
		request.Path("affiliate/api/public/affiliates/slug/%s", slug))
}

// Search returns the codes starting with term, which must be at least three
// characters long, sorted alphabetically with an exact match first. count is
// the size of the page, or 30 if it is zero.
func (c *Client) Search(ctx context.Context, term string, start, count int) (SearchResult, error) {
	query := url.Values{
		"slugSearchTerm": {term},
		"start":          {strconv.Itoa(start)},
	}
	if count > 0 {
		query.Set("count", strconv.Itoa(count))
	}
	return request.Do[SearchResult](ctx, c.HTTPClient, http.MethodGet, consts.AffiliateService,
		"affiliate/api/public/affiliates/search",
		request.WithQueryParameters(query))
}
