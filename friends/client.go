// Package friends wraps Epic's friends service: friend lists, requests, aliases, notes and the blocklist.
package friends

import "net/http"

// Client calls the friends service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
