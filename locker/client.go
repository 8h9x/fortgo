// Package locker wraps Fortnite's locker service, which stores equipped
// cosmetics and presets. It requires an EOS Connect token.
package locker

import (
	"cmp"
	"net/http"

	"github.com/8h9x/fortgo/consts"
)

// Client calls the locker service.
type Client struct {
	HTTPClient   *http.Client
	DeploymentID string
}

// New returns a Client that authorizes its requests using httpClient.
// deploymentID defaults to [consts.DeploymentIDLiveFN].
func New(httpClient *http.Client, deploymentID string) *Client {
	return &Client{
		HTTPClient:   httpClient,
		DeploymentID: cmp.Or(deploymentID, consts.DeploymentIDLiveFN),
	}
}

func (c *Client) deploymentID() string {
	return cmp.Or(c.DeploymentID, consts.DeploymentIDLiveFN)
}
