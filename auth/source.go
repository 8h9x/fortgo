package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

type TokenSource interface {
	Token(ctx context.Context) (*Token, error)
}

type TokenSourceFunc func(ctx context.Context) (*Token, error)

func (f TokenSourceFunc) Token(ctx context.Context) (*Token, error) {
	return f(ctx)
}

type OnTokenRefresh func(token Token)

func StaticTokenSource(token *Token) TokenSource {
	var tokCopy *Token
	if token != nil {
		c := *token
		tokCopy = &c
	}
	return TokenSourceFunc(func(ctx context.Context) (*Token, error) {
		if tokCopy == nil || tokCopy.AccessToken == "" {
			return nil, errors.New("not authenticated: token is empty")
		}
		c := *tokCopy
		return &c, nil
	})
}

type ReuseOption func(*ReuseTokenSource)

func WithExpiryDelta(d time.Duration) ReuseOption {
	return func(r *ReuseTokenSource) {
		r.expiryDelta = d
	}
}

func WithOnRefresh(fn OnTokenRefresh) ReuseOption {
	return func(r *ReuseTokenSource) {
		r.onRefresh = fn
	}
}

type ReuseTokenSource struct {
	mu          sync.Mutex
	token       *Token
	refresh     func(ctx context.Context, prev *Token) (*Token, error)
	expiryDelta time.Duration
	onRefresh   OnTokenRefresh
}

func NewReuseTokenSource(initial *Token, src TokenSource, opts ...ReuseOption) *ReuseTokenSource {
	return NewRefreshableTokenSource(initial, func(ctx context.Context, _ *Token) (*Token, error) {
		if src == nil {
			return nil, errors.New("not authenticated: no token source configured")
		}
		return src.Token(ctx)
	}, opts...)
}

func NewRefreshableTokenSource(initial *Token, refresh func(ctx context.Context, prev *Token) (*Token, error), opts ...ReuseOption) *ReuseTokenSource {
	r := &ReuseTokenSource{
		refresh:     refresh,
		expiryDelta: DefaultExpiryDelta,
	}
	if initial != nil && initial.AccessToken != "" {
		c := *initial
		r.token = &c
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

func (r *ReuseTokenSource) Token(ctx context.Context) (*Token, error) {
	r.mu.Lock()
	if r.token.ValidWithDelta(r.expiryDelta) {
		c := *r.token
		r.mu.Unlock()
		return &c, nil
	}

	if r.refresh == nil {
		r.mu.Unlock()
		return nil, errors.New("not authenticated: no token refresh function configured")
	}

	var prev *Token
	if r.token != nil {
		c := *r.token
		prev = &c
	}

	tok, err := r.refresh(ctx, prev)
	if err != nil {
		r.mu.Unlock()
		return nil, err
	}
	if tok == nil || tok.AccessToken == "" {
		r.mu.Unlock()
		return nil, errors.New("token source returned empty token")
	}

	stored := *tok
	r.token = &stored
	ret := *tok
	onRefresh := r.onRefresh
	r.mu.Unlock()

	if onRefresh != nil {
		onRefresh(ret)
	}

	return &ret, nil
}

func (r *ReuseTokenSource) Cached() *Token {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.token == nil {
		return nil
	}
	c := *r.token
	return &c
}

func (r *ReuseTokenSource) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.token = nil
}
