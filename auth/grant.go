package auth

import "net/url"

type GrantType string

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

type TokenType string

const (
	TokenTypeDefault TokenType = "*"
	TokenTypeEG1     TokenType = "eg1"
	TokenTypeEP1     TokenType = "ep1"
	TokenTypeEpicID  TokenType = "epic_id"
	TokenTypeIDToken TokenType = "id_token"
)

type TokenGrant = url.Values

func TokenGrantAuthorizationCode(code string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeAuthorizationCode)},
		"code":       {code},
	}
}

func TokenGrantClientCredentials() TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeClientCredentials)},
	}
}

func TokenGrantContinuationToken(continuationToken string) TokenGrant {
	return TokenGrant{
		"grant_type":         {string(GrantTypeContinuationToken)},
		"continuation_token": {continuationToken},
	}
}

func TokenGrantDeviceAuth(accountID, deviceID, secret string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeDeviceAuth)},
		"account_id": {accountID},
		"device_id":  {deviceID},
		"secret":     {secret},
	}
}

func TokenGrantDeviceCode(deviceCode string) TokenGrant {
	return TokenGrant{
		"grant_type":  {string(GrantTypeDeviceCode)},
		"device_code": {deviceCode},
	}
}

func TokenGrantExchangeCode(code string) TokenGrant {
	return TokenGrant{
		"grant_type":    {string(GrantTypeExchangeCode)},
		"exchange_code": {code},
	}
}

func TokenGrantExternalAuth(externalAuthType string, externalAuthToken string) TokenGrant {
	return TokenGrant{
		"grant_type":          {string(GrantTypeExternalAuth)},
		"external_auth_type":  {externalAuthType},
		"external_auth_token": {externalAuthToken},
	}
}

func TokenGrantOTP(otp, challenge string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypeOTP)},
		"otp":        {otp},
		"challenge":  {challenge},
	}
}

func TokenGrantPassword(username, password string) TokenGrant {
	return TokenGrant{
		"grant_type": {string(GrantTypePassword)},
		"username":   {username},
		"password":   {password},
	}
}

func TokenGrantRefreshToken(refreshToken string) TokenGrant {
	return TokenGrant{
		"grant_type":    {string(GrantTypeRefreshToken)},
		"refresh_token": {refreshToken},
	}
}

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
