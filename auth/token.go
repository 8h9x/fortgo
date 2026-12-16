package auth

import "time"

// DefaultExpiryDelta is how long before its actual expiry a token is considered
// to be expired, so that it does not expire while a request is in flight.
const DefaultExpiryDelta = 60 * time.Second

// Token is an OAuth token issued by any of Epic's authorization servers. Encode
// it as JSON to persist a session.
type Token struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token,omitempty"`
	ExpiresAt        time.Time `json:"expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at,omitzero"`
	TokenType        string    `json:"token_type,omitempty"`
	AccountID        string    `json:"account_id,omitempty"`
	ClientID         string    `json:"client_id,omitempty"`
}

// Valid reports whether the access token is present and not about to expire.
func (t *Token) Valid() bool {
	return t.ValidWithDelta(DefaultExpiryDelta)
}

// ValidWithDelta reports whether the access token is present and remains valid
// for longer than delta.
func (t *Token) ValidWithDelta(delta time.Duration) bool {
	if t == nil || t.AccessToken == "" {
		return false
	}
	return t.ExpiresAt.IsZero() || time.Until(t.ExpiresAt) > delta
}

// CanRefresh reports whether the token has a refresh token that has not expired.
func (t *Token) CanRefresh() bool {
	if t == nil || t.RefreshToken == "" {
		return false
	}
	return t.RefreshExpiresAt.IsZero() || time.Now().Before(t.RefreshExpiresAt)
}

func (t *Token) clone() *Token {
	if t == nil {
		return nil
	}
	return new(*t)
}
