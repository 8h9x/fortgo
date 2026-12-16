// Package usersearch wraps Epic's user search service.
package usersearch

import "net/http"

// Client calls the user search service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
