// Package presence wraps Epic's presence service.
package presence

import "net/http"

// Client calls the presence service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
