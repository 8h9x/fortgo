// Package discovery wraps the Fortnite discovery service, which lists islands
// and playlists in the Discover tab, and keeps the favorite and recently
// played ones of an account.
package discovery

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/fortnite"
	"github.com/8h9x/fortgo/request"
)

// Surfaces of the game.
const (
	SurfaceFrontend     = "CreativeDiscoverySurface_Frontend"
	SurfaceBrowse       = "CreativeDiscoverySurface_Browse"
	SurfaceLibrary      = "CreativeDiscoverySurface_Library"
	SurfaceRocketRacing = "CreativeDiscoverySurface_DelMar_TrackAndExperience"
	SurfaceEpicPage     = "CreativeDiscoverySurface_EpicPage"
	SurfaceCreatorPage  = "CreativeDiscoverySurface_CreatorPage"
)

// Client calls the discovery service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}

// SurfaceQuery describes the player a surface is personalized for. The service
// accepts it empty.
type SurfaceQuery struct {
	PlayerID          string   `json:"playerId,omitempty"`
	PartyMemberIDs    []string `json:"partyMemberIds"`
	AccountLevel      int      `json:"accountLevel,omitempty"`
	BattlePassLevel   int      `json:"battlepassLevel,omitempty"`
	Locale            string   `json:"locale,omitempty"`
	MatchmakingRegion string   `json:"matchmakingRegion,omitempty"`
	Platform          string   `json:"platform,omitempty"` // such as "Windows"
	IsCabined         bool     `json:"isCabined"`
	RatingAuthority   string   `json:"ratingAuthority,omitempty"` // such as "USK"
	Rating            string   `json:"rating,omitempty"`          // such as "USK_AGE_12"
	NumLocalPlayers   int      `json:"numLocalPlayers,omitempty"`
}

// PageQuery selects a further page of a panel.
type PageQuery struct {
	TestVariantName string `json:"testVariantName"` // of the Surface
	PanelName       string `json:"panelName"`
	PageIndex       int    `json:"pageIndex"`
	SurfaceQuery
}

// Result is an island or playlist on a panel.
type Result struct {
	LinkCode         string    `json:"linkCode"`
	LastVisited      time.Time `json:"lastVisited"`
	IsFavorite       bool      `json:"isFavorite"`
	GlobalCCU        int       `json:"globalCCU"` // concurrent players
	LockStatus       string    `json:"lockStatus"`
	LockStatusReason string    `json:"lockStatusReason"`
	IsVisible        bool      `json:"isVisible"`
}

// Page is part of the results of a panel.
type Page struct {
	Results         []Result `json:"results"`
	HasMore         bool     `json:"hasMore"`
	PanelTargetName string   `json:"panelTargetName"`
	PageMarker      string   `json:"pageMarker"`
}

// Panel is a row of a surface.
type Panel struct {
	PanelName        string         `json:"panelName"`
	PanelDisplayName string         `json:"panelDisplayName"`
	PanelSubtitle    string         `json:"panelSubtitle"`
	PanelType        string         `json:"panelType"`
	FeatureTags      []string       `json:"featureTags"`
	FirstPage        Page           `json:"firstPage"`
	PlayHistoryType  string         `json:"playHistoryType"`
	PanelContexts    map[string]any `json:"panelContexts"`
}

// Surface is a screen of the Discover tab.
type Surface struct {
	TestName               string  `json:"testName"`
	TestVariantName        string  `json:"testVariantName"`
	TestAnalyticsID        string  `json:"testAnalyticsId"`
	TestVariantAnalyticsID string  `json:"testVariantAnalyticsId"`
	Panels                 []Panel `json:"panels"`
}

// GetSurface returns the panels of a surface, such as [SurfaceFrontend], for
// the version of the game access was obtained for.
func (c *Client) GetSurface(ctx context.Context, access fortnite.DiscoveryAccessToken, surface string, query SurfaceQuery) (Surface, error) {
	return request.Do[Surface](ctx, c.HTTPClient, http.MethodPost, consts.DiscoveryService,
		request.Path("api/v2/discovery/surface/%s", surface),
		request.WithHeader("X-Epic-Access-Token", access.Token),
		request.WithQueryParameters(streamQuery(access)),
		request.WithJSONBody(query))
}

// GetSurfacePage returns a further page of a panel of a surface.
func (c *Client) GetSurfacePage(ctx context.Context, access fortnite.DiscoveryAccessToken, surface string, query PageQuery) (Page, error) {
	return request.Do[Page](ctx, c.HTTPClient, http.MethodPost, consts.DiscoveryService,
		request.Path("api/v2/discovery/surface/%s/page", surface),
		request.WithHeader("X-Epic-Access-Token", access.Token),
		request.WithQueryParameters(streamQuery(access)),
		request.WithJSONBody(query))
}

func streamQuery(access fortnite.DiscoveryAccessToken) url.Values {
	return url.Values{"appId": {access.AppID}, "stream": {access.BranchName}}
}

// Link is an island or playlist an account has favorited or played.
type Link struct {
	PlayerID    string    `json:"playerId"`
	LinkCode    string    `json:"linkCode"`
	LinkType    string    `json:"linkType"`
	IsFavorite  bool      `json:"isFavorite"`
	LastVisited time.Time `json:"lastVisited"`
	SortDate    time.Time `json:"sortDate"`
	PagingDate  time.Time `json:"pagingDate"`
}

// LinkList is a list of links, which may be incomplete.
type LinkList struct {
	Results []Link `json:"results"`
	HasMore bool   `json:"hasMore"`
}

// ListFavorites returns the favorite links of an account. limit is the most
// to return, or the service's default if zero.
func (c *Client) ListFavorites(ctx context.Context, accountID string, limit int) (LinkList, error) {
	return c.listLinks(ctx, "favorites", accountID, limit)
}

// CheckFavorites returns those of linkCodes the account has favorited.
func (c *Client) CheckFavorites(ctx context.Context, accountID string, linkCodes ...string) (LinkList, error) {
	if len(linkCodes) == 0 {
		return LinkList{}, nil
	}
	return request.Do[LinkList](ctx, c.HTTPClient, http.MethodPost, consts.DiscoveryService,
		request.Path("api/v1/links/favorites/%s/check", accountID),
		request.WithJSONBody(map[string][]string{"linkCodes": linkCodes}))
}

// AddFavorite favorites a link, such as "6276-3568-1807".
func (c *Client) AddFavorite(ctx context.Context, accountID, linkCode string) error {
	return c.editLink(ctx, http.MethodPost, "favorites", accountID, linkCode)
}

// RemoveFavorite unfavorites a link.
func (c *Client) RemoveFavorite(ctx context.Context, accountID, linkCode string) error {
	return c.editLink(ctx, http.MethodDelete, "favorites", accountID, linkCode)
}

// ListHistory returns the recently played links of an account. limit is the
// most to return, or the service's default if zero.
func (c *Client) ListHistory(ctx context.Context, accountID string, limit int) (LinkList, error) {
	return c.listLinks(ctx, "history", accountID, limit)
}

// AddHistory adds a link to the recently played ones.
func (c *Client) AddHistory(ctx context.Context, accountID, linkCode string) error {
	return c.editLink(ctx, http.MethodPost, "history", accountID, linkCode)
}

// RemoveHistory removes a link from the recently played ones.
func (c *Client) RemoveHistory(ctx context.Context, accountID, linkCode string) error {
	return c.editLink(ctx, http.MethodDelete, "history", accountID, linkCode)
}

func (c *Client) listLinks(ctx context.Context, list, accountID string, limit int) (LinkList, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	return request.Do[LinkList](ctx, c.HTTPClient, http.MethodGet, consts.DiscoveryService,
		request.Path("api/v1/links/%s/%s", list, accountID),
		request.WithQueryParameters(query))
}

func (c *Client) editLink(ctx context.Context, method, list, accountID, linkCode string) error {
	return request.Exec(ctx, c.HTTPClient, method, consts.DiscoveryService,
		request.Path("api/v1/links/%s/%s/%s", list, accountID, linkCode))
}
