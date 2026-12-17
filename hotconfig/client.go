// Package hotconfig wraps Epic's hotconfig service, which the game uses to look
// up the hosts of other services. The clients of fortgo do not depend on it.
package hotconfig

import "net/http"

// Client calls the hotconfig service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that sends its requests using httpClient. They do not
// need to be authorized.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
