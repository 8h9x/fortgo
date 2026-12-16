// Package publickey wraps Epic's public key service, which certifies keys used to sign chat messages.
package publickey

import "net/http"

// Client calls the public key service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
