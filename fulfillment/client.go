// Package fulfillment wraps Epic's fulfillment service, which redeems codes.
package fulfillment

import "net/http"

// Client calls the fulfillment service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
