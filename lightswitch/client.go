// Package lightswitch wraps Epic's Lightswitch service, which reports the status of other services.
package lightswitch

import "net/http"

// Client calls the Lightswitch service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
