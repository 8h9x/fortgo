// Package prm wraps Epic's PRM dialogue service, which serves the personalized
// messages of the day (MOTDs) shown in Fortnite.
package prm

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// ChannelMOTD is the channel of the messages of the day.
const ChannelMOTD = "motd"

// Tags of commonly requested products.
const (
	TagBattleRoyale = "Product.BR"
	TagSaveTheWorld = "Product.STW"
	TagRocketRacing = "Product.DelMar"
	TagFestival     = "Product.Sparks"
)

// Client calls the PRM dialogue service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}

// TargetPayload selects the content of a channel for a player.
type TargetPayload struct {
	// Parameters personalize the content, for example "platform", "language"
	// or "country". Which are considered changes between seasons.
	Parameters map[string]any `json:"parameters"`
	// Tags are the products to return content for, such as [TagBattleRoyale].
	Tags []string `json:"tags"`
}

// Placement is where an item is shown for one of the requested tags.
type Placement struct {
	TrackingID string `json:"trackingId"`
	Tag        string `json:"tag"`
	Position   int    `json:"position"`
}

// ContentItem is a single message.
type ContentItem struct {
	ContentHash string `json:"contentHash"`
	// ContentSchemaName names the layout of ContentFields, such as "DynamicMotd".
	ContentSchemaName string          `json:"contentSchemaName"`
	ContentFields     json.RawMessage `json:"contentFields"`
	Placements        []Placement     `json:"placements"`
}

// Target is the content of a channel. It is empty if there is none.
type Target struct {
	TCID                string        `json:"tcId"`
	ContentItems        []ContentItem `json:"contentItems"`
	CombinedContentHash string        `json:"combinedContentHash"`
}

// GetChannelTarget returns the current content of a channel, such as
// [ChannelMOTD].
func (c *Client) GetChannelTarget(ctx context.Context, channelID string, payload TargetPayload) (Target, error) {
	return request.Do[Target](ctx, c.HTTPClient, http.MethodPost, consts.PRMDialogService,
		request.Path("api/v1/fortnite-br/channel/%s/target", channelID),
		request.WithJSONBody(payload))
}
