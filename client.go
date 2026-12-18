// Package fortgo is a client for the services of Fortnite and Epic Games.
//
// Create a [Client] using [NewClient] and log in with [Client.Connect]. It has
// methods for what is commonly done on behalf of its account. Everything else
// can be reached through its Services, whose requests are authorized by the
// client as well. Tokens are obtained and refreshed as needed.
//
// Notifications require a connection to one or both of Epic's realtime
// services. Use [WithXMPP] and [WithSTOMP] to open them when connecting, or
// [Client.OpenXMPP] and [Client.OpenSTOMP] to do so at any other time.
package fortgo

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/affiliate"
	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/avatars"
	"github.com/8h9x/fortgo/caldera"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/content"
	"github.com/8h9x/fortgo/discovery"
	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/events"
	"github.com/8h9x/fortgo/fortnite"
	"github.com/8h9x/fortgo/friends"
	"github.com/8h9x/fortgo/fulfillment"
	"github.com/8h9x/fortgo/globalprofile"
	"github.com/8h9x/fortgo/hotconfig"
	"github.com/8h9x/fortgo/interactions"
	"github.com/8h9x/fortgo/lightswitch"
	"github.com/8h9x/fortgo/links"
	"github.com/8h9x/fortgo/locker"
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/presence"
	"github.com/8h9x/fortgo/prm"
	"github.com/8h9x/fortgo/publickey"
	"github.com/8h9x/fortgo/stats"
	"github.com/8h9x/fortgo/stomp"
	"github.com/8h9x/fortgo/tournaments"
	"github.com/8h9x/fortgo/usersearch"
	"github.com/8h9x/fortgo/xmpp"
)

// ClientServices gives access to the individual services.
type ClientServices struct {
	Account       *account.Client
	Affiliate     *affiliate.Client
	Avatar        *avatars.Client
	Caldera       *caldera.Client
	Content       *content.Client
	Discovery     *discovery.Client
	EOS           *eos.Client
	Fortnite      *fortnite.Client
	Friend        *friends.Client
	Fulfillment   *fulfillment.Client
	GlobalProfile *globalprofile.Client
	Hotconfig     *hotconfig.Client
	Interactions  *interactions.Client
	Lightswitch   *lightswitch.Client
	Link          *links.Client
	Locker        *locker.Client
	Party         *party.Client
	Presence      *presence.Client
	PRM           *prm.Client
	PublicKey     *publickey.Client
	Stats         *stats.Client
	Tournaments   *tournaments.Client
	UserSearch    *usersearch.Client
}

// Client acts on behalf of a single account. It is safe for concurrent use.
type Client struct {
	Services *ClientServices

	config *config
	events events.Manager
	xmpp   *xmpp.Client
	stomp  *stomp.Client

	// Each source is the cache next to it, unless the user supplied their own.
	accountTokens    auth.TokenSource
	accountCache     *auth.ReuseTokenSource
	eosTokens        auth.TokenSource
	eosCache         *auth.ReuseTokenSource
	eosConnectTokens auth.TokenSource
	eosConnectCache  *auth.ReuseTokenSource

	headerMu sync.Mutex                  // held while replacing header
	header   atomic.Pointer[http.Header] // never modified in place

	me       atomic.Pointer[ClientUser]
	presence presenceState
	party    partyState
	signer   signerState

	bgMu     sync.Mutex
	bgCtx    context.Context
	bgCancel context.CancelFunc
}

// NewClient returns a Client. At least one of [WithTokenGrant], [WithToken] and
// [WithTokenSource] is needed to authenticate.
//
// Once connected, the client keeps its party alive and reconnects its realtime
// connections in the background. Call [Client.Disconnect] when done with it, as
// that work does not end when the client is no longer referenced.
func NewClient(opts ...Option) *Client {
	cfg := &config{presence: presence.Update{Status: presence.StatusOnline}}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}
	cfg.authClient = cmp.Or(cfg.authClient, auth.FortnitePS4USClient)
	cfg.deploymentID = cmp.Or(cfg.deploymentID, consts.DeploymentIDLiveFN)
	cfg.platform = cmp.Or(cfg.platform, consts.PlatformWindows)
	cfg.logger = cmp.Or(cfg.logger, slog.Default())

	c := &Client{config: cfg}
	c.events.Logger = cfg.logger
	c.header.Store(&http.Header{})
	c.initTokenSources()

	accountHTTP := auth.WrapHTTPClient(cfg.httpClient, c.accountTokens, c.defaultHeader)
	eosHTTP := auth.WrapHTTPClient(cfg.httpClient, c.eosTokens, c.defaultHeader)
	eosConnectHTTP := auth.WrapHTTPClient(cfg.httpClient, c.eosConnectTokens, c.defaultHeader)

	c.Services = &ClientServices{
		Account:       account.New(accountHTTP),
		Affiliate:     affiliate.New(accountHTTP),
		Avatar:        avatars.New(accountHTTP),
		Caldera:       caldera.New(accountHTTP),
		Content:       content.New(accountHTTP),
		Discovery:     discovery.New(accountHTTP),
		EOS:           eos.New(eosHTTP),
		Fortnite:      fortnite.New(accountHTTP),
		Friend:        friends.New(accountHTTP),
		Fulfillment:   fulfillment.New(accountHTTP),
		GlobalProfile: globalprofile.New(accountHTTP),
		Hotconfig:     hotconfig.New(accountHTTP),
		Interactions:  interactions.New(accountHTTP),
		Lightswitch:   lightswitch.New(accountHTTP),
		Link:          links.New(accountHTTP),
		Locker:        locker.New(eosConnectHTTP, cfg.deploymentID),
		Party:         party.New(accountHTTP),
		Presence:      presence.New(accountHTTP),
		PRM:           prm.New(accountHTTP),
		PublicKey:     publickey.New(accountHTTP),
		Stats:         stats.New(accountHTTP),
		Tournaments:   tournaments.New(accountHTTP),
		UserSearch:    usersearch.New(accountHTTP),
	}

	c.xmpp = xmpp.New(xmpp.Config{
		Tokens:     identifiedTokenSource{c.accountTokens, c},
		OnEvent:    c.dispatch,
		Platform:   cfg.platform,
		HTTPClient: cfg.httpClient,
		Logger:     cfg.logger,
	})
	c.stomp = stomp.New(stomp.Config{
		Tokens:       identifiedTokenSource{c.eosTokens, c},
		OnEvent:      c.dispatch,
		DeploymentID: cfg.deploymentID,
		HTTPClient:   cfg.httpClient,
		Logger:       cfg.logger,
	})
	return c
}

// AuthClient returns the OAuth client the account is authenticated with.
func (c *Client) AuthClient() *auth.AuthClient {
	return c.config.authClient
}

// Token returns a valid access token of the account, authenticating if needed.
func (c *Client) Token(ctx context.Context) (*auth.Token, error) {
	return c.accountTokens.Token(ctx)
}

// SetHeader sets a default header of all requests. An empty value removes it.
func (c *Client) SetHeader(name, value string) {
	c.headerMu.Lock()
	defer c.headerMu.Unlock()

	header := c.header.Load().Clone()
	if value == "" {
		header.Del(name)
	} else {
		header.Set(name, value)
	}
	c.header.Store(&header)
}

func (c *Client) defaultHeader() http.Header {
	return *c.header.Load()
}

func (c *Client) backgroundContext() context.Context {
	c.bgMu.Lock()
	defer c.bgMu.Unlock()
	if c.bgCtx == nil {
		c.bgCtx, c.bgCancel = context.WithCancel(context.Background())
	}
	return c.bgCtx
}

func (c *Client) cancelBackground() {
	c.bgMu.Lock()
	cancel := c.bgCancel
	c.bgCtx, c.bgCancel = nil, nil
	c.bgMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Connect logs in and makes the client identify itself as the current version
// of the game. It then opens the connections that were enabled using [WithXMPP]
// and [WithSTOMP], unless they already are open, and creates a party if
// [WithParty] is used. Without these, calling it is optional but reports invalid
// credentials early.
//
// If any of this fails, no connection that Connect opened is left open.
// The client stays logged in, so Connect can be called again. Add event
// listeners beforehand to not miss any events.
func (c *Client) Connect(ctx context.Context) error {
	verified, err := c.Services.Account.VerifyToken(ctx, false)
	if err != nil {
		return fmt.Errorf("verify token: %w", err)
	}
	c.me.Store(nil)
	if verified.AccountID != "" {
		if _, err := c.fetchMe(ctx, verified.AccountID); err != nil {
			return err
		}
	}

	version, err := c.Services.Fortnite.GetMCPVersion(ctx)
	if err != nil {
		return fmt.Errorf("fetch game version: %w", err)
	}
	c.SetHeader("User-Agent", fmt.Sprintf(
		"Fortnite/++Fortnite+%s-CL-%s Windows/10.0.26100.1.256.64bit",
		version.Branch, version.CLN,
	))
	return c.openConnections(ctx)
}

// openConnections opens the connections and creates the party that were enabled
// by options.
func (c *Client) openConnections(ctx context.Context) (err error) {
	var opened []func()
	defer func() {
		if err != nil {
			for i := len(opened) - 1; i >= 0; i-- {
				opened[i]()
			}
		}
	}()

	if c.config.openXMPP {
		switch err := c.OpenXMPP(ctx); {
		case err == nil:
			opened = append(opened, c.CloseXMPP)
		case !errors.Is(err, xmpp.ErrAlreadyOpen):
			return err
		}
	}
	// This comes last because it makes the account appear online.
	if c.config.openSTOMP {
		switch err := c.OpenSTOMP(ctx); {
		case err == nil:
			opened = append(opened, c.CloseSTOMP)
		case !errors.Is(err, stomp.ErrAlreadyOpen):
			return err
		}
	}
	return c.keepParty(ctx)
}

// Disconnect leaves the party, closes all connections and logs out, which invalidates the tokens
// of the client. It can be used again if its token grant is repeatable.
func (c *Client) Disconnect(ctx context.Context) error {
	// Cancel background tasks first so in-flight HTTP calls do not hold locks.
	c.cancelBackground()

	var errs []error
	if err := c.closeParty(ctx); err != nil {
		errs = append(errs, fmt.Errorf("leave party: %w", err))
	}
	c.CloseXMPP()
	c.CloseSTOMP()
	// Cancel anything triggered by events arriving before connections closed.
	c.cancelBackground()
	c.presence.clear()
	c.party.member.clear()
	c.signer.clear()

	// There is no need to log in only to log out again.
	if tok := c.eosCache.Cached(); tok.ValidWithDelta(0) {
		if err := c.Services.EOS.RevokeToken(ctx, tok.AccessToken); err != nil {
			errs = append(errs, fmt.Errorf("revoke EOS token: %w", err))
		}
	}
	if tok := c.accountCache.Cached(); tok.ValidWithDelta(0) {
		if err := c.Services.Account.KillSession(ctx, tok.AccessToken, false); err != nil {
			errs = append(errs, fmt.Errorf("kill session: %w", err))
		}
	}

	c.eosConnectCache.Clear()
	c.eosCache.Clear()
	c.accountCache.Clear()
	c.me.Store(nil)
	return errors.Join(errs...)
}
