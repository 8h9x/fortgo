// Package fortnite wraps Fortnite's game service: profiles, the item shop,
// cloud storage and other game data.
//
// Profiles are queried and changed using the generic types of the mcp package.
// This package adds the IDs of Fortnite's profiles, the payloads of its
// operations and the shapes of well-known items, stats and notifications.
package fortnite

import "net/http"

// Client calls the game service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}
