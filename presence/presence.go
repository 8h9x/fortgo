package presence

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// Namespaces that are not a deployment ID.
const (
	NamespaceLauncher = "_"
	NamespaceFortnite = "Fortnite"
)

// Circle selects whose presences are returned.
type Circle string

const (
	CircleSelf    Circle = "self"
	CircleFriends Circle = "friends"
)

// Status is the availability of an account.
type Status string

const (
	StatusOnline       Status = "online"
	StatusAway         Status = "away"
	StatusDoNotDisturb Status = "dnd"
	StatusOffline      Status = "offline"
)

// Activity describes what an account is doing.
type Activity struct {
	Value string `json:"value,omitempty"`
}

// Connection holds the properties that belong to a single connection.
type Connection struct {
	ID    string            `json:"id,omitempty"`
	Props map[string]string `json:"props"`
}

// NamespacePresence is the presence of an account in a single product.
type NamespacePresence struct {
	ProductID   string            `json:"productId,omitempty"`
	AppID       string            `json:"appId,omitempty"`
	Status      Status            `json:"status"`
	Activity    Activity          `json:"activity"`
	Namespace   string            `json:"ns"`
	Props       map[string]string `json:"props"`
	Connections []Connection      `json:"conns"`
}

// Presence is the presence of an account across all products.
type Presence struct {
	AccountID    string              `json:"accountId"`
	Status       Status              `json:"status"`
	PerNamespace []NamespacePresence `json:"perNs"`
}

// CirclePresences groups presences by [Circle].
type CirclePresences struct {
	Circle    Circle     `json:"circle"`
	Presences []Presence `json:"presences"`
}

// LastOnline is when an account was last seen in a namespace.
type LastOnline struct {
	Namespace  string    `json:"namespace"`
	LastOnline time.Time `json:"last_online"`
}

// Get returns the presences of the given circles, or of accountID itself if
// there are none.
func (c *Client) Get(ctx context.Context, accountID string, circles ...Circle) ([]CirclePresences, error) {
	query := url.Values{}
	for _, circle := range circles {
		query.Add("circle", string(circle))
	}
	return request.Do[[]CirclePresences](ctx, c.HTTPClient, http.MethodGet, consts.PresenceService,
		request.Path("presence/api/v1/_/%s/presence", accountID),
		request.WithQueryParameters(query))
}

// GetLastOnline returns when each friend of accountID was last online.
func (c *Client) GetLastOnline(ctx context.Context, namespace, accountID string) (map[string][]LastOnline, error) {
	return request.Do[map[string][]LastOnline](ctx, c.HTTPClient, http.MethodGet, consts.PresenceService,
		request.Path("presence/api/v1/%s/%s/last-online", namespace, accountID))
}

// Delete removes the presence that belongs to a connection.
func (c *Client) Delete(ctx context.Context, namespace, accountID, connectionID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.PresenceService,
		request.Path("presence/api/v1/%s/%s/presence/%s", namespace, accountID, connectionID))
}

// Update replaces the presence of a connection.
type Update struct {
	Status   Status   `json:"status"`
	Activity Activity `json:"activity"`
	// Props are visible to friends. Games encode the type of a value as its
	// first letter, for example "i4" or "bfalse".
	Props map[string]string `json:"props,omitempty"`
	// Connection holds the properties of the connection itself.
	Connection Connection `json:"conn"`
}

// MarshalJSON implements [json.Marshaler]. The properties of the connection are
// always an object, even if there are none.
func (u Update) MarshalJSON() ([]byte, error) {
	type update Update // without this method
	if u.Connection.Props == nil {
		u.Connection.Props = map[string]string{}
	}
	return json.Marshal(update(u))
}

// UpdateResponse contains the resulting presence of the account.
type UpdateResponse struct {
	Own Presence `json:"own"`
}

// Set publishes the presence of an XMPP connection. Connections to EOS Connect
// use the method of the same name in the eos package.
func (c *Client) Set(ctx context.Context, namespace, accountID, connectionID string, update Update) (Presence, error) {
	res, err := request.Do[UpdateResponse](ctx, c.HTTPClient, http.MethodPatch, consts.PresenceService,
		request.Path("presence/api/v1/%s/%s/presence/%s", namespace, accountID, connectionID),
		request.WithJSONBody(update))
	return res.Own, err
}
