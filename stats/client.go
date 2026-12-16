// Package stats wraps Epic's stats proxy service, which serves Fortnite player statistics.
package stats

import "net/http"

// Client calls the stats proxy service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
