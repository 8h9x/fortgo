package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestReuseTokenSource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var refreshes atomic.Int32
		src := NewRefreshableTokenSource(nil, func(ctx context.Context, prev *Token) (*Token, error) {
			time.Sleep(time.Second)
			n := refreshes.Add(1)
			if n > 1 && (prev == nil || prev.RefreshToken != "refresh") {
				t.Errorf("previous token = %+v", prev)
			}
			return &Token{
				AccessToken:  strconv.Itoa(int(n)),
				RefreshToken: "refresh",
				ExpiresAt:    time.Now().Add(time.Hour),
			}, nil
		})
		expect := func(want string) {
			t.Helper()
			if tok, err := src.Token(t.Context()); err != nil || tok.AccessToken != want {
				t.Errorf("token = %+v, %v, want %s", tok, err, want)
			}
		}

		// Concurrent callers share a refresh.
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() { expect("1") })
		}
		wg.Wait()

		// A caller does not wait longer than its context allows.
		src.Invalidate("1")
		go src.Token(context.Background())
		synctest.Wait()
		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
		defer cancel()
		if _, err := src.Token(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v", err)
		}
		expect("2")

		// Only the current token can be invalidated.
		src.Invalidate("1")
		expect("2")

		time.Sleep(time.Hour)
		expect("3")
	})
}

func TestTransportDoesNotLeakToken(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("token was sent to another host: %s", got)
		}
	}))
	defer other.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	defer origin.Close()

	client := NewHTTPClient(StaticTokenSource(&Token{AccessToken: "secret"}))
	res, err := client.Get(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
}

func TestTransportInvalidatesRejectedToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer new" {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer srv.Close()

	client := NewHTTPClient(NewRefreshableTokenSource(&Token{AccessToken: "revoked"}, func(context.Context, *Token) (*Token, error) {
		return &Token{AccessToken: "new"}, nil
	}))
	for _, want := range []int{http.StatusUnauthorized, http.StatusOK} {
		res, err := client.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("status = %d, want %d", res.StatusCode, want)
		}
	}
}

type trackingBody struct {
	io.Reader
	closed bool
}

func (b *trackingBody) Close() error {
	b.closed = true
	return nil
}

func TestTransportEdgeCases(t *testing.T) {
	// Nil request header + non-canonical default header key.
	var gotUA, gotAuth string
	var authCount int
	tr := &Transport{
		Base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotUA = r.Header.Get("User-Agent")
			gotAuth = r.Header.Get("Authorization")
			authCount = len(r.Header.Values("Authorization"))
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: r}, nil
		}),
		Source: StaticTokenSource(&Token{AccessToken: "tok"}),
		Header: func() http.Header {
			return http.Header{"user-agent": {"custom-ua"}}
		},
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header = nil
	res, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if gotUA != "custom-ua" || gotAuth != "Bearer tok" || authCount != 1 {
		t.Errorf("ua=%q auth=%q count=%d", gotUA, gotAuth, authCount)
	}

	// Custom TokenSource returning (nil, nil) closes body and returns error.
	body := &trackingBody{Reader: strings.NewReader("payload")}
	trNil := &Transport{
		Base:   roundTripFunc(func(r *http.Request) (*http.Response, error) { return nil, errors.New("should not run") }),
		Source: TokenSourceFunc(func(context.Context) (*Token, error) { return nil, nil }),
	}
	req2, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://example.com", body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := trNil.RoundTrip(req2); err == nil {
		t.Error("expected error for nil token")
	}
	if !body.closed {
		t.Error("request body was not closed on empty token error")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestReuseTokenSourceEdgeCases(t *testing.T) {
	// Nil refresh func returns ErrNotAuthenticated instead of panicking.
	if _, err := NewRefreshableTokenSource(nil, nil).Token(t.Context()); !errors.Is(err, ErrNotAuthenticated) {
		t.Errorf("err = %v, want ErrNotAuthenticated", err)
	}

	// Negative expiryDelta is clamped to zero so expired tokens are not reused.
	expired := &Token{AccessToken: "old", ExpiresAt: time.Now().Add(-time.Minute)}
	src := NewRefreshableTokenSource(expired, func(context.Context, *Token) (*Token, error) {
		return &Token{AccessToken: "fresh", ExpiresAt: time.Now().Add(time.Hour)}, nil
	}, WithExpiryDelta(-time.Hour))
	tok, err := src.Token(t.Context())
	if err != nil || tok.AccessToken != "fresh" {
		t.Errorf("token = %+v, %v, want fresh", tok, err)
	}

	// Clear during an in-flight refresh prevents repopulating the cache or firing onRefresh.
	started := make(chan struct{})
	release := make(chan struct{})
	var onRefreshCalled atomic.Bool
	r := NewRefreshableTokenSource(nil, func(context.Context, *Token) (*Token, error) {
		close(started)
		<-release
		return &Token{AccessToken: "stale", ExpiresAt: time.Now().Add(time.Hour)}, nil
	}, WithOnRefresh(func(Token) { onRefreshCalled.Store(true) }))

	done := make(chan error, 1)
	go func() {
		_, err := r.Token(t.Context())
		done <- err
	}()
	<-started
	r.Clear()
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("Token returned unexpected error: %v", err)
	}
	if cached := r.Cached(); cached != nil {
		t.Errorf("cached token after concurrent Clear = %+v, want nil", cached)
	}
	if onRefreshCalled.Load() {
		t.Error("onRefresh was called despite concurrent Clear")
	}
}

func TestAuthClientHidesSecret(t *testing.T) {
	ac := NewAuthClient("id", "secret")
	for _, s := range []string{fmt.Sprint(ac), fmt.Sprintf("%+v", *ac)} {
		if strings.Contains(s, "secret") {
			t.Errorf("formatted client contains the secret: %s", s)
		}
	}
	if ac.Base64() != "aWQ6c2VjcmV0" {
		t.Errorf("Base64 = %s", ac.Base64())
	}
}
