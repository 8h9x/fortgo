// Package content wraps the Fortnite content service, the CMS behind in-game
// news, backgrounds, tournament display data and other pages. Its pages change
// with every season, so their sections are left for the caller to decode.
package content

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// Keys of the top-level pages.
const (
	KeyFortniteGame   = "fortnite-game"
	KeyFortniteEditor = "fortnite-editor" // UEFN
)

// Client calls the content service. It sends no authorization.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that sends its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}

// Page maps the fields of a page, such as "_title" or "battleroyalenewsv2",
// to their JSON values.
type Page map[string]json.RawMessage

// Decode decodes the field called name into v.
func (p Page) Decode(name string, v any) error {
	raw, ok := p[name]
	if !ok {
		return fmt.Errorf("content: field %q does not exist", name)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("content: decode field %q: %w", name, err)
	}
	return nil
}

// GetPage returns a top-level page, such as [KeyFortniteGame], in a language
// such as "en". An empty language uses the service's default.
func (c *Client) GetPage(ctx context.Context, key, lang string) (Page, error) {
	return c.get(ctx, request.Path("content/api/pages/%s", key), lang)
}

// GetSubpage returns a single section of a page. subKey is the section's
// lowercase "_title", which differs from its field name: the "shopSections"
// field of [KeyFortniteGame] is the subpage "shop-sections".
func (c *Client) GetSubpage(ctx context.Context, key, subKey, lang string) (Page, error) {
	return c.get(ctx, request.Path("content/api/pages/%s/%s", key, subKey), lang)
}

func (c *Client) get(ctx context.Context, path, lang string) (Page, error) {
	query := url.Values{}
	if lang != "" {
		query.Set("lang", lang)
	}
	return request.Do[Page](ctx, c.HTTPClient, http.MethodGet, consts.FortniteContentWebsiteService, path,
		request.WithQueryParameters(query),
		request.WithoutAuth())
}
