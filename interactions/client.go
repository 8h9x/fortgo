// Package interactions wraps Epic's interactions service, which tracks how accounts interact with each other.
package interactions

import "net/http"

// Client calls the interactions service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
