// Package account wraps Epic's account service: authentication, sessions and
// account lookups.
package account

import (
	"net/http"
)

// Client calls the account service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
