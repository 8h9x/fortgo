// Package avatars wraps Epic's avatar service.
package avatars

import "net/http"

// Client calls the avatar service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
