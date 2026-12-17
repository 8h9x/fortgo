package eos

import (
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/8h9x/fortgo/auth"
)

func TestAuthNilGuards(t *testing.T) {
	c := New(http.DefaultClient)

	if _, err := c.GetToken(t.Context(), nil, nil); err == nil {
		t.Error("GetToken with nil authClient did not fail")
	}
	if _, err := c.GetDeploymentToken(t.Context(), nil, nil, "dep"); err == nil {
		t.Error("GetDeploymentToken with nil authClient did not fail")
	}
	if _, err := c.GetConnectToken(t.Context(), nil, "tok", "dep", ""); err == nil {
		t.Error("GetConnectToken with nil authClient did not fail")
	}

	// GetDeploymentToken with nil tokenGrant must not panic.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorCode":"invalid_request"}`))
	}))
	defer srv.Close()
	c2 := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r2 := r.Clone(r.Context())
		r2.URL.Scheme = "http"
		r2.URL.Host = srv.Listener.Addr().String()
		return srv.Client().Transport.RoundTrip(r2)
	})})
	if _, err := c2.GetDeploymentToken(t.Context(), auth.FortnitePCClient, nil, "dep"); err == nil {
		t.Error("expected error response")
	}
}

func TestSendMessageSignerGuards(t *testing.T) {
	c := New(http.DefaultClient)
	if err := c.SendMessage(t.Context(), nil, "conv", "hi", nil, false); err == nil {
		t.Error("SendMessage with nil signer did not fail")
	}
	if err := c.SendMessage(t.Context(), &MessageSigner{Key: ed25519.PrivateKey("short")}, "conv", "hi", nil, false); err == nil {
		t.Error("SendMessage with invalid key length did not fail")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
