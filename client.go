package fortgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/avatars"
	"github.com/8h9x/fortgo/caldera"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/fortnite"
	"github.com/8h9x/fortgo/friends"
	"github.com/8h9x/fortgo/fulfillment"
	"github.com/8h9x/fortgo/links"
	"github.com/8h9x/fortgo/locker"
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/publickey"
	"github.com/8h9x/fortgo/usersearch"
)

type config struct {
	httpClient            *http.Client
	tokenSource           auth.TokenSource
	initialToken          *auth.Token
	eosTokenSource        auth.TokenSource
	eosConnectTokenSource auth.TokenSource
	authClient            *auth.AuthClient
	tokenGrant            auth.TokenGrant
	onTokenRefresh        auth.OnTokenRefresh
	deploymentID          string
}

type ClientServices struct {
	Account     *account.Client
	Avatar      *avatars.Client
	Caldera     *caldera.Client
	EOS         *eos.Client
	Fortnite    *fortnite.Client
	Friend      *friends.Client
	Fulfillment *fulfillment.Client
	Link        *links.Client
	Locker      *locker.Client
	Party       *party.Client
	PublicKey   *publickey.Client
	UserSearch  *usersearch.Client
}

type Client struct {
	Me *ClientUser

	mu       sync.RWMutex
	headerMu sync.RWMutex
	config   *config
	Header   http.Header

	accountTokens    auth.TokenSource
	eosTokens        auth.TokenSource
	eosConnectTokens auth.TokenSource
	accountCache     *auth.ReuseTokenSource
	eosCache         *auth.ReuseTokenSource
	eosConnectCache  *auth.ReuseTokenSource

	Services *ClientServices
}

func NewClient(opts ...Option) *Client {
	cfg := &config{
		authClient:   auth.FortnitePS4USClient,
		deploymentID: consts.DeploymentIDLiveFN,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.authClient == nil {
		cfg.authClient = auth.FortnitePS4USClient
	}
	if cfg.deploymentID == "" {
		cfg.deploymentID = consts.DeploymentIDLiveFN
	}

	client := &Client{
		config: cfg,
		Header: make(http.Header),
	}

	client.Me = &ClientUser{
		client: client,
	}

	if cfg.tokenSource != nil {
		client.accountTokens = cfg.tokenSource
	} else {
		var reuseOpts []auth.ReuseOption
		if cfg.onTokenRefresh != nil {
			reuseOpts = append(reuseOpts, auth.WithOnRefresh(cfg.onTokenRefresh))
		}
		client.accountCache = auth.NewRefreshableTokenSource(cfg.initialToken, client.refreshAccountToken, reuseOpts...)
		client.accountTokens = client.accountCache
	}

	if cfg.eosTokenSource != nil {
		client.eosTokens = cfg.eosTokenSource
	} else {
		client.eosCache = auth.NewRefreshableTokenSource(nil, client.refreshEOSToken)
		client.eosTokens = client.eosCache
	}

	if cfg.eosConnectTokenSource != nil {
		client.eosConnectTokens = cfg.eosConnectTokenSource
	} else {
		client.eosConnectCache = auth.NewRefreshableTokenSource(nil, client.refreshEOSConnectToken)
		client.eosConnectTokens = client.eosConnectCache
	}

	baseHTTPClient := cfg.httpClient
	mainHTTPClient := auth.WrapHTTPClient(baseHTTPClient, client.accountTokens, client.Header, &client.headerMu)
	eosHTTPClient := auth.WrapHTTPClient(baseHTTPClient, client.eosTokens, client.Header, &client.headerMu)
	eosConnectHTTPClient := auth.WrapHTTPClient(baseHTTPClient, client.eosConnectTokens, client.Header, &client.headerMu)
	cfg.httpClient = mainHTTPClient

	client.Services = &ClientServices{
		Account:     account.New(mainHTTPClient),
		Avatar:      avatars.New(mainHTTPClient),
		Caldera:     caldera.New(mainHTTPClient),
		EOS:         eos.New(eosHTTPClient),
		Fortnite:    fortnite.New(mainHTTPClient),
		Friend:      friends.New(mainHTTPClient),
		Fulfillment: fulfillment.New(mainHTTPClient),
		Link:        links.New(mainHTTPClient),
		Locker:      locker.New(eosConnectHTTPClient),
		Party:       party.New(mainHTTPClient),
		PublicKey:   publickey.New(mainHTTPClient),
		UserSearch:  usersearch.New(mainHTTPClient),
	}

	return client
}

func (c *Client) setAccountID(accountID string) {
	if accountID == "" {
		return
	}
	c.mu.Lock()
	c.Me.id = accountID
	c.mu.Unlock()
}

func (c *Client) refreshAccountToken(ctx context.Context, prev *auth.Token) (*auth.Token, error) {
	var refreshErr error
	if prev.CanRefresh() {
		tok, err := c.Services.Account.GetToken(
			ctx,
			c.config.authClient,
			auth.TokenGrantRefreshToken(prev.RefreshToken),
			auth.TokenTypeEG1,
		)
		if err == nil {
			c.setAccountID(tok.AccountID)
			return tok.AuthToken(), nil
		}
		refreshErr = err
	}

	if c.config.tokenGrant == nil {
		if refreshErr != nil {
			return nil, refreshErr
		}
		return nil, errors.New("not authenticated: no token grant or refresh token available")
	}

	if refreshErr != nil && !auth.IsRepeatableGrant(c.config.tokenGrant) {
		return nil, refreshErr
	}

	tok, err := c.Services.Account.GetToken(
		ctx,
		c.config.authClient,
		c.config.tokenGrant,
		auth.TokenTypeEG1,
	)
	if err != nil {
		return nil, err
	}

	c.setAccountID(tok.AccountID)
	return tok.AuthToken(), nil
}

func (c *Client) refreshEOSToken(ctx context.Context, prev *auth.Token) (*auth.Token, error) {
	if prev.CanRefresh() {
		tok, err := c.Services.EOS.GetToken(
			ctx,
			c.config.authClient,
			auth.TokenGrantRefreshToken(prev.RefreshToken),
		)
		if err == nil {
			return tok.AuthToken(), nil
		}
	}

	ex, err := c.Services.Account.GetExchangeCode(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("get exchange code for EOS token: %w", err)
	}

	tok, err := c.Services.EOS.GetToken(
		ctx,
		c.config.authClient,
		auth.TokenGrantExchangeCode(ex.Code),
	)
	if err != nil {
		return nil, err
	}

	return tok.AuthToken(), nil
}

func (c *Client) refreshEOSConnectToken(ctx context.Context, _ *auth.Token) (*auth.Token, error) {
	acctTok, err := c.accountTokens.Token(ctx)
	if err != nil {
		return nil, fmt.Errorf("obtain account token for EOS connect: %w", err)
	}

	tok, err := c.Services.EOS.GetConnectToken(
		ctx,
		c.config.authClient,
		acctTok.AccessToken,
		c.config.deploymentID,
		"",
	)
	if err != nil {
		return nil, fmt.Errorf("fetch EOS connect token: %w", err)
	}

	return tok.AuthToken(), nil
}

func (c *Client) AuthClient() *auth.AuthClient {
	return c.config.authClient
}

func (c *Client) Token(ctx context.Context) (*auth.Token, error) {
	if c.accountTokens == nil {
		return nil, errors.New("not authenticated: no account token source configured")
	}
	return c.accountTokens.Token(ctx)
}

func (c *Client) Connect(ctx context.Context) error {
	tok, err := c.Token(ctx)
	if err != nil {
		return fmt.Errorf("get token: %w", err)
	}

	verifyRes, err := c.Services.Account.VerifyToken(ctx, false)
	if err != nil {
		return fmt.Errorf("verify token: %w", err)
	}

	accountID := tok.AccountID
	if accountID == "" {
		accountID = verifyRes.AccountID
	}
	c.setAccountID(accountID)

	mcpVersionData, err := c.Services.Fortnite.GetMCPVersion(ctx)
	if err != nil {
		return fmt.Errorf("fetch mcp version: %w", err)
	}

	c.headerMu.Lock()
	c.Header.Set("User-Agent", fmt.Sprintf(
		"Fortnite/++Fortnite+%s-CL-%s Windows/10.0.26100.1.256.64bit",
		mcpVersionData.Branch, mcpVersionData.CLN,
	))
	c.headerMu.Unlock()

	return nil
}

func (c *Client) Disconnect(ctx context.Context) error {
	var tok *auth.Token
	if c.accountCache != nil {
		tok = c.accountCache.Cached()
	} else if c.accountTokens != nil {
		tok, _ = c.accountTokens.Token(ctx)
	}

	var killErr error
	if tok != nil && tok.AccessToken != "" {
		killErr = c.Services.Account.KillSession(ctx, tok.AccessToken, false)
	}

	if c.accountCache != nil {
		c.accountCache.Clear()
	}
	if c.eosCache != nil {
		c.eosCache.Clear()
	}
	if c.eosConnectCache != nil {
		c.eosConnectCache.Clear()
	}

	c.mu.Lock()
	c.Me.id = ""
	c.mu.Unlock()

	return killErr
}

func (c *Client) GetMnemonic(mnemonic string, mnemonicType links.MnemonicType, version int) (Mnemonic, error) {
	res, err := c.Services.Link.GetMnemonicInfo(context.Background(), "fn", mnemonic, mnemonicType, version)
	if err != nil {
		return Mnemonic{}, err
	}

	return Mnemonic{c, res}, nil
}

func (c *Client) ComposeProfileOperation(operation string, profileID string, payload string) (*http.Response, error) {
	return c.ComposeProfileOperationWithRoute(fortnite.ProfileRouteClient, operation, profileID, payload)
}

func (c *Client) ProfileOperation(operation string, profileID string, payload any) (*http.Response, error) {
	return c.ProfileOperationWithRoute(fortnite.ProfileRouteClient, operation, profileID, payload)
}

func (c *Client) ComposeProfileOperationWithRoute(route fortnite.ProfileRoute, operation string, profileID string, payload string) (*http.Response, error) {
	tok, err := c.Token(context.Background())
	if err != nil {
		return nil, err
	}
	accountID := tok.AccountID
	if accountID == "" {
		accountID = c.Me.ID()
	}
	if accountID == "" {
		return nil, errors.New("not authenticated: account ID is unavailable")
	}
	return c.Services.Fortnite.ComposeProfileOperationWithRoute(context.Background(), accountID, route, operation, profileID, payload)
}

func (c *Client) ProfileOperationWithRoute(route fortnite.ProfileRoute, operation string, profileID string, payload any) (*http.Response, error) {
	tok, err := c.Token(context.Background())
	if err != nil {
		return nil, err
	}
	accountID := tok.AccountID
	if accountID == "" {
		accountID = c.Me.ID()
	}
	if accountID == "" {
		return nil, errors.New("not authenticated: account ID is unavailable")
	}
	return c.Services.Fortnite.ProfileOperationWithRoute(context.Background(), accountID, route, operation, profileID, payload)
}
