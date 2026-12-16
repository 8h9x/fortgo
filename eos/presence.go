package eos

import (
	"context"
	"net/http"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/presence"
	"github.com/8h9x/fortgo/request"
)

// SetPresence publishes the presence of an EOS Connect connection.
// connectionID is the public connection ID, see the stomp package.
func (c *Client) SetPresence(ctx context.Context, deploymentID, accountID, connectionID string, update presence.Update) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPatch, consts.EOSService,
		request.Path("presence/v1/%s/%s/presence/%s", deploymentID, accountID, connectionID),
		request.WithJSONBody(update))
}

// DeletePresence removes the presence of an EOS Connect connection.
func (c *Client) DeletePresence(ctx context.Context, deploymentID, accountID, connectionID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.EOSService,
		request.Path("presence/v1/%s/%s/presence/%s", deploymentID, accountID, connectionID))
}

// PresenceParty tells friends which party an account is in.
type PresenceParty struct {
	ID             string      `json:"id"`
	Joinability    Joinability `json:"type"`
	ClientJoinable bool        `json:"clientJoinable"`
	MemberCount    int         `json:"memberCount"`
	Timestamp      time.Time   `json:"timestamp"`
}

type internalPresencePayload struct {
	Status     presence.Status     `json:"status"`
	Activity   presence.Activity   `json:"activity"`
	Connection presence.Connection `json:"conn"`
	Party      *PresenceParty      `json:"party,omitempty"`
}

// SetInternalPresence publishes the presence that is used by Epic's social
// menu. party is nil if the account is not in one. connectionID is the private
// connection ID, see the stomp package.
func (c *Client) SetInternalPresence(ctx context.Context, accountID, connectionID string, status presence.Status, party *PresenceParty) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPatch, consts.EOSService,
		request.Path("presence/internal/v1/_/%s/presence/%s", accountID, connectionID),
		request.WithJSONBody(internalPresencePayload{
			Status:     status,
			Connection: presence.Connection{Props: map[string]string{}},
			Party:      party,
		}))
}
