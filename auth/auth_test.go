package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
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
