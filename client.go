package fortgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/8h9x/fortgo/account"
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
	httpClient  *http.Client
	tokenSource TokenSource
	authClient  *account.AuthClient
	tokenGrant  account.TokenGrant
}

type Client struct {
	Me *ClientUser

	mu             sync.RWMutex
	headerMu       sync.RWMutex
	config         *config
	Header         http.Header
	CredentialsMap map[string]*account.Token
	OnTokenRefresh OnTokenRefresh

	tokenSource           *ClientTokenSource
	tokenSourceEOS        *ClientTokenSourceEOS
	tokenSourceEOSConnect *ClientTokenSourceEOSConnect

	AccountService     *account.Client
	AvatarService      *avatars.Client
	CalderaService     *caldera.Client
	EOS                *eos.Client
	FortniteService    *fortnite.Client
	FriendService      *friends.Client
	FulfillmentService *fulfillment.Client
	LinkService        *links.Client
	LockerService      *locker.Client
	PartyService       *party.Client
	PublicKeyService   *publickey.Client
	UserSearchService  *usersearch.Client
}

type ClientTokenSource struct {
	mu    sync.RWMutex
	token *account.Token
}

func (s *ClientTokenSource) Token(ctx context.Context) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.token == nil {
		return "", errors.New("not authenticated: account token is nil")
	}
	return s.token.AccessToken, nil
}

func (s *ClientTokenSource) setToken(token *account.Token) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
}

type ClientTokenSourceEOS struct {
	mu    sync.RWMutex
	token *eos.Token
}

func (s *ClientTokenSourceEOS) Token(ctx context.Context) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.token == nil {
		return "", errors.New("not authenticated: EOS token is nil")
	}
	return s.token.AccessToken, nil
}

func (s *ClientTokenSourceEOS) setToken(token *eos.Token) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
}

type ClientTokenSourceEOSConnect struct {
	mu           sync.Mutex
	client       *Client
	token        *eos.ConnectToken
	deploymentID string
}

func (s *ClientTokenSourceEOSConnect) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	tok := s.token
	s.mu.Unlock()

	if tok != nil && (tok.ExpiresAt.IsZero() || time.Until(tok.ExpiresAt) > 60*time.Second) {
		return tok.AccessToken, nil
	}

	creds := s.client.CurrentCredentials()
	if creds == nil || creds.AccessToken == "" {
		return "", errors.New("not authenticated: cannot obtain EOS connect token without account credentials")
	}

	connectTok, err := s.client.EOS.GetConnectToken(s.client.AuthClient(), creds.AccessToken, s.deploymentID, "")
	if err != nil {
		return "", fmt.Errorf("fetch EOS connect token: %w", err)
	}

	s.mu.Lock()
	s.token = &connectTok
	s.mu.Unlock()

	return connectTok.AccessToken, nil
}

func (s *ClientTokenSourceEOSConnect) setToken(token *eos.ConnectToken) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
}

func NewClient(opts ...Option) *Client {
	tokenSource := &ClientTokenSource{}
	tokenSourceEOS := &ClientTokenSourceEOS{}

	cfg := &config{
		authClient: account.FortnitePS4USClient,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	client := &Client{
		config:         cfg,
		Header:         make(http.Header),
		CredentialsMap: make(map[string]*account.Token),
		tokenSource:    tokenSource,
		tokenSourceEOS: tokenSourceEOS,
	}

	client.tokenSourceEOSConnect = &ClientTokenSourceEOSConnect{
		client:       client,
		deploymentID: consts.DeploymentIDLiveFN,
	}

	activeTokenSource := TokenSource(tokenSource)
	if cfg.tokenSource != nil {
		activeTokenSource = cfg.tokenSource
	}

	baseHTTPClient := cfg.httpClient
	mainHTTPClient := wrapHTTPClient(baseHTTPClient, activeTokenSource, client.Header, &client.headerMu)
	eosHTTPClient := wrapHTTPClient(baseHTTPClient, tokenSourceEOS, client.Header, &client.headerMu)
	eosConnectHTTPClient := wrapHTTPClient(baseHTTPClient, client.tokenSourceEOSConnect, client.Header, &client.headerMu)
	cfg.httpClient = mainHTTPClient

	client.Me = &ClientUser{
		client: client,
	}

	client.AccountService = account.New(mainHTTPClient)
	client.AvatarService = avatars.New(mainHTTPClient)
	client.CalderaService = caldera.New(mainHTTPClient)
	client.EOS = eos.New(eosHTTPClient)
	client.FortniteService = fortnite.New(mainHTTPClient)
	client.FriendService = friends.New(mainHTTPClient)
	client.FulfillmentService = fulfillment.New(mainHTTPClient)
	client.LinkService = links.New(mainHTTPClient)
	client.LockerService = locker.New(eosConnectHTTPClient)
	client.PartyService = party.New(mainHTTPClient)
	client.PublicKeyService = publickey.New(mainHTTPClient)
	client.UserSearchService = usersearch.New(mainHTTPClient)

	return client
}

func (c *Client) AuthClient() *account.AuthClient {
	return c.config.authClient
}

func (c *Client) SetEOSToken(token eos.Token) {
	c.tokenSourceEOS.setToken(&token)
}

func (c *Client) SetEOSConnectToken(token eos.ConnectToken) {
	c.tokenSourceEOSConnect.setToken(&token)
}

func (c *Client) ConnectWithToken(token account.Token) error {
	tokCopy := token
	c.tokenSource.setToken(&tokCopy)

	c.mu.Lock()
	c.CredentialsMap[c.config.authClient.ID] = &tokCopy
	c.mu.Unlock()

	verifyRes, err := c.AccountService.VerifyToken(false)
	if err != nil {
		return fmt.Errorf("verify token: %w", err)
	}

	accountID := token.AccountID
	if accountID == "" {
		accountID = verifyRes.AccountID
	}

	c.mu.Lock()
	c.Me.id = accountID
	c.mu.Unlock()

	mcpVersionData, err := c.FortniteService.GetMCPVersion()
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

func (c *Client) Connect() error {
	if c.config.tokenGrant == nil {
		return errors.New("token grant is required")
	}

	token, err := c.AccountService.GetToken(
		c.config.authClient,
		c.config.tokenGrant,
		account.TokenTypeEG1,
	)
	if err != nil {
		return fmt.Errorf("get token: %w", err)
	}

	return c.ConnectWithToken(token)
}

func (c *Client) CurrentCredentials() *account.Token {
	c.mu.RLock()
	credentials := c.CredentialsMap[c.config.authClient.ID]
	if credentials == nil {
		c.mu.RUnlock()
		return nil
	}
	credCopy := *credentials
	c.mu.RUnlock()

	if !credCopy.ExpiresAt.IsZero() && time.Until(credCopy.ExpiresAt) > 60*time.Second {
		return &credCopy
	}

	if _, err := c.AccountService.VerifyToken(false); err == nil {
		return &credCopy
	}

	if credCopy.RefreshToken == "" {
		return &credCopy
	}

	token, err := c.AccountService.GetToken(
		c.AuthClient(),
		account.TokenGrantRefreshToken(credCopy.RefreshToken),
		account.TokenTypeEG1,
	)
	if err != nil {
		return &credCopy
	}

	tokCopy := token
	c.mu.Lock()
	c.CredentialsMap[c.config.authClient.ID] = &tokCopy
	c.tokenSource.setToken(&tokCopy)
	if tokCopy.AccountID != "" {
		c.Me.id = tokCopy.AccountID
	}
	onRefresh := c.OnTokenRefresh
	c.mu.Unlock()

	if onRefresh != nil {
		onRefresh(tokCopy)
	}

	return &tokCopy
}

func (c *Client) GetMnemonic(mnemonic string, mnemonicType links.MnemonicType, version int) (Mnemonic, error) {
	res, err := c.LinkService.GetMnemonicInfo("fn", mnemonic, mnemonicType, version)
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
	creds := c.CurrentCredentials()
	if creds == nil {
		return nil, errors.New("not authenticated")
	}
	return c.FortniteService.ComposeProfileOperationWithRoute(creds.AccountID, route, operation, profileID, payload)
}

func (c *Client) ProfileOperationWithRoute(route fortnite.ProfileRoute, operation string, profileID string, payload any) (*http.Response, error) {
	creds := c.CurrentCredentials()
	if creds == nil {
		return nil, errors.New("not authenticated")
	}
	return c.FortniteService.ProfileOperationWithRoute(creds.AccountID, route, operation, profileID, payload)
}
