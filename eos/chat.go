package eos

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"uuid"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// ConversationTypeDM is the type of conversations between two friends.
const ConversationTypeDM = "dm"

// ConversationTypeParty is the type of the conversation of an EOS party.
const ConversationTypeParty = "epic_party"

// PartyConversationID returns the ID of the conversation of an EOS party.
func PartyConversationID(partyID string) string {
	return "ep-" + partyID
}

type createConversationPayload struct {
	Title   string   `json:"title"`
	Type    string   `json:"type"`
	Members []string `json:"members"`
}

// Conversation is a chat between two or more accounts.
type Conversation struct {
	ConversationID string    `json:"conversationId"`
	DateCreated    time.Time `json:"dateCreated"`
	IsActive       bool      `json:"isActive"`
	IsReportable   bool      `json:"isReportable"`
	Members        []string  `json:"members"`
}

// ConversationSummary counts the conversations of an account.
type ConversationSummary struct {
	ConversationCount           int  `json:"conversationCount"`
	UnreadMessages              int  `json:"unreadMessages"`
	UnreadPendingInvites        int  `json:"unreadPendingInvites"`
	HasMoreUnreadMessages       bool `json:"hasMoreUnreadMessages"`
	HasMoreUnreadPendingInvites bool `json:"hasMoreUnreadPendingInvites"`
}

// CreateConversation returns the conversation between members, creating it if
// it does not exist. The effect of createIfExists is not documented.
func (c *Client) CreateConversation(ctx context.Context, title, conversationType string, members []string, createIfExists bool) (Conversation, error) {
	if members == nil {
		members = []string{}
	}
	return request.Do[Conversation](ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		"chat/v1/public/_/conversations",
		request.WithQueryParameters(url.Values{"createIfExists": {strconv.FormatBool(createIfExists)}}),
		request.WithJSONBody(createConversationPayload{Title: title, Type: conversationType, Members: members}))
}

// GetConversationSummary returns a summary of an account's conversations.
func (c *Client) GetConversationSummary(ctx context.Context, accountID string) (ConversationSummary, error) {
	return request.Do[ConversationSummary](ctx, c.HTTPClient, http.MethodGet, consts.EOSService,
		request.Path("chat/v1/public/_/users/%s/summary", accountID))
}

// MessageSigner signs chat messages on behalf of an account.
type MessageSigner struct {
	AccountID string
	Platform  consts.Platform
	// Key signs the messages.
	Key ed25519.PrivateKey
	// Certificate is the JWT returned by the publickey service after
	// registering the public half of Key.
	Certificate string
}

// MessageContent is the content of a chat message. It is transmitted as base64
// encoded JSON.
type MessageContent struct {
	MessageID      string            `json:"mid"`
	SenderID       string            `json:"sid"`
	ConversationID string            `json:"rid"`
	Text           string            `json:"msg"`
	SentAtMillis   int64             `json:"tst"`
	Sequence       int               `json:"seq"`
	Recalled       bool              `json:"rec"`
	Mentions       []json.RawMessage `json:"mts"`
	ContentType    string            `json:"cty"`
}

// DecodeMessageContent decodes the body of a message received from a chat.
func DecodeMessageContent(body string) (MessageContent, error) {
	data, err := base64.StdEncoding.DecodeString(body)
	if err != nil {
		return MessageContent{}, fmt.Errorf("eos: decode message body: %w", err)
	}
	var content MessageContent
	// Game clients terminate the JSON like a C string.
	if err := json.Unmarshal(bytes.TrimRight(data, "\x00"), &content); err != nil {
		return MessageContent{}, fmt.Errorf("eos: decode message content: %w", err)
	}
	return content, nil
}

// EncodeMessageContent encodes the body of a message. It is the counterpart of
// [DecodeMessageContent].
func EncodeMessageContent(content MessageContent) (string, error) {
	if content.Mentions == nil {
		content.Mentions = []json.RawMessage{}
	}
	data, err := json.Marshal(content)
	if err != nil {
		return "", fmt.Errorf("eos: encode message content: %w", err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

type messagePayload struct {
	AllowedRecipients []string        `json:"allowedRecipients"`
	Message           messageBody     `json:"message"`
	IsReportable      bool            `json:"isReportable"`
	Metadata          messageMetadata `json:"metadata"`
}

type messageBody struct {
	Body string `json:"body"`
}

type messageMetadata struct {
	Version      string          `json:"TmV"`
	Certificate  string          `json:"Pub"`
	Signature    string          `json:"Sig"`
	PlatformName consts.Platform `json:"PlfNm"`
	PlatformID   string          `json:"PlfId"`
}

func (s *MessageSigner) sign(conversationID, text string, recipients []string, reportable bool) (messagePayload, error) {
	if s == nil {
		return messagePayload{}, errors.New("eos: message signer is required")
	}
	if len(s.Key) != ed25519.PrivateKeySize {
		return messagePayload{}, fmt.Errorf("eos: invalid Ed25519 private key length %d", len(s.Key))
	}
	if recipients == nil {
		recipients = []string{}
	}
	body, err := EncodeMessageContent(MessageContent{
		MessageID:      uuid.New().String(),
		SenderID:       s.AccountID,
		ConversationID: conversationID,
		Text:           text,
		SentAtMillis:   time.Now().UnixMilli(),
		Sequence:       1,
		ContentType:    "Persistent",
	})
	if err != nil {
		return messagePayload{}, err
	}

	// The signature covers the terminating NUL of the body.
	signature := ed25519.Sign(s.Key, append([]byte(body), 0))

	return messagePayload{
		AllowedRecipients: recipients,
		Message:           messageBody{Body: body},
		IsReportable:      reportable,
		Metadata: messageMetadata{
			Version:      "2",
			Certificate:  s.Certificate,
			Signature:    base64.StdEncoding.EncodeToString(signature),
			PlatformName: s.Platform,
			PlatformID:   s.AccountID,
		},
	}, nil
}

// SendMessage sends text to a conversation. recipients lists the account IDs
// of everyone who may read it. reportable must match the conversation, see
// [Conversation], or the message is rejected with
// [consts.ErrorSocialChatIsReportableMismatch].
func (c *Client) SendMessage(ctx context.Context, signer *MessageSigner, conversationID, text string, recipients []string, reportable bool) error {
	payload, err := signer.sign(conversationID, text, recipients, reportable)
	if err != nil {
		return err
	}
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.EOSService,
		request.Path("chat/v1/public/_/conversations/%s/messages", conversationID),
		request.WithQueryParameters(url.Values{"fromAccountId": {signer.AccountID}}),
		request.WithHeader("X-Epic-Correlation-ID", "EOS-"+uuid.New().String()),
		request.WithJSONBody(payload))
}
