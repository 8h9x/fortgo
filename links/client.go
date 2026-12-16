// Package links wraps Epic's links service, which resolves island codes and playlists.
package links

import "net/http"

// Client calls the links service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
