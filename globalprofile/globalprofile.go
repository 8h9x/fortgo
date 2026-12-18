// Package globalprofile wraps Epic's global profile service, which holds the
// details shown about accounts in the friends sidebar of Fortnite.
package globalprofile

import (
	"context"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

const namespace = "Fortnite"

// MaxAccounts is the most accounts [Client.Get] accepts at once.
const MaxAccounts = 100

// Client calls the global profile service.
type Client struct {
	HTTPClient *http.Client
}

// New returns a Client that authorizes its requests using httpClient.
func New(httpClient *http.Client) *Client {
	return &Client{HTTPClient: httpClient}
}

// Region is where an account mostly plays.
type Region string

const (
	RegionUndefined  Region = "UNDEFINED_REGION"
	RegionNACentral  Region = "NA_CENTRAL"
	RegionNAEast     Region = "NA_EAST"
	RegionNAWest     Region = "NA_WEST"
	RegionEurope     Region = "EUROPE"
	RegionOceania    Region = "OCEANIA"
	RegionBrazil     Region = "BRAZIL"
	RegionAsia       Region = "ASIA"
	RegionMiddleEast Region = "MIDDLE_EAST"
)

// Visibility determines who can see a detail of a profile.
type Visibility string

const (
	VisibilityPublic      Visibility = "PUBLIC"
	VisibilityFriendsOnly Visibility = "FRIENDS_ONLY"
	VisibilityPrivate     Visibility = "PRIVATE"
)

// Profile holds the details of an account that are visible to the caller.
type Profile struct {
	AccountID         string   `json:"accountId"`
	HasBattlePass     bool     `json:"hasBattlePass"`
	PlayRegion        Region   `json:"playRegion"`
	HasCrewMembership bool     `json:"hasCrewMembership"`
	Languages         []string `json:"languages"`
	SeasonLevel       int      `json:"seasonLevel"`
}

// PrivacySettings determine who can see which details of a profile.
type PrivacySettings struct {
	PlayRegion Visibility `json:"playRegion"`
	Languages  Visibility `json:"languages"`
	Badges     Visibility `json:"badges"`
}

type privacySettingsResponse struct {
	PrivacySettings PrivacySettings `json:"privacySettings"`
}

// Get returns the profiles of up to [MaxAccounts] accounts.
func (c *Client) Get(ctx context.Context, accountIDs ...string) ([]Profile, error) {
	if len(accountIDs) == 0 {
		return nil, nil
	}
	resp, err := request.Do[struct {
		Profiles []Profile `json:"profiles"`
	}](ctx, c.HTTPClient, http.MethodPut, consts.GlobalProfileService, "profiles",
		request.WithJSONBody(map[string]any{"namespace": namespace, "accountIds": accountIDs}))
	return resp.Profiles, err
}

// GetPrivacySettings returns the privacy settings of the authenticated account.
func (c *Client) GetPrivacySettings(ctx context.Context) (PrivacySettings, error) {
	resp, err := request.Do[privacySettingsResponse](ctx, c.HTTPClient, http.MethodPut, consts.GlobalProfileService,
		"profile/privacy_settings",
		request.WithJSONBody(map[string]string{"namespace": namespace}))
	return resp.PrivacySettings, err
}

// SetPrivacySettings changes the privacy settings of the authenticated account
// and returns the result.
func (c *Client) SetPrivacySettings(ctx context.Context, settings PrivacySettings) (PrivacySettings, error) {
	resp, err := request.Do[privacySettingsResponse](ctx, c.HTTPClient, http.MethodPost, consts.GlobalProfileService,
		"profile/privacy_settings",
		request.WithJSONBody(map[string]any{"namespace": namespace, "privacy_settings": settings}))
	return resp.PrivacySettings, err
}

// SetLanguages changes the languages the authenticated account speaks, such as
// "en" or "de_DE". There can be up to six.
func (c *Client) SetLanguages(ctx context.Context, languages ...string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPut, consts.GlobalProfileService, "profile/languages",
		request.WithJSONBody(map[string]any{"namespace": namespace, "languages": languages}))
}

// SetPlayRegion changes the region the authenticated account plays in.
func (c *Client) SetPlayRegion(ctx context.Context, region Region) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPut, consts.GlobalProfileService, "profile/play_region",
		request.WithJSONBody(map[string]any{"namespace": namespace, "play_region": region}))
}
