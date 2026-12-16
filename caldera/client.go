// Package caldera wraps Epic's Caldera service, which selects an anti-cheat provider.
package caldera

import "net/http"

// Client calls the Caldera service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that sends its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
