// Package eos wraps the parts of Epic Online Services that Fortnite's social
// features are built on: authentication, chat, presence and parties.
//
// Except for authentication these endpoints are not documented. They may
// change without notice.
package eos

import "net/http"

// Client calls Epic Online Services.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient, which
// must use an epic_id token rather than an EG1 one.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
