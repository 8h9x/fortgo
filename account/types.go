package account

import (
	"time"

	"github.com/8h9x/fortgo/auth"
)

type GetPublicKeyResponse struct {
	KTY string `json:"kty"`
	E   string `json:"e"`
	KID string `json:"kid"`
	N   string `json:"n"`
}

type ExternalAuthType string

const (
	ExternalAuthTypeApple    ExternalAuthType = "apple"
	ExternalAuthTypeAutodesk ExternalAuthType = "autodesk"
	ExternalAuthTypeDisney   ExternalAuthType = "disney"
	ExternalAuthTypeFacebook ExternalAuthType = "facebook"
	ExternalAuthTypeGithub   ExternalAuthType = "github"
	ExternalAuthTypeGoogle   ExternalAuthType = "google"
	ExternalAuthTypeInternal ExternalAuthType = "internal"
	ExternalAuthTypeLego     ExternalAuthType = "lego"
	ExternalAuthTypeNintendo ExternalAuthType = "nintendo"
	ExternalAuthTypePSN      ExternalAuthType = "psn"
	ExternalAuthTypeSSO      ExternalAuthType = "sso"
	ExternalAuthTypeSteam    ExternalAuthType = "steam"
	ExternalAuthTypeTwitch   ExternalAuthType = "twitch"
	ExternalAuthTypeUbisoft  ExternalAuthType = "ubisoft"
	ExternalAuthTypeVK       ExternalAuthType = "vk"
	ExternalAuthTypeXBL      ExternalAuthType = "xbl"
)

type ExternalAuthID struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type ExternalAuth struct {
	AccountID               string           `json:"accountId"`
	Type                    string           `json:"type"`
	ExternalAuthID          string           `json:"externalAuthId"`
	ExternalAuthIDType      string           `json:"externalAuthIdType"`
	ExternalAuthSecondaryID string           `json:"externalAuthSecondaryId"`
	ExternalDisplayName     string           `json:"externalDisplayName"`
	Avatar                  string           `json:"avatar"`
	AuthIDs                 []ExternalAuthID `json:"authIds"`
	DateAdded               time.Time        `json:"dateAdded,omitzero"`
}

type ExternalAuthGroup = map[ExternalAuthType]ExternalAuth

type GetUserResponse struct {
	ID            string                            `json:"id"`
	DisplayName   string                            `json:"displayName"`
	ExternalAuths map[ExternalAuthType]ExternalAuth `json:"externalAuths"`
	Links         map[string]any                    `json:"links,omitempty"`
}

type GetUserResponseExtended struct {
	GetUserResponse
	Name                         string    `json:"name"`
	Email                        string    `json:"email"`
	FailedLoginAttempts          int       `json:"failedLoginAttempts"`
	LastLogin                    time.Time `json:"lastLogin"`
	NumberOfDisplayNameChanges   int       `json:"numberOfDisplayNameChanges"`
	AgeGroup                     string    `json:"ageGroup"`
	Headless                     bool      `json:"headless"`
	Country                      string    `json:"country"`
	LastName                     string    `json:"lastName"`
	PhoneNumber                  string    `json:"phoneNumber"`
	Company                      string    `json:"company"`
	PreferredLanguage            string    `json:"preferredLanguage"`
	LastDisplayNameChange        time.Time `json:"lastDisplayNameChange"`
	CanUpdateDisplayName         bool      `json:"canUpdateDisplayName"`
	TFAEnabled                   bool      `json:"tfaEnabled"`
	EmailVerified                bool      `json:"emailVerified"`
	MinorVerified                bool      `json:"minorVerified"`
	MinorExpected                bool      `json:"minorExpected"`
	MinorStatus                  string    `json:"minorStatus"`
	GuardianChallengeTimestamp   time.Time `json:"guardianChallengeTimestamp"`
	SIWENotificationEnabled      bool      `json:"siweNotificationEnabled"`
	CabinedMode                  bool      `json:"cabinedMode"`
	HasHashedEmail               bool      `json:"hasHashedEmail"`
	LastReviewedSecuritySettings time.Time `json:"lastReviewedSecuritySettings"`
}

type Token struct {
	AccessToken            string                          `json:"access_token"`
	ExpiresIn              int64                           `json:"expires_in"`
	ExpiresAt              time.Time                       `json:"expires_at"`
	TokenType              string                          `json:"token_type"`
	RefreshToken           string                          `json:"refresh_token,omitempty"`
	RefreshExpires         int64                           `json:"refresh_expires,omitempty"`
	RefreshExpiresAt       time.Time                       `json:"refresh_expires_at,omitzero"`
	AccountID              string                          `json:"account_id,omitempty"`
	ClientID               string                          `json:"client_id"`
	InternalClient         bool                            `json:"internal_client"`
	ClientService          string                          `json:"client_service"`
	Scope                  []string                        `json:"scope,omitempty"`
	DisplayName            string                          `json:"displayName,omitempty"`
	App                    string                          `json:"app,omitempty"`
	InAppID                string                          `json:"in_app_id,omitempty"`
	DeviceID               string                          `json:"device_id,omitempty"`
	ProductID              string                          `json:"product_id"`
	ApplicationID          string                          `json:"application_id"`
	Perms                  []VerifyTokenResponsePermission `json:"perms,omitempty"`
	LastPasswordValidation time.Time                       `json:"lastPasswordValidation,omitzero"`
	ExtAuthID              string                          `json:"ext_auth_id,omitempty"`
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

type getUsersByExternalDisplayNameBulkPayload struct {
	AuthType     ExternalAuthType `json:"authType"`
	DisplayNames []string         `json:"displayNames"`
}

type getUsersByExternalIDBulkPayload struct {
	AuthType ExternalAuthType `json:"authType"`
	IDs      []string         `json:"ids"`
}

type VerifyTokenResponsePermission struct {
	Resource string `json:"resource"`
	Action   int    `json:"action"`
}

type VerifyTokenResponse struct {
	Token          string                          `json:"token"`
	SessionID      string                          `json:"session_id"`
	TokenType      string                          `json:"token_type"`
	ClientID       string                          `json:"client_id"`
	InternalClient bool                            `json:"internal_client"`
	ClientService  string                          `json:"client_service"`
	AccountID      string                          `json:"account_id"`
	ExpiresIn      int                             `json:"expires_in"`
	ExpiresAt      time.Time                       `json:"expires_at"`
	AuthMethod     string                          `json:"auth_method"`
	DisplayName    string                          `json:"display_name"`
	App            string                          `json:"app"`
	InAppID        string                          `json:"in_app_id"`
	DeviceID       string                          `json:"device_id"`
	Scope          []string                        `json:"scope"`
	ProductID      string                          `json:"product_id"`
	SandboxID      string                          `json:"sandbox_id"`
	DeploymentID   string                          `json:"deployment_id"`
	ApplicationID  string                          `json:"application_id"`
	ACR            string                          `json:"acr"`
	AuthTime       time.Time                       `json:"auth_time"`
	Perms          []VerifyTokenResponsePermission `json:"perms"`
}

type DeviceAuthMeta struct {
	DateTime  time.Time `json:"dateTime"`
	IpAddress string    `json:"ipAddress"`
	Location  string    `json:"location"`
}

type DeviceAuth struct {
	AccountID  string          `json:"accountId"`
	Created    DeviceAuthMeta  `json:"created"`
	LastAccess *DeviceAuthMeta `json:"lastAccess,omitempty"`
	DeviceID   string          `json:"deviceId"`
	Secret     string          `json:"secret,omitempty"`
	UserAgent  string          `json:"userAgent"`
}

type CodeChallengeMethod string

const (
	CodeChallengeMethodS256  CodeChallengeMethod = "S256"
	CodeChallengeMethodPlain CodeChallengeMethod = "plain"
)

type ExchangeCodePayload struct {
	ConsumingClientID   string
	CodeChallenge       string
	CodeChallengeMethod CodeChallengeMethod
}

func NewExchangeCodeConfig() *ExchangeCodePayload {
	return &ExchangeCodePayload{}
}

func (c *ExchangeCodePayload) WithConsumingClientID(consumingClientID string) *ExchangeCodePayload {
	c.ConsumingClientID = consumingClientID
	return c
}

func (c *ExchangeCodePayload) WithCodeChallenge(codeChallenge string) *ExchangeCodePayload {
	c.CodeChallenge = codeChallenge
	return c
}

func (c *ExchangeCodePayload) WithCodeChallengeMethod(method CodeChallengeMethod) *ExchangeCodePayload {
	c.CodeChallengeMethod = method
	return c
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

type KillSessionType string

const (
	KillSessionTypeOthersAccountClientService KillSessionType = "OTHERS_ACCOUNT_CLIENT_SERVICE"
	KillSessionTypeOthersAccountClient        KillSessionType = "OTHERS_ACCOUNT_CLIENT"
	KillSessionTypeOthersSameSourceID         KillSessionType = "OTHERS_SAME_SOURCE_ID"
	KillSessionTypeOthers                     KillSessionType = "OTHERS"
	KillSessionTypeAll                        KillSessionType = "ALL"
	KillSessionTypeAllAccountClient           KillSessionType = "ALL_ACCOUNT_CLIENT"
)

type ContinuationTokenInfo struct {
	TokenID          string   `json:"tokenId"`
	ShortTokenID     string   `json:"shortTokenId"`
	ClientID         string   `json:"clientId"`
	AccountID        string   `json:"accountId"`
	Scopes           []string `json:"scopes"`
	CorrectiveAction string   `json:"correctiveAction"`
	AgeGateRequired  bool     `json:"ageGateRequired"`
	ACR              string   `json:"acr"`
}

type TokenInfoResponse struct {
	Active        bool      `json:"active"`
	TokenType     string    `json:"token_type,omitempty"`
	ExpiresIn     int       `json:"expires_in,omitempty"`
	ExpiresAt     time.Time `json:"expires_at,omitzero"`
	ClientID      string    `json:"client_id,omitempty"`
	ApplicationID string    `json:"application_id,omitempty"`
}

type platformTokenPayload struct {
	ExchangeCode string `json:"exchangeCode"`
}

type PlatformTokenResponse struct {
	AccessToken string    `json:"accessToken"`
	ExpiresIn   int       `json:"expiresIn"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type JWKSKey struct {
	KTY string `json:"kty"`
	E   string `json:"e"`
	KID string `json:"kid"`
	Alg string `json:"alg"`
	N   string `json:"n"`
}

type JWKSResponse struct {
	Keys []JWKSKey `json:"keys"`
}
