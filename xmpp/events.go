package xmpp

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/8h9x/fortgo/events"
	"github.com/8h9x/fortgo/party"
)

// Connected is dispatched when the connection was established, including when
// it was reestablished.
type Connected struct {
	JID string
}

// Disconnected is dispatched when the connection was lost. It is going to be
// reestablished.
type Disconnected struct {
	Err error
}

// Presence is dispatched when a connection of a friend changed its presence.
type Presence struct {
	AccountID string
	JID       string // of the connection, an account can have several
	Available bool
	Show      string // such as "away", empty if online
	Status    string // JSON whose content depends on the game
}

// FriendshipStatus is the state of a friendship.
type FriendshipStatus string

const (
	FriendshipAccepted FriendshipStatus = "ACCEPTED"
	FriendshipPending  FriendshipStatus = "PENDING"
)

// FriendshipDirection tells who sent a friend request.
type FriendshipDirection string

const (
	FriendshipInbound  FriendshipDirection = "INBOUND"
	FriendshipOutbound FriendshipDirection = "OUTBOUND"
)

// FriendUpdated is dispatched when a friend request was sent, received or
// accepted.
type FriendUpdated struct {
	AccountID string              `json:"accountId"`
	Status    FriendshipStatus    `json:"status"`
	Direction FriendshipDirection `json:"direction"`
	Favorite  bool                `json:"favorite"`
	Created   time.Time           `json:"created"`
}

// FriendRemovedReason tells why a friendship or friend request ended.
type FriendRemovedReason string

const (
	FriendRequestAborted  FriendRemovedReason = "ABORTED"
	FriendRequestRejected FriendRemovedReason = "REJECTED"
	FriendDeleted         FriendRemovedReason = "DELETED"
)

// FriendRemoved is dispatched when a friendship or friend request ended. From
// is the account that caused it.
type FriendRemoved struct {
	From   string              `json:"from"`
	To     string              `json:"to"`
	Reason FriendRemovedReason `json:"reason"`
}

// BlocklistStatus tells whether an account is blocked.
type BlocklistStatus string

const (
	BlocklistBlocked   BlocklistStatus = "BLOCKED"
	BlocklistUnblocked BlocklistStatus = "UNBLOCKED"
)

// BlocklistUpdated is dispatched when the account blocked or unblocked another one.
type BlocklistUpdated struct {
	AccountID string          `json:"accountId"`
	Status    BlocklistStatus `json:"status"`
}

// PartyMember is the content of all events about a member of a party.
type PartyMember struct {
	PartyID     string     `json:"party_id"`
	AccountID   string     `json:"account_id"`
	DisplayName string     `json:"account_dn"`
	Revision    int        `json:"revision"`
	JoinedAt    time.Time  `json:"joined_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	MetaUpdated party.Meta `json:"member_state_updated"`
	MetaRemoved []string   `json:"member_state_removed"`
}

// PartyMemberJoined is dispatched when an account joined the party.
type PartyMemberJoined struct{ PartyMember }

// PartyMemberUpdated is dispatched when the metadata of a member changed.
type PartyMemberUpdated struct{ PartyMember }

// PartyMemberRequiresConfirmation is dispatched when the captain has to confirm
// that an account may join the party.
type PartyMemberRequiresConfirmation struct{ PartyMember }

// PartyUpdated is dispatched when the party changed.
type PartyUpdated struct {
	PartyID     string     `json:"party_id"`
	CaptainID   string     `json:"captain_id"`
	Revision    int        `json:"revision"`
	UpdatedAt   time.Time  `json:"updated_at"`
	MetaUpdated party.Meta `json:"party_state_updated"`
	MetaRemoved []string   `json:"party_state_removed"`
}

// UnknownMessage is dispatched for messages that have no event of their own.
type UnknownMessage struct {
	From string
	Type string // empty if Body is not JSON
	Body string
}

const typePrefixParty = "com.epicgames.social.party.notification.v0."

// eventTypes decode the body of each known type of message.
var eventTypes = map[string]func(body []byte) (events.Event, error){
	"com.epicgames.friends.core.apiobjects.Friend": decodeFriendUpdated,
	"FRIENDSHIP_REMOVE":                            decode[FriendRemoved],
	"USER_BLOCKLIST_UPDATE":                        decode[BlocklistUpdated],

	typePrefixParty + "PARTY_UPDATED":               decode[PartyUpdated],
	typePrefixParty + "MEMBER_JOINED":               decode[PartyMemberJoined],
	typePrefixParty + "MEMBER_STATE_UPDATED":        decode[PartyMemberUpdated],
	typePrefixParty + "MEMBER_REQUIRE_CONFIRMATION": decode[PartyMemberRequiresConfirmation],
}

func decode[E any](body []byte) (events.Event, error) {
	event := new(E)
	if err := json.Unmarshal(body, event); err != nil {
		return nil, err
	}
	return event, nil
}

func decodeFriendUpdated(body []byte) (events.Event, error) {
	var message struct {
		Payload *FriendUpdated `json:"payload"`
	}
	if err := json.Unmarshal(body, &message); err != nil {
		return nil, err
	}
	if message.Payload == nil {
		return nil, errors.New("missing payload")
	}
	return message.Payload, nil
}

func (s *conn) handleMessage(st *stanza) {
	// Only the service itself is trusted to send notifications, as messages
	// may also originate from other accounts.
	admin := "xmpp-admin@" + s.client.cfg.Domain
	if st.Type == "error" || st.Body == "" || !strings.EqualFold(bareJID(st.From), admin) {
		return
	}

	var header struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal([]byte(st.Body), &header)

	var event events.Event = &UnknownMessage{From: st.From, Type: header.Type, Body: st.Body}
	if decode, ok := eventTypes[header.Type]; ok {
		decoded, err := decode([]byte(st.Body))
		if err != nil {
			s.client.logger.Warn("unexpected message body", "type", header.Type, "error", err)
		} else {
			event = decoded
		}
	}
	s.client.session.Emit(event)
}

func (s *conn) handlePresence(st *stanza) {
	if st.Type != "" && st.Type != "unavailable" {
		return
	}
	accountID, _, ok := strings.Cut(bareJID(st.From), "@")
	if !ok || accountID == "" {
		return
	}
	s.client.session.Emit(&Presence{
		AccountID: accountID,
		JID:       st.From,
		Available: st.Type == "",
		Show:      st.Show,
		Status:    st.Status,
	})
}

// bareJID removes the resource from an address.
func bareJID(jid string) string {
	bare, _, _ := strings.Cut(jid, "/")
	return bare
}
