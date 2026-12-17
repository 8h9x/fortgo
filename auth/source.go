package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrNotAuthenticated is returned when no token is available and there is no
// way of obtaining one.
var ErrNotAuthenticated = errors.New("not authenticated")

// TokenSource is anything that can supply a token. It is the counterpart of
// golang.org/x/oauth2's TokenSource with a context, and must be safe for
// concurrent use.
type TokenSource interface {
	Token(ctx context.Context) (*Token, error)
}

// Invalidator is implemented by token sources that cache tokens. Invalidate
// reports that accessToken was rejected, so that the next call to Token
// fetches a new one.
type Invalidator interface {
	Invalidate(accessToken string)
}

// Invalidate tells src that accessToken was rejected, if src caches tokens.
func Invalidate(src TokenSource, accessToken string) {
	if i, ok := src.(Invalidator); ok {
		i.Invalidate(accessToken)
	}
}

// TokenSourceFunc adapts a function to a [TokenSource].
type TokenSourceFunc func(ctx context.Context) (*Token, error)

// Token implements [TokenSource].
func (f TokenSourceFunc) Token(ctx context.Context) (*Token, error) {
	return f(ctx)
}

// StaticTokenSource returns a source that always supplies token.
func StaticTokenSource(token *Token) TokenSource {
	token = token.clone()
	return TokenSourceFunc(func(context.Context) (*Token, error) {
		if token == nil || token.AccessToken == "" {
			return nil, ErrNotAuthenticated
		}
		return token.clone(), nil
	})
}

// RefreshFunc obtains a new token. prev is the last known token, which may
// have expired or be nil.
type RefreshFunc func(ctx context.Context, prev *Token) (*Token, error)

// OnTokenRefresh is called with every new token a [ReuseTokenSource] obtains.
type OnTokenRefresh func(token Token)

// ReuseOption configures a [ReuseTokenSource].
type ReuseOption func(*ReuseTokenSource)

// WithExpiryDelta sets how long before its expiry a token is replaced. Negative
// durations are treated as zero. The default is [DefaultExpiryDelta].
func WithExpiryDelta(d time.Duration) ReuseOption {
	return func(r *ReuseTokenSource) {
		r.expiryDelta = max(d, 0)
	}
}

// WithOnRefresh registers a function that is called after every refresh, for
// example to persist the token. Further refreshes wait for it to return, so that
// tokens are reported in the order they were obtained.
func WithOnRefresh(fn OnTokenRefresh) ReuseOption {
	return func(r *ReuseTokenSource) {
		r.onRefresh = fn
	}
}

// ReuseTokenSource caches a token and replaces it when it expires. Concurrent
// callers share a single refresh.
type ReuseTokenSource struct {
	refresh     RefreshFunc
	expiryDelta time.Duration
	onRefresh   OnTokenRefresh

	// refreshing is a lock that, unlike a mutex, can be abandoned when the
	// context of a waiting caller ends.
	refreshing chan struct{}

	mu    sync.Mutex // guards token and gen
	token *Token
	gen   uint64 // incremented by Clear to discard concurrent in-flight refreshes
}

// NewReuseTokenSource returns a source that supplies initial, which may be nil,
// while it is valid and tokens from src from then on.
func NewReuseTokenSource(initial *Token, src TokenSource, opts ...ReuseOption) *ReuseTokenSource {
	return NewRefreshableTokenSource(initial, func(ctx context.Context, _ *Token) (*Token, error) {
		if src == nil {
			return nil, ErrNotAuthenticated
		}
		return src.Token(ctx)
	}, opts...)
}

// NewRefreshableTokenSource is like [NewReuseTokenSource], but passes the
// previous token to refresh so that its refresh token can be used.
func NewRefreshableTokenSource(initial *Token, refresh RefreshFunc, opts ...ReuseOption) *ReuseTokenSource {
	r := &ReuseTokenSource{
		refresh:     refresh,
		expiryDelta: DefaultExpiryDelta,
		refreshing:  make(chan struct{}, 1),
		token:       initial.clone(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// Token returns the cached token, refreshing it first if necessary.
func (r *ReuseTokenSource) Token(ctx context.Context) (*Token, error) {
	if token := r.Cached(); token.ValidWithDelta(r.expiryDelta) {
		return token, nil
	}

	select {
	case r.refreshing <- struct{}{}:
		defer func() { <-r.refreshing }()
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}

	// Another caller may have refreshed the token in the meantime.
	r.mu.Lock()
	prev := r.token.clone()
	startGen := r.gen
	r.mu.Unlock()
	if prev.ValidWithDelta(r.expiryDelta) {
		return prev, nil
	}
	if r.refresh == nil {
		return nil, ErrNotAuthenticated
	}

	token, err := r.refresh(ctx, prev)
	if err != nil {
		return nil, err
	}
	if token == nil || token.AccessToken == "" {
		return nil, errors.New("token source returned an empty token")
	}

	r.mu.Lock()
	cleared := r.gen != startGen
	if !cleared {
		r.token = token.clone()
	}
	r.mu.Unlock()

	if !cleared && r.onRefresh != nil {
		r.onRefresh(*token)
	}
	return token.clone(), nil
}

// Cached returns the current token without refreshing it. It is nil if there is
// none, and may have expired.
func (r *ReuseTokenSource) Cached() *Token {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.token.clone()
}

// Invalidate implements [Invalidator]. It keeps the refresh token, and has no
// effect if accessToken has already been replaced.
func (r *ReuseTokenSource) Invalidate(accessToken string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.token != nil && r.token.AccessToken == accessToken {
		r.token.AccessToken = ""
	}
}

// Clear forgets the current token, including its refresh token.
func (r *ReuseTokenSource) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.token = nil
	r.gen++
}
