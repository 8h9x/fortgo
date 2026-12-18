package fortgo

import (
	"context"
	"fmt"

	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/auth"
)

// initTokenSources creates the caches, which exist even if the user supplied
// their own token source, so that they can be cleared without having to check.
func (c *Client) initTokenSources() {
	cfg := c.config

	c.eosCache = auth.NewRefreshableTokenSource(nil, c.refreshEOSToken)
	c.eosTokens = c.eosCache
	if cfg.eosTokenSource != nil {
		c.eosTokens = cfg.eosTokenSource
	}

	c.eosConnectCache = auth.NewRefreshableTokenSource(nil, c.refreshEOSConnectToken)
	c.eosConnectTokens = c.eosConnectCache
	if cfg.eosConnectTokenSource != nil {
		c.eosConnectTokens = cfg.eosConnectTokenSource
	}

	if cfg.tokenSource != nil {
		c.accountCache = auth.NewRefreshableTokenSource(nil, c.refreshAccountToken)
		c.accountTokens = cfg.tokenSource
		return
	}
	var opts []auth.ReuseOption
	if cfg.onTokenRefresh != nil {
		opts = append(opts, auth.WithOnRefresh(cfg.onTokenRefresh))
	}
	c.accountCache = auth.NewRefreshableTokenSource(cfg.initialToken, c.refreshAccountToken, opts...)
	c.accountTokens = c.accountCache
}

// refreshAccountToken uses the refresh token if there is one, and otherwise the
// token grant the client was created with.
func (c *Client) refreshAccountToken(ctx context.Context, prev *auth.Token) (*auth.Token, error) {
	grant := c.config.tokenGrant

	if prev.CanRefresh() {
		tok, err := c.Services.Account.GetToken(ctx, c.config.authClient, auth.TokenGrantRefreshToken(prev.RefreshToken), auth.TokenTypeEG1)
		if err == nil {
			return tok.AuthToken(), nil
		}
		// Grants such as an exchange code have already been used up.
		if !auth.IsRepeatableGrant(grant) {
			return nil, fmt.Errorf("refresh token: %w", err)
		}
	}

	if grant == nil {
		return nil, auth.ErrNotAuthenticated
	}
	tok, err := c.Services.Account.GetToken(ctx, c.config.authClient, grant, auth.TokenTypeEG1)
	if err != nil {
		return nil, err
	}
	return tok.AuthToken(), nil
}

// refreshEOSToken uses the refresh token if there is one, and otherwise
// exchanges the account token.
func (c *Client) refreshEOSToken(ctx context.Context, prev *auth.Token) (*auth.Token, error) {
	if prev.CanRefresh() {
		tok, err := c.Services.EOS.GetDeploymentToken(ctx, c.config.authClient, auth.TokenGrantRefreshToken(prev.RefreshToken), c.config.deploymentID)
		if err == nil {
			return tok.AuthToken(), nil
		}
	}

	exchange, err := c.Services.Account.GetExchangeCode(ctx, account.ExchangeCodeOptions{})
	if err != nil {
		return nil, fmt.Errorf("get exchange code for EOS token: %w", err)
	}
	tok, err := c.Services.EOS.GetDeploymentToken(ctx, c.config.authClient, auth.TokenGrantExchangeCode(exchange.Code), c.config.deploymentID)
	if err != nil {
		return nil, fmt.Errorf("get EOS token: %w", err)
	}
	return tok.AuthToken(), nil
}

func (c *Client) refreshEOSConnectToken(ctx context.Context, _ *auth.Token) (*auth.Token, error) {
	accountToken, err := c.Token(ctx)
	if err != nil {
		return nil, fmt.Errorf("get account token for EOS Connect: %w", err)
	}
	tok, err := c.Services.EOS.GetConnectToken(ctx, c.config.authClient, accountToken.AccessToken, c.config.deploymentID, "")
	if err != nil {
		return nil, fmt.Errorf("get EOS Connect token: %w", err)
	}
	return tok.AuthToken(), nil
}

// identifiedTokenSource adds the account ID to tokens that lack it, which those
// supplied by the user may.
type identifiedTokenSource struct {
	auth.TokenSource
	client *Client
}

func (s identifiedTokenSource) Token(ctx context.Context) (*auth.Token, error) {
	tok, err := s.TokenSource.Token(ctx)
	if err != nil || tok == nil || tok.AccountID != "" {
		return tok, err
	}
	accountID, err := s.client.accountID(ctx)
	if err != nil {
		return nil, err
	}
	identified := *tok
	identified.AccountID = accountID
	return &identified, nil
}

func (s identifiedTokenSource) Invalidate(accessToken string) {
	auth.Invalidate(s.TokenSource, accessToken)
}
