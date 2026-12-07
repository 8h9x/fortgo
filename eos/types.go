package eos

import (
	"time"

	"github.com/8h9x/fortgo/auth"
)

type Token struct {
	AccessToken      string    `json:"access_token"`
	AccountID        string    `json:"account_id,omitempty"`
	ApplicationID    string    `json:"application_id"`
	ClientID         string    `json:"client_id"`
	ExpiresAt        time.Time `json:"expires_at"`
	ExpiresIn        int       `json:"expires_in"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at,omitzero"`
	RefreshExpiresIn int       `json:"refresh_expires_in,omitempty"`
	RefreshToken     string    `json:"refresh_token,omitempty"`
	Scope            string    `json:"scope,omitempty"`
	TokenType        string    `json:"token_type"`
}

func (t Token) AuthToken() *auth.Token {
	return &auth.Token{
		AccessToken:      t.AccessToken,
		RefreshToken:     t.RefreshToken,
		ExpiresAt:        t.ExpiresAt,
		RefreshExpiresAt: t.RefreshExpiresAt,
		TokenType:        t.TokenType,
		AccountID:        t.AccountID,
		ClientID:         t.ClientID,
	}
}

type ConnectToken struct {
	AccessToken          string    `json:"access_token"`
	TokenType            string    `json:"token_type"`
	ExpiresAt            time.Time `json:"expires_at"`
	ExpiresIn            int       `json:"expires_in"`
	Nonce                string    `json:"nonce"`
	Features             []string  `json:"features"`
	OrganizationID       string    `json:"organization_id"`
	ProductID            string    `json:"product_id"`
	SandboxID            string    `json:"sandbox_id"`
	DeploymentID         string    `json:"deployment_id"`
	OrganizationUserID   string    `json:"organization_user_id"`
	ProductUserID        string    `json:"product_user_id"`
	ProductUserIDCreated bool      `json:"product_user_id_created"`
	IDToken              string    `json:"id_token"`
}

func (t ConnectToken) AuthToken() *auth.Token {
	return &auth.Token{
		AccessToken: t.AccessToken,
		ExpiresAt:   t.ExpiresAt,
		TokenType:   t.TokenType,
	}
}

type ExchangeResponse struct {
	Code              string `json:"code"`
	CreatingClientID  string `json:"creatingClientId"`
	ConsumingClientID string `json:"consumingClientId,omitempty"`
	ExpiresInSeconds  int    `json:"expiresInSeconds"`
}

type GetDeviceCodeResponse struct {
	UserCode                string `json:"user_code"`
	DeviceCode              string `json:"device_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	Prompt                  string `json:"prompt"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
	ClientID                string `json:"client_id"`
}

type CreateConversationPayload struct {
	Title   string   `json:"title,omitempty"`
	Type    string   `json:"type"`
	Members []string `json:"members"`
}

type Conversation struct {
	ConversationID string    `json:"conversationId"`
	DateCreated    time.Time `json:"dateCreated"`
	IsActive       bool      `json:"isActive"`
	IsReportable   bool      `json:"isReportable"`
	Members        []string  `json:"members"`
}

type ConversationSummary struct {
	ConversationCount           int  `json:"conversationCount"`
	UnreadMessages              int  `json:"unreadMessages"`
	UnreadPendingInvites        int  `json:"unreadPendingInvites"`
	HasMoreUnreadMessages       bool `json:"hasMoreUnreadMessages"`
	HasMoreUnreadPendingInvites bool `json:"hasMoreUnreadPendingInvites"`
}
