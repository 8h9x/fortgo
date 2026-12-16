package eos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

const (
	partyPath         = "party/v2/"
	partyInternalPath = "party/internal/v2/"
)

// Joinability determines who can join a party.
type Joinability string

const (
	JoinabilityOpen       Joinability = "OPEN"
	JoinabilityInviteOnly Joinability = "INVITE_ONLY"
)

// PartyMeta is the metadata of a party, member or connection.
type PartyMeta map[string]json.RawMessage

// PartyConfig holds the settings of a party.
type PartyConfig struct {
	Joinability Joinability `json:"joinability"`
	MaxSize     int         `json:"max_size"`
}

// PartyConnection is a connection of a party member to EOS Connect.
type PartyConnection struct {
	ID                     string    `json:"id"`
	DeploymentID           string    `json:"deployment_id"`
	ConnectedAt            time.Time `json:"connected_at,omitzero"`
	UpdatedAt              time.Time `json:"updated_at,omitzero"`
	FirstParty             bool      `json:"is_first_party,omitempty"`
	Meta                   PartyMeta `json:"meta"`
	ActiveInPartyVoiceRoom bool      `json:"active_in_party_voice_room,omitempty"`
}

// PartyMember is a member of a party.
type PartyMember struct {
	AccountID   string            `json:"account_id"`
	Meta        PartyMeta         `json:"meta"`
	Revision    int               `json:"revision"`
	UpdatedAt   time.Time         `json:"updated_at"`
	JoinedAt    time.Time         `json:"joined_at"`
	Suspended   bool              `json:"suspended"`
	Connections []PartyConnection `json:"connections"`
}

// Party is a party that spans games. While its members are in Fortnite it is
// linked to a lobby of the legacy party service.
type Party struct {
	ID                 string        `json:"id"`
	LeaderID           string        `json:"party_lead"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
	Config             PartyConfig   `json:"config"`
	Meta               PartyMeta     `json:"meta"`
	Revision           int           `json:"revision"`
	ChatConversationID string        `json:"chat_conversation_id"`
	Reportable         bool          `json:"is_reportable"`
	Members            []PartyMember `json:"members,omitempty"`
}

// PartyInvite is an invite to a party.
type PartyInvite struct {
	PartyID            string            `json:"party_id"`
	InviterID          string            `json:"inviter_id"`
	InviterDisplayName string            `json:"inviter_dn"`
	InviteeID          string            `json:"invitee_id"`
	SentAt             time.Time         `json:"sent_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	ExpiresAt          time.Time         `json:"expires_at"`
	Meta               map[string]string `json:"meta"`
}

// PartyJoinRequest is a request of another account to join the party.
type PartyJoinRequest struct {
	RequesterID string    `json:"requester_id"`
	SentAt      time.Time `json:"sent_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// PartyUserState holds everything the party service knows about an account.
type PartyUserState struct {
	Current      *Party             `json:"current"`
	Invites      []PartyInvite      `json:"invites"`
	JoinRequests []PartyJoinRequest `json:"join_requests"`
}

// PartyUpdatePayload changes a party. Revision must be its current revision.
type PartyUpdatePayload struct {
	Revision int          `json:"revision"`
	Config   *PartyConfig `json:"config,omitempty"`
	Meta     PartyMeta    `json:"meta,omitempty"`
}

type createPartyPayload struct {
	JoinInfo joinPartyPayload `json:"join_info"`
	Config   PartyConfig      `json:"config"`
}

type joinPartyPayload struct {
	Connection PartyConnection `json:"connection"`
}

type connectPartyPayload struct {
	ConnectionID    string `json:"connection_id"`
	YieldLeadership bool   `json:"yield_leadership"`
}

type invitePayload struct {
	GUID              string `json:"guid"`
	SocialMenuContext string `json:"SocialMenuContext"`
	EPV               string `json:"epv"`
}

func newInvitePayload() invitePayload {
	var guid [16]byte
	_, _ = rand.Read(guid[:]) // never fails
	return invitePayload{
		GUID:              strings.ToUpper(hex.EncodeToString(guid[:])),
		SocialMenuContext: "Profile",
		EPV:               "1",
	}
}

func inviteQuery() url.Values {
	return url.Values{"auto": {"false"}, "platform": {"0"}}
}

// NewPartyConnection describes a connection to Fortnite. connectionID is the
// private connection ID, see the stomp package.
func NewPartyConnection(connectionID, deploymentID string, platform consts.Platform) PartyConnection {
	platformJSON, _ := json.Marshal(platform) // strings can always be encoded
	return PartyConnection{
		ID:           connectionID,
		DeploymentID: deploymentID,
		Meta: PartyMeta{
			"platform": platformJSON,
			"game":     json.RawMessage(`"fn"`),
		},
	}
}

// GetPartyUser returns the current party and the pending invites of an account.
func (c *Client) GetPartyUser(ctx context.Context, accountID string) (PartyUserState, error) {
	return request.Do[PartyUserState](ctx, c.HTTPClient, http.MethodGet, consts.EOSService,
		request.Path(partyInternalPath+"users/%s", accountID))
}

// GetParty returns a party.
func (c *Client) GetParty(ctx context.Context, partyID string) (Party, error) {
	return request.Do[Party](ctx, c.HTTPClient, http.MethodGet, consts.EOSService,
		request.Path(partyInternalPath+"parties/%s", partyID))
}

// CreateParty creates a party led by the authenticated account.
func (c *Client) CreateParty(ctx context.Context, connection PartyConnection, config PartyConfig) (Party, error) {
	if connection.Meta == nil {
		connection.Meta = PartyMeta{}
	}
	return request.Do[Party](ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		partyInternalPath+"parties",
		request.WithJSONBody(createPartyPayload{
			JoinInfo: joinPartyPayload{Connection: connection},
			Config:   config,
		}))
}

// UpdateParty changes a party.
func (c *Client) UpdateParty(ctx context.Context, partyID string, payload PartyUpdatePayload) (Party, error) {
	return request.Do[Party](ctx, c.HTTPClient, http.MethodPatch, consts.EOSService,
		request.Path(partyInternalPath+"parties/%s", partyID),
		request.WithJSONBody(payload))
}

// JoinParty makes accountID a member of a party.
func (c *Client) JoinParty(ctx context.Context, partyID, accountID string, connection PartyConnection) error {
	if connection.Meta == nil {
		connection.Meta = PartyMeta{}
	}
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		request.Path(partyInternalPath+"parties/%s/members/%s/join", partyID, accountID),
		request.WithJSONBody(joinPartyPayload{Connection: connection}))
}

// ConnectParty associates a new connection with an existing member. It has to
// be called after every reconnect, or the member expires. connectionID is the
// public connection ID, see the stomp package.
func (c *Client) ConnectParty(ctx context.Context, deploymentID, partyID, accountID, connectionID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		request.Path(partyPath+"%s/parties/%s/members/%s/connect", deploymentID, partyID, accountID),
		request.WithJSONBody(connectPartyPayload{ConnectionID: connectionID}))
}

// KeepPartyAlive prevents a member from expiring. The game calls it once a minute.
func (c *Client) KeepPartyAlive(ctx context.Context, partyID, accountID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		request.Path(partyInternalPath+"parties/%s/members/%s/keep-alive", partyID, accountID),
		request.WithJSONBody(struct{}{}))
}

// RemovePartyMember removes a member. Members can remove themselves to leave.
func (c *Client) RemovePartyMember(ctx context.Context, partyID, memberID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.EOSService,
		request.Path(partyInternalPath+"parties/%s/members/%s", partyID, memberID))
}

// PromotePartyMember makes a member the leader of the party.
func (c *Client) PromotePartyMember(ctx context.Context, partyID, memberID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		request.Path(partyInternalPath+"parties/%s/members/%s/promote", partyID, memberID))
}

// InviteToParty invites a friend to the current party of accountID.
func (c *Client) InviteToParty(ctx context.Context, accountID, friendID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		request.Path(partyInternalPath+"users/%s/invites/%s", friendID, accountID),
		request.WithQueryParameters(inviteQuery()),
		request.WithJSONBody(newInvitePayload()))
}

// DeclinePartyInvite declines the invite that senderID has sent to accountID.
func (c *Client) DeclinePartyInvite(ctx context.Context, accountID, senderID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.EOSService,
		request.Path(partyInternalPath+"users/%s/invites/%s", accountID, senderID))
}

// RequestToJoinParty asks a friend for an invite to their party.
func (c *Client) RequestToJoinParty(ctx context.Context, accountID, friendID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		request.Path(partyInternalPath+"users/%s/joinRequests/%s", friendID, accountID),
		request.WithQueryParameters(inviteQuery()),
		request.WithJSONBody(newInvitePayload()))
}

// DeclinePartyJoinRequest declines the request of requesterID to join.
func (c *Client) DeclinePartyJoinRequest(ctx context.Context, accountID, requesterID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.EOSService,
		request.Path(partyInternalPath+"users/%s/joinRequests/%s", accountID, requesterID))
}
