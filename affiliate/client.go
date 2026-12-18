// Package affiliate wraps Epic's affiliate service, which manages
// Support-A-Creator codes.
package affiliate

import "net/http"

// Client calls the affiliate service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
