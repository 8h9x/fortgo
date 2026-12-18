package fortnite

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// MCPVersionModule is the version of a module of the game service.
type MCPVersionModule struct {
	CLN       string    `json:"cln"`
	Build     string    `json:"build"`
	BuildDate time.Time `json:"buildDate"`
	Version   string    `json:"version"`
	Branch    string    `json:"branch"`
}

// MCPVersionResponse is the version of the game service, which matches the
// current version of the game.
type MCPVersionResponse struct {
	App                       string                      `json:"app"`
	ServerDate                time.Time                   `json:"serverDate"`
	OverridePropertiesVersion string                      `json:"overridePropertiesVersion"`
	CLN                       string                      `json:"cln"`
	Build                     string                      `json:"build"`
	ModuleName                string                      `json:"moduleName"`
	BuildDate                 time.Time                   `json:"buildDate"`
	Version                   string                      `json:"version"`
	Branch                    string                      `json:"branch"`
	Modules                   map[string]MCPVersionModule `json:"modules"`
}

// GetMCPVersion returns the current version of the game service.
func (c *Client) GetMCPVersion(ctx context.Context) (MCPVersionResponse, error) {
	return request.Do[MCPVersionResponse](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/version")
}

// VersionCheckType tells a client whether it has to be updated.
type VersionCheckType string

const (
	VersionCheckNoUpdate    VersionCheckType = "NO_UPDATE"
	VersionCheckNotEnabled  VersionCheckType = "NOT_ENABLED"
	VersionCheckSoftUpdate  VersionCheckType = "SOFT_UPDATE"
	VersionCheckHardUpdate  VersionCheckType = "HARD_UPDATE"
	VersionCheckAppRedirect VersionCheckType = "APP_REDIRECT"
)

// VersionCheck is the result of [Client.CheckVersion].
type VersionCheck struct {
	Type        VersionCheckType `json:"type"`
	AppRedirect string           `json:"appRedirect,omitempty"`
}

// CheckVersion checks a version, such as
// "++Fortnite+Release-30.40-CL-35235494-Windows", for a platform like "Windows".
func (c *Client) CheckVersion(ctx context.Context, platform, version string) (VersionCheck, error) {
	return request.Do[VersionCheck](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/v2/versioncheck/%s", platform),
		request.WithQueryParameters(url.Values{"version": {version}}))
}

// GetEnabledFeatures returns the names of globally enabled features.
func (c *Client) GetEnabledFeatures(ctx context.Context) ([]string, error) {
	return request.Do[[]string](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/game/v2/enabled_features")
}

// CheckEntitlement returns an error if the account does not have access to the
// game. See [Client.RequestAccess].
func (c *Client) CheckEntitlement(ctx context.Context) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/entitlementCheck")
}

// RequestAccess grants an account access to the game. It fails if the account
// already has access.
func (c *Client) RequestAccess(ctx context.Context, accountID string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPost, consts.FortniteMCPService,
		request.Path("fortnite/api/storeaccess/v1/request_access/%s", accountID),
		request.WithJSONBody(struct{}{}))
}

// ActiveEvent is an event that is running, such as a season.
type ActiveEvent struct {
	EventType   string    `json:"eventType"`
	ActiveUntil time.Time `json:"activeUntil"`
	ActiveSince time.Time `json:"activeSince"`
}

// TimelineState is the state of a channel from ValidFrom on. The shape of State
// depends on the channel.
type TimelineState struct {
	ValidFrom    time.Time       `json:"validFrom"`
	ActiveEvents []ActiveEvent   `json:"activeEvents"`
	State        json.RawMessage `json:"state"`
}

// TimelineChannel is a part of the [Timeline], such as "client-events".
type TimelineChannel struct {
	States      []TimelineState `json:"states"`
	CacheExpire time.Time       `json:"cacheExpire"`
}

// Timeline tells clients which events are running now and in the near future.
type Timeline struct {
	Channels             map[string]TimelineChannel `json:"channels"`
	CacheIntervalMinutes float64                    `json:"cacheIntervalMins"`
	CurrentTime          time.Time                  `json:"currentTime"`
}

// GetTimeline returns the event calendar.
func (c *Client) GetTimeline(ctx context.Context) (Timeline, error) {
	return request.Do[Timeline](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/calendar/v1/timeline")
}

// BRInventory holds persistent Battle Royale currencies by name.
type BRInventory struct {
	Stash map[string]int `json:"stash"`
}

// GetBRInventory returns the Battle Royale inventory of an account.
func (c *Client) GetBRInventory(ctx context.Context, accountID string) (BRInventory, error) {
	return request.Do[BRInventory](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/game/v2/br-inventory/account/%s", accountID))
}

// WorldInfo lists the theaters, missions and mission alerts of Save the World.
// Their layout is that of the game's own data.
type WorldInfo struct {
	Theaters      []json.RawMessage `json:"theaters"`
	Missions      []json.RawMessage `json:"missions"`
	MissionAlerts []json.RawMessage `json:"missionAlerts"`
}

// GetWorldInfo returns the current state of the Save the World campaign.
func (c *Client) GetWorldInfo(ctx context.Context) (WorldInfo, error) {
	return request.Do[WorldInfo](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/game/v2/world/info")
}

// PrivacySettings controls who can see the stats of an account.
type PrivacySettings struct {
	AccountID                  string `json:"accountId"`
	OptOutOfPublicLeaderboards bool   `json:"optOutOfPublicLeaderboards"`
}

// GetPrivacySettings returns the privacy settings of the authenticated account.
func (c *Client) GetPrivacySettings(ctx context.Context, accountID string) (PrivacySettings, error) {
	return request.Do[PrivacySettings](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/game/v2/privacy/account/%s", accountID))
}

// SetPrivacySettings changes whether the stats of the authenticated account are hidden.
func (c *Client) SetPrivacySettings(ctx context.Context, accountID string, optOutOfPublicLeaderboards bool) (PrivacySettings, error) {
	return request.Do[PrivacySettings](ctx, c.HTTPClient, http.MethodPost, consts.FortniteMCPService,
		request.Path("fortnite/api/game/v2/privacy/account/%s", accountID),
		request.WithJSONBody(PrivacySettings{AccountID: accountID, OptOutOfPublicLeaderboards: optOutOfPublicLeaderboards}))
}

// DiscoveryAccessToken authorizes requests to the discovery service.
type DiscoveryAccessToken struct {
	BranchName string `json:"branchName"`
	AppID      string `json:"appId"`
	Token      string `json:"token"`
}

// GetDiscoveryAccessToken returns the token of a branch, such as
// "++Fortnite+Release-31.30".
func (c *Client) GetDiscoveryAccessToken(ctx context.Context, branch string) (DiscoveryAccessToken, error) {
	return request.Do[DiscoveryAccessToken](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/discovery/accessToken/%s", branch))
}
