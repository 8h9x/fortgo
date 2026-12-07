package fortgo

import (
	"net/http"

	"github.com/8h9x/fortgo/auth"
)

type Option func(*config)

func WithHttpClient(httpClient *http.Client) Option {
	return func(cfg *config) {
		cfg.httpClient = httpClient
	}
}

func WithTokenSource(tokenSource auth.TokenSource) Option {
	return func(cfg *config) {
		cfg.tokenSource = tokenSource
	}
}

func WithToken(token *auth.Token) Option {
	return func(cfg *config) {
		cfg.initialToken = token
	}
}

func WithEOSTokenSource(tokenSource auth.TokenSource) Option {
	return func(cfg *config) {
		cfg.eosTokenSource = tokenSource
	}
}

func WithEOSConnectTokenSource(tokenSource auth.TokenSource) Option {
	return func(cfg *config) {
		cfg.eosConnectTokenSource = tokenSource
	}
}

func WithAuthClient(authClient *auth.AuthClient) Option {
	return func(cfg *config) {
		cfg.authClient = authClient
	}
}

func WithTokenGrant(tokenGrant auth.TokenGrant) Option {
	return func(cfg *config) {
		cfg.tokenGrant = tokenGrant
	}
}

func WithOnTokenRefresh(fn auth.OnTokenRefresh) Option {
	return func(cfg *config) {
		cfg.onTokenRefresh = fn
	}
}

func WithDeploymentID(deploymentID string) Option {
	return func(cfg *config) {
		cfg.deploymentID = deploymentID
	}
}
