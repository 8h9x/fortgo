package interactions

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// NamespaceFortnite is the namespace of interactions that happened in Fortnite.
const NamespaceFortnite = "Fortnite"

// Interaction is a single event between two accounts, such as "PartyJoined",
// "GamePlayed" or "FriendshipAcceptReceived".
type Interaction struct {
	Type             string `json:"interactionType"`
	HappenedAtMillis int64  `json:"happenedAt"`
	App              string `json:"app,omitempty"`
}

// HappenedAt returns when the interaction took place, or the zero time if unset.
func (i Interaction) HappenedAt() time.Time {
	if i.HappenedAtMillis == 0 {
		return time.Time{}
	}
	return time.UnixMilli(i.HappenedAtMillis)
}

// Score rates how much two accounts interact.
type Score struct {
	Total int64 `json:"total"`
	Count int64 `json:"count"`
}

// AggregatedInteraction summarizes all interactions with another account.
type AggregatedInteraction struct {
	FromAccountID     string      `json:"fromAccountId"`
	ToAccountID       string      `json:"toAccountId"`
	LatestInteraction Interaction `json:"latestInteraction"`
	Score             Score       `json:"interactionScore"`
	Count             int64       `json:"interactionCount"`
}

type aggregatedResponse struct {
	AggregatedInteractions []AggregatedInteraction `json:"aggregatedInteractions"`
}

// GetAggregated returns the accounts that accountID interacted with. limit may
// be zero to use the default and is at most 200. preferredType may be empty.
func (c *Client) GetAggregated(ctx context.Context, namespace, accountID string, limit int, preferredType string) ([]AggregatedInteraction, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if preferredType != "" {
		query.Set("preferredInteractionType", preferredType)
	}
	res, err := request.Do[aggregatedResponse](ctx, c.HTTPClient, http.MethodGet, consts.InteractionsService,
		request.Path("api/v2/interactions/aggregated/%s/%s", namespace, accountID),
		request.WithQueryParameters(query))
	return res.AggregatedInteractions, err
}
