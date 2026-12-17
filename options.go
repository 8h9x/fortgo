package fortgo

import (
	"log/slog"
	"maps"
	"net/http"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/presence"
)

type config struct {
	httpClient            *http.Client
	logger                *slog.Logger
	tokenSource           auth.TokenSource
	initialToken          *auth.Token
	eosTokenSource        auth.TokenSource
	eosConnectTokenSource auth.TokenSource
	authClient            *auth.AuthClient
	tokenGrant            auth.TokenGrant
	onTokenRefresh        auth.OnTokenRefresh
	deploymentID          string
	platform              consts.Platform
	openXMPP              bool
	openSTOMP             bool
	presence              presence.Update
	party                 *PartyConfig
}

// Option configures a [Client].
type Option func(*config)

// WithHTTPClient sets the HTTP client that requests are sent with. It is not
// modified, the client uses copies with a transport that adds authorization.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(cfg *config) {
		cfg.httpClient = httpClient
	}
}

// WithLogger sets what the realtime connections log to. Defaults to
// [slog.Default].
func WithLogger(logger *slog.Logger) Option {
	return func(cfg *config) {
		cfg.logger = logger
	}
}

// WithTokenGrant sets how to log in. The grant is used once there is no valid
// token and no refresh token.
func WithTokenGrant(tokenGrant auth.TokenGrant) Option {
	cloned := tokenGrant.Clone()
	return func(cfg *config) {
		cfg.tokenGrant = cloned
	}
}

// WithToken resumes a session using a token that was saved earlier, see
// [WithOnTokenRefresh].
func WithToken(token *auth.Token) Option {
	return func(cfg *config) {
		cfg.initialToken = token
	}
}

// WithOnTokenRefresh sets a function that is called with every new account
// token, for example to save it.
func WithOnTokenRefresh(fn auth.OnTokenRefresh) Option {
	return func(cfg *config) {
		cfg.onTokenRefresh = fn
	}
}

// WithTokenSource makes the client use tokens that are managed elsewhere.
// [WithToken], [WithTokenGrant] and [WithOnTokenRefresh] have no effect, and
// [Client.Disconnect] leaves the session intact.
func WithTokenSource(tokenSource auth.TokenSource) Option {
	return func(cfg *config) {
		cfg.tokenSource = tokenSource
	}
}

// WithEOSTokenSource replaces the tokens used for Epic Online Services, which
// are otherwise derived from the account token.
func WithEOSTokenSource(tokenSource auth.TokenSource) Option {
	return func(cfg *config) {
		cfg.eosTokenSource = tokenSource
	}
}

// WithEOSConnectTokenSource replaces the tokens used for the locker service,
// which are otherwise derived from the account token.
func WithEOSConnectTokenSource(tokenSource auth.TokenSource) Option {
	return func(cfg *config) {
		cfg.eosConnectTokenSource = tokenSource
	}
}

// WithAuthClient sets the OAuth client. Device auths and refresh tokens only
// work with the one they were created by. Defaults to [auth.FortnitePS4USClient].
func WithAuthClient(authClient *auth.AuthClient) Option {
	return func(cfg *config) {
		cfg.authClient = authClient
	}
}

// WithDeploymentID sets the EOS deployment. Defaults to [consts.DeploymentIDLiveFN].
func WithDeploymentID(deploymentID string) Option {
	return func(cfg *config) {
		cfg.deploymentID = deploymentID
	}
}

// WithPlatform sets the platform others see the account on. Defaults to
// [consts.PlatformWindows].
func WithPlatform(platform consts.Platform) Option {
	return func(cfg *config) {
		cfg.platform = platform
	}
}

// WithXMPP makes [Client.Connect] open the XMPP connection. Use
// [Client.OpenXMPP] instead to open it at another time.
func WithXMPP() Option {
	return func(cfg *config) {
		cfg.openXMPP = true
	}
}

// WithSTOMP makes [Client.Connect] open the STOMP connection, after which the
// account appears online. Use [Client.OpenSTOMP] instead to open it at another
// time.
func WithSTOMP() Option {
	return func(cfg *config) {
		cfg.openSTOMP = true
	}
}

// WithPresence sets the presence the account has once the STOMP connection is
// open. Defaults to being online without an activity. It can be changed later
// using [Client.SetPresence].
func WithPresence(update presence.Update) Option {
	update.Props = maps.Clone(update.Props)
	update.Connection.Props = maps.Clone(update.Connection.Props)
	return func(cfg *config) {
		cfg.presence = update
	}
}

// WithParty makes [Client.Connect] create a party that friends can join, and
// makes the client create another one whenever the account is not in a party
// anymore. It must be combined with [WithXMPP] and [WithSTOMP]. Use
// [Client.CreateParty] instead to create a party at another time.
func WithParty(partyConfig PartyConfig) Option {
	return func(cfg *config) {
		cfg.party = &partyConfig
	}
}
