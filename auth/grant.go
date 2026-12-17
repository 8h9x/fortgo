package auth

import "net/url"

// GrantType identifies an OAuth grant type accepted by Epic's token endpoints.
type GrantType string

// Supported OAuth grant types.
const (
	GrantTypeAuthorizationCode GrantType = "authorization_code"
	GrantTypeClientCredentials GrantType = "client_credentials"
	GrantTypeContinuationToken GrantType = "continuation_token"
	GrantTypeDeviceAuth        GrantType = "device_auth"
	GrantTypeDeviceCode        GrantType = "device_code"
	GrantTypeExchangeCode      GrantType = "exchange_code"
	GrantTypeExternalAuth      GrantType = "external_auth"
	GrantTypeOTP               GrantType = "otp"
	GrantTypePassword          GrantType = "password"
	GrantTypeRefreshToken      GrantType = "refresh_token"
	GrantTypeTokenToToken      GrantType = "token_to_token"
)

// TokenType selects the format of a requested access token.
type TokenType string

// Supported token types.
const (
	TokenTypeDefault TokenType = "*"
	TokenTypeEG1     TokenType = "eg1"
	TokenTypeEP1     TokenType = "ep1"
	TokenTypeEpicID  TokenType = "epic_id"
	TokenTypeIDToken TokenType = "id_token"
)

// TokenGrant is the form payload sent to an OAuth token endpoint.
type TokenGrant = url.Values

// TokenGrantAuthorizationCode returns a grant for an authorization code.
func TokenGrantAuthorizationCode(code string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeAuthorizationCode)},
		"code":       {code},
	}
}

// TokenGrantClientCredentials returns a client credentials grant.
func TokenGrantClientCredentials() TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeClientCredentials)},
	}
}

// TokenGrantContinuationToken returns a grant for a continuation token.
func TokenGrantContinuationToken(continuationToken string) TokenGrant {
	return TokenGrant{
		"grant_type":         {string(GrantTypeContinuationToken)},
		"continuation_token": {continuationToken},
	}
}

// TokenGrantDeviceAuth returns a device auth grant.
func TokenGrantDeviceAuth(accountID, deviceID, secret string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeDeviceAuth)},
		"account_id": {accountID},
		"device_id":  {deviceID},
		"secret":     {secret},
	}
}

// TokenGrantDeviceCode returns a device code grant.
func TokenGrantDeviceCode(deviceCode string) TokenGrant {
	return TokenGrant{
		"grant_type":  {string(GrantTypeDeviceCode)},
		"device_code": {deviceCode},
	}
}

// TokenGrantExchangeCode returns an exchange code grant.
func TokenGrantExchangeCode(code string) TokenGrant {
	return TokenGrant{
		"grant_type":    {string(GrantTypeExchangeCode)},
		"exchange_code": {code},
	}
}

// TokenGrantExternalAuth returns an external authentication grant.
func TokenGrantExternalAuth(externalAuthType, externalAuthToken string) TokenGrant {
	return TokenGrant{
		"grant_type":          {string(GrantTypeExternalAuth)},
		"external_auth_type":  {externalAuthType},
		"external_auth_token": {externalAuthToken},
	}
}

// TokenGrantOTP returns a one-time password grant.
func TokenGrantOTP(otp, challenge string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeOTP)},
		"otp":        {otp},
		"challenge":  {challenge},
	}
}

// TokenGrantPassword returns a username and password grant.
func TokenGrantPassword(username, password string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypePassword)},
		"username":   {username},
		"password":   {password},
	}
}

// TokenGrantRefreshToken returns a refresh token grant.
func TokenGrantRefreshToken(refreshToken string) TokenGrant {
	return TokenGrant{
		"grant_type":    {string(GrantTypeRefreshToken)},
		"refresh_token": {refreshToken},
	}
}

// TokenGrantAccessToken returns a token-to-token grant for accessToken.
func TokenGrantAccessToken(accessToken string) TokenGrant {
	return TokenGrant{
		"grant_type":   {string(GrantTypeTokenToToken)},
		"access_token": {accessToken},
	}
}

// IsRepeatableGrant reports whether grant can be re-exchanged multiple times
// (e.g. when a refresh token expires or is unavailable).
func IsRepeatableGrant(grant TokenGrant) bool {
	if grant == nil {
		return false
	}
	switch GrantType(grant.Get("grant_type")) {
	case GrantTypeDeviceAuth, GrantTypeClientCredentials:
		return true
	default:
		return false
	}
}
