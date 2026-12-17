package stomp

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/events"
	"github.com/8h9x/fortgo/presence"
)

const (
	typeConnected     = "core.connect.v1.connected"
	typeConnectFailed = "core.connect.v1.connect-failed"
	typePrefixChat    = "social.chat."
)

// eventTypes decode the payload of each known type of message.
var eventTypes = map[string]func(payload json.RawMessage) (events.Event, error){
	"social.chat.v1.NEW_MESSAGE":          decode[Message],
	"social.chat.v1.NEW_WHISPER":          decodeWhisper,
	"social.chat.v1.CONVERSATION_CREATED": decode[ConversationCreated],
	"social.chat.v1.MEMBERS_JOIN":         decode[ConversationMembersJoined],
	"social.chat.v1.MEMBERS_LEFT":         decode[ConversationMembersLeft],

	"presence.v1.UPDATE": decode[PresenceUpdated],

	"party.v2.PARTY_UPDATED":                   decode[PartyUpdated],
	"party.v2.MEMBER_JOINED":                   decode[PartyMemberJoined],
	"party.v2.MEMBER_STATE_UPDATED":            decode[PartyMemberUpdated],
	"party.v2.MEMBER_LEFT":                     decode[PartyMemberLeft],
	"party.v2.MEMBER_KICKED":                   decode[PartyMemberKicked],
	"party.v2.MEMBER_DISCONNECTED":             decode[PartyMemberDisconnected],
	"party.v2.MEMBER_EXPIRED_AFTER_DISCONNECT": decode[PartyMemberExpired],
	"party.v2.MEMBER_EXPIRED_PARTY_DISBANDED":  decode[PartyDisbanded],
	"party.v2.INVITE_CREATED":                  decode[PartyInviteCreated],
	"party.v2.INVITE_EXPIRED":                  decode[PartyInviteExpired],
	"party.v2.JOIN_REQUEST_CREATED":            decode[PartyJoinRequestCreated],
}

// Envelope is what all messages have in common.
type Envelope struct {
	Type          string          `json:"type"`
	ID            string          `json:"id"`
	CorrelationID string          `json:"correlationId"`
	ConnectionID  string          `json:"connectionId"`
	Payload       json.RawMessage `json:"payload"`
}

func (e Envelope) event() (events.Event, error) {
	decode, ok := eventTypes[e.Type]
	if !ok {
		return &UnknownMessage{e}, nil
	}
	if len(e.Payload) == 0 || bytes.Equal(bytes.TrimSpace(e.Payload), []byte("null")) {
		return nil, errors.New("missing payload")
	}
	return decode(e.Payload)
}

func decode[E any](payload json.RawMessage) (events.Event, error) {
	event := new(E)
	if err := json.Unmarshal(payload, event); err != nil {
		return nil, err
	}
	return event, nil
}

// Connected is dispatched when the connection was established, including when
// it was reestablished.
type Connected struct {
	ConnectionIDs ConnectionIDs
}

// Disconnected is dispatched when the connection was lost. It is going to be
// reestablished.
type Disconnected struct {
	Err error
}

// UnknownMessage is dispatched for messages that have no event of their own.
type UnknownMessage struct {
	Envelope
}

// Message is dispatched when a chat message was received. This includes
// messages that the account sent itself.
type Message struct {
	Namespace    string              `json:"namespace"`
	Conversation MessageConversation `json:"conversation"`
	Message      MessageData         `json:"message"`
}

// MessageConversation is the conversation a [Message] belongs to.
type MessageConversation struct {
	ID   string `json:"conversationId"` // may be empty for direct messages
	Type string `json:"type"`           // such as eos.ConversationTypeDM
}

// MessageData is the message itself. See [Message.Content] and [Message.SentAt].
type MessageData struct {
	Body     string `json:"body"`
	SenderID string `json:"senderId"`
	Time     int64  `json:"time"` // in milliseconds
}

// SentAt returns when the message was sent, or the zero time if unset.
func (m *Message) SentAt() time.Time {
	if m.Message.Time == 0 {
		return time.Time{}
	}
	return time.UnixMilli(m.Message.Time)
}

// Content decodes the body of the message.
func (m *Message) Content() (eos.MessageContent, error) {
	return eos.DecodeMessageContent(m.Message.Body)
}

// Direct reports whether the message was sent by a friend rather than in a
// party or another group.
func (m *Message) Direct() bool {
	return m.Conversation.Type == eos.ConversationTypeDM
}

// decodeWhisper turns whispers, which have no conversation, into a [Message].
func decodeWhisper(payload json.RawMessage) (events.Event, error) {
	m := &Message{}
	if err := json.Unmarshal(payload, m); err != nil {
		return nil, err
	}
	m.Conversation.Type = eos.ConversationTypeDM
	return m, nil
}

// ConversationCreated is dispatched when a conversation with the account was
// created.
type ConversationCreated struct {
	Namespace      string   `json:"namespace"`
	ConversationID string   `json:"conversationId"`
	Type           string   `json:"type"`
	Members        []string `json:"members"`
}

// ConversationMembersJoined is dispatched when accounts joined a conversation.
type ConversationMembersJoined struct {
	Namespace      string   `json:"namespace"`
	ConversationID string   `json:"conversationId"`
	Type           string   `json:"type"`
	Members        []string `json:"members"`
	Reportable     bool     `json:"isReportable"`
}

// ConversationMembersLeft is dispatched when accounts left a conversation.
type ConversationMembersLeft struct {
	Namespace      string   `json:"namespace"`
	ConversationID string   `json:"conversationId"`
	Members        []string `json:"members"`
}

// PresenceUpdated is dispatched when the presence of a friend changed.
type PresenceUpdated struct {
	presence.Presence
}

// PartyUpdated is dispatched when a party changed.
type PartyUpdated struct {
	PartyID            string          `json:"party_id"`
	LeaderID           string          `json:"party_lead"`
	Meta               eos.PartyMeta   `json:"meta"`
	Joinability        eos.Joinability `json:"party_privacy_type"`
	MaxSize            int             `json:"max_number_of_members"`
	ChatConversationID string          `json:"chat_conversation_id"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	Reportable         bool            `json:"is_reportable"`
	Revision           int             `json:"revision"`
}

// PartyMember is the content of all events about a member of a party.
type PartyMember struct {
	PartyID     string               `json:"party_id"`
	AccountID   string               `json:"account_id"`
	DisplayName string               `json:"account_dn"`
	Revision    int                  `json:"revision"`
	JoinedAt    time.Time            `json:"joined_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	Suspended   bool                 `json:"suspended"`
	Connection  *eos.PartyConnection `json:"connection"`
	MetaUpdated eos.PartyMeta        `json:"member_state_updated"`
	MetaRemoved []string             `json:"member_state_removed"`
}

// PartyMemberJoined is dispatched when an account joined a party.
type PartyMemberJoined struct{ PartyMember }

// PartyMemberUpdated is dispatched when the metadata of a member changed.
type PartyMemberUpdated struct{ PartyMember }

// PartyMemberLeft is dispatched when a member left a party.
type PartyMemberLeft struct{ PartyMember }

// PartyMemberKicked is dispatched when a member was removed by the leader.
type PartyMemberKicked struct{ PartyMember }

// PartyMemberDisconnected is dispatched when a member lost their connection.
// They remain a member until [PartyMemberExpired].
type PartyMemberDisconnected struct{ PartyMember }

// PartyMemberExpired is dispatched when a member did not reconnect in time.
type PartyMemberExpired struct{ PartyMember }

// PartyDisbanded is dispatched when a party no longer exists.
type PartyDisbanded struct{ PartyMember }

// PartyInviteCreated is dispatched when the account was invited to a party.
type PartyInviteCreated struct{ eos.PartyInvite }

// PartyInviteExpired is dispatched when an invite is no longer valid.
type PartyInviteExpired struct{ eos.PartyInvite }

// PartyJoinRequestCreated is dispatched when an account asks to join the party.
type PartyJoinRequestCreated struct{ eos.PartyJoinRequest }
