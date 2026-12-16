package publickey

import (
	"crypto/ed25519"
	"net/http"
	"testing"
)

func TestRegisterKeyValidation(t *testing.T) {
	c := New(http.DefaultClient)

	if _, err := c.RegisterKeyRSA(t.Context(), nil); err == nil {
		t.Error("RegisterKeyRSA(nil) did not fail")
	}
	if _, err := c.RegisterKeyED25519(t.Context(), ed25519.PublicKey("short")); err == nil {
		t.Error("RegisterKeyED25519(short) did not fail")
	}
}
