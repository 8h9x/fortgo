package party

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/8h9x/fortgo/consts"
)

// Keys of commonly used metadata. The suffix of a key is the type of its
// value: _s is a string, _b a bool, _i, _u and _U are integers, _d is a float
// and _j is JSON.
const (
	MetaBuildID            = "urn:epic:cfg:build-id_s"
	MetaConnectionPlatform = "urn:epic:conn:platform_s"
	MetaConnectionType     = "urn:epic:conn:type_s"
	MetaInvitePlatformData = "urn:epic:invite:platformdata_s"
	MetaDisplayName        = "urn:epic:member:dn_s"
	MetaJoinRequestUsers   = "urn:epic:member:joinrequestusers_j"
	MetaPresencePermission = "urn:epic:cfg:presence-perm_s"
	MetaPrivacySettings    = "Default:PrivacySettings_j"
	MetaSquadInformation   = "Default:SquadInformation_j"
	MetaLeaderData         = "Default:LeaderData_j"
	MetaPartyState         = "Default:PartyState_s"

	metaInvitePermission   = "urn:epic:cfg:invite-perm_s"
	metaAcceptingMembers   = "urn:epic:cfg:accepting-members_b"
	metaNotAccepting       = "urn:epic:cfg:not-accepting-members"
	metaNotAcceptingReason = "urn:epic:cfg:not-accepting-members-reason_i"
)

// Meta is the metadata of a party, member, connection or invite.
type Meta map[string]string

// Decode decodes a JSON value, whose key ends in _j, into v.
func (m Meta) Decode(key string, v any) error {
	value, ok := m[key]
	if !ok {
		return fmt.Errorf("party: meta %q does not exist", key)
	}
	if err := json.Unmarshal([]byte(value), v); err != nil {
		return fmt.Errorf("party: decode meta %q: %w", key, err)
	}
	return nil
}

// SetJSON encodes v and stores it under key, which should end in _j.
// Like any map, m must not be nil.
func (m Meta) SetJSON(key string, v any) error {
	value, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("party: encode meta %q: %w", key, err)
	}
	m[key] = string(value)
	return nil
}

// Joinability determines who can join a party.
type Joinability string

const (
	JoinabilityOpen            Joinability = "OPEN"
	JoinabilityInviteAndFormer Joinability = "INVITE_AND_FORMER"
)

// Discoverability determines who can see a party.
type Discoverability string

const (
	DiscoverabilityAll         Discoverability = "ALL"
	DiscoverabilityInvitedOnly Discoverability = "INVITED_ONLY"
)

// Role is the role of a member.
type Role string

const (
	RoleCaptain Role = "CAPTAIN"
	RoleMember  Role = "MEMBER"
)

// Config holds the settings of a party. Fields that are empty are left
// unchanged by updates.
type Config struct {
	Type             string          `json:"type,omitempty"`
	Joinability      Joinability     `json:"joinability,omitempty"`
	Discoverability  Discoverability `json:"discoverability,omitempty"`
	SubType          string          `json:"sub_type,omitempty"`
	MaxSize          int             `json:"max_size,omitempty"`
	InviteTTL        int             `json:"invite_ttl,omitempty"` // in seconds
	IntentionTTL     int             `json:"intention_ttl,omitempty"`
	JoinConfirmation *bool           `json:"join_confirmation,omitempty"`
}

// Connection is the XMPP connection of a member.
type Connection struct {
	ID              string    `json:"id"`
	Meta            Meta      `json:"meta,omitempty"`
	ConnectedAt     time.Time `json:"connected_at,omitzero"`
	UpdatedAt       time.Time `json:"updated_at,omitzero"`
	YieldLeadership bool      `json:"yield_leadership"`
}

// Member is a member of a party.
type Member struct {
	AccountID   string       `json:"account_id"`
	Meta        Meta         `json:"meta"`
	Connections []Connection `json:"connections"`
	Revision    int          `json:"revision"`
	UpdatedAt   time.Time    `json:"updated_at"`
	JoinedAt    time.Time    `json:"joined_at"`
	Role        Role         `json:"role"`
}

// Invite is a pending invite to a party.
type Invite struct {
	PartyID   string    `json:"party_id"`
	SentBy    string    `json:"sent_by"`
	Meta      Meta      `json:"meta"`
	SentTo    string    `json:"sent_to"`
	SentAt    time.Time `json:"sent_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Status    string    `json:"status"`
}

// Ping notifies an account that it was invited by another one.
type Ping struct {
	SentBy    string    `json:"sent_by"`
	SentTo    string    `json:"sent_to"`
	SentAt    time.Time `json:"sent_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Meta      Meta      `json:"meta"`
}

// Party is a party as seen by one of its members.
type Party struct {
	ID         string            `json:"id"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	Config     Config            `json:"config"`
	Members    []Member          `json:"members"`
	Applicants []json.RawMessage `json:"applicants"`
	Meta       Meta              `json:"meta"`
	Invites    []Invite          `json:"invites"`
	Intentions []json.RawMessage `json:"intentions"`
	Revision   int               `json:"revision"`
}

// Member returns the member with the given account ID.
func (p *Party) Member(accountID string) (Member, bool) {
	for _, m := range p.Members {
		if m.AccountID == accountID {
			return m, true
		}
	}
	return Member{}, false
}

// Captain returns the member that leads the party.
func (p *Party) Captain() (Member, bool) {
	for _, m := range p.Members {
		if m.Role == RoleCaptain {
			return m, true
		}
	}
	return Member{}, false
}

// UserState holds everything the party service knows about an account.
type UserState struct {
	Current []Party           `json:"current"`
	Pending []json.RawMessage `json:"pending"`
	Invites []Invite          `json:"invites"`
	Pings   []Ping            `json:"pings"`
}

// InvitePayload is the metadata sent along with an invite.
type InvitePayload struct {
	BuildID        string          `json:"urn:epic:cfg:build-id_s"`
	Platform       consts.Platform `json:"urn:epic:conn:platform_s"`
	ConnectionType string          `json:"urn:epic:conn:type_s"`
	PlatformData   string          `json:"urn:epic:invite:platformdata_s"`
	DisplayName    string          `json:"urn:epic:member:dn_s"`
}

// JoinPayload describes the member that is joining.
type JoinPayload struct {
	Connection Connection `json:"connection"`
	Meta       Meta       `json:"meta"`
}

// StatusJoined is the status of a successful join.
const StatusJoined = "JOINED"

// JoinResponse is the result of joining a party.
type JoinResponse struct {
	Status  string `json:"status"` // StatusJoined, unless the party requires confirmation
	PartyID string `json:"party_id"`
}

// MetaUpdate changes individual metadata keys.
type MetaUpdate struct {
	Update Meta     `json:"update,omitempty"`
	Delete []string `json:"delete,omitempty"`
}

// UpdatePayload changes a party. Revision must be its current revision.
type UpdatePayload struct {
	Revision int        `json:"revision"`
	Config   *Config    `json:"config,omitempty"`
	Meta     MetaUpdate `json:"meta"`
}

type updateMemberPayload struct {
	Revision int `json:"revision"`
	MetaUpdate
}
