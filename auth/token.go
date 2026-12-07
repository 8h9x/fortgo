package auth

import "time"

const DefaultExpiryDelta = 60 * time.Second

type Token struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token,omitempty"`
	ExpiresAt        time.Time `json:"expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at,omitzero"`
	TokenType        string    `json:"token_type,omitempty"`
	AccountID        string    `json:"account_id,omitempty"`
	ClientID         string    `json:"client_id,omitempty"`
}

func (t *Token) Valid() bool {
	return t.ValidWithDelta(DefaultExpiryDelta)
}

func (t *Token) ValidWithDelta(delta time.Duration) bool {
	if t == nil || t.AccessToken == "" {
		return false
	}
	if t.ExpiresAt.IsZero() {
		return true
	}
	return time.Until(t.ExpiresAt) > delta
}

func (t *Token) CanRefresh() bool {
	if t == nil || t.RefreshToken == "" {
		return false
	}
	if t.RefreshExpiresAt.IsZero() {
		return true
	}
	return time.Now().Before(t.RefreshExpiresAt)
}
