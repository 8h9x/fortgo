package lightswitch

import (
	"context"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// Service IDs of commonly used services. They are case-insensitive.
const (
	ServiceFortnite       = "Fortnite"
	ServiceBattleBreakers = "WorldExplorersLive"
)

// LauncherInfo identifies the launcher entry of a service.
type LauncherInfo struct {
	AppName       string `json:"appName"`
	CatalogItemID string `json:"catalogItemId"`
	Namespace     string `json:"namespace"`
}

// Status is the current state of a service.
type Status struct {
	ServiceInstanceID  string        `json:"serviceInstanceId"`
	Status             string        `json:"status"` // UP or DOWN
	Message            string        `json:"message"`
	MaintenanceURI     string        `json:"maintenanceUri"`
	OverrideCatalogIDs []string      `json:"overrideCatalogIds"`
	AllowedActions     []string      `json:"allowedActions"`
	Banned             bool          `json:"banned"`
	LauncherInfo       *LauncherInfo `json:"launcherInfoDTO"`
}

// Up reports whether the service is available.
func (s Status) Up() bool {
	return s.Status == "UP"
}

// GetStatus returns the status of a single service.
func (c *Client) GetStatus(ctx context.Context, serviceID string) (Status, error) {
	return request.Do[Status](ctx, c.HTTPClient, http.MethodGet, consts.LightswitchService,
		request.Path("lightswitch/api/service/%s/status", serviceID))
}

// GetStatusBulk returns the status of several services.
func (c *Client) GetStatusBulk(ctx context.Context, serviceIDs ...string) ([]Status, error) {
	return request.Do[[]Status](ctx, c.HTTPClient, http.MethodGet, consts.LightswitchService,
		"lightswitch/api/service/bulk/status",
		request.WithQueryParameters(url.Values{"serviceId": serviceIDs}))
}
