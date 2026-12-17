package eos

import (
	"time"

	"github.com/8h9x/fortgo/auth"
)

// Token is an OAuth token issued by EOS.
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

// AuthToken converts t into an [auth.Token].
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

// ConnectToken is a token issued by EOS Connect for game services such as the locker.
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

// AuthToken converts t into an [auth.Token].
func (t ConnectToken) AuthToken() *auth.Token {
	return &auth.Token{
		AccessToken: t.AccessToken,
		ExpiresAt:   t.ExpiresAt,
		TokenType:   t.TokenType,
	}
}

// ExchangeResponse is the exchange code returned by [Client.GetExchangeCode].
type ExchangeResponse struct {
	Code              string `json:"code"`
	CreatingClientID  string `json:"creatingClientId"`
	ConsumingClientID string `json:"consumingClientId,omitempty"`
	ExpiresInSeconds  int    `json:"expiresInSeconds"`
}

// GetDeviceCodeResponse is the device authorization returned by [Client.CreateDeviceCode].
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
