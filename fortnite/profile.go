package fortnite

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/mcp"
	"github.com/8h9x/fortgo/request"
)

// Profiles of a Fortnite account.
const (
	ProfileAthena                    mcp.ProfileID = "athena"                      // Battle Royale
	ProfileCreative                  mcp.ProfileID = "creative"                    // Creative
	ProfileCampaign                  mcp.ProfileID = "campaign"                    // Save the World
	ProfileCommonCore                mcp.ProfileID = "common_core"                 // purchases, currency and gifts
	ProfileCommonPublic              mcp.ProfileID = "common_public"               // visible to everyone
	ProfileCollections               mcp.ProfileID = "collections"                 // Battle Royale fish and characters
	ProfileMetadata                  mcp.ProfileID = "metadata"                    // Save the World homebase
	ProfileCollectionBookPeople0     mcp.ProfileID = "collection_book_people0"     // Save the World collection book
	ProfileCollectionBookSchematics0 mcp.ProfileID = "collection_book_schematics0" // Save the World collection book
	ProfileOutpost0                  mcp.ProfileID = "outpost0"                    // Save the World storage
	ProfileTheater0                  mcp.ProfileID = "theater0"                    // Save the World backpack
	ProfileTheater1                  mcp.ProfileID = "theater1"                    // Save the World event backpack
	ProfileTheater2                  mcp.ProfileID = "theater2"                    // Save the World Ventures backpack
	ProfileRecycleBin                mcp.ProfileID = "recycle_bin"                 // Save the World recycle bin
)

// ProfileRoute determines on whose behalf an operation is performed.
type ProfileRoute string

const (
	ProfileRouteClient          ProfileRoute = "client"
	ProfileRoutePublic          ProfileRoute = "public"           // only used by QueryPublicProfile
	ProfileRouteDedicatedServer ProfileRoute = "dedicated_server" // not available to players
)

// OmissionGroup is a kind of data that can be left out of a profile.
type OmissionGroup string

// Groups the game leaves out of [ProfileAthena]. There may be others.
const (
	OmissionGroupLocker                OmissionGroup = "Locker"
	OmissionGroupConditionalAction     OmissionGroup = "conditional-action"
	OmissionGroupCosmeticVariantToken  OmissionGroup = "cosmetic-variant-token"
	OmissionGroupQuest                 OmissionGroup = "quest"
	OmissionGroupRepeatableDailiesCard OmissionGroup = "repeatable-dailies-card"
	OmissionGroupXPBooster             OmissionGroup = "xp-booster"
)

type profileConfig struct {
	route    ProfileRoute
	revision int
	lean     bool
	omit     []string
}

// ProfileOption configures a profile operation.
type ProfileOption func(*profileConfig)

// WithRoute performs the operation using another route than [ProfileRouteClient].
func WithRoute(route ProfileRoute) ProfileOption {
	return func(cfg *profileConfig) {
		cfg.route = route
	}
}

// WithRevision sends the revision of a local copy of the profile. If it is up
// to date the response contains only what has changed, which can be applied
// using [mcp.Profile.Apply]. By default it contains the full profile.
func WithRevision(revision int) ProfileOption {
	return func(cfg *profileConfig) {
		cfg.revision = revision
	}
}

// WithLeanResponse sets the leanResponse parameter. Epic's services accept it,
// but its effect is not documented.
func WithLeanResponse() ProfileOption {
	return func(cfg *profileConfig) {
		cfg.lean = true
	}
}

// WithOmissionGroups leaves groups of data out of the response, which makes it
// smaller. The resulting profile is incomplete. It can be used more than once.
func WithOmissionGroups(groups ...OmissionGroup) ProfileOption {
	names := make([]string, len(groups))
	for i, group := range groups {
		names[i] = string(group)
	}
	return func(cfg *profileConfig) {
		cfg.omit = append(cfg.omit, names...)
	}
}

// ProfileOperation performs an operation on a profile of accountID. payload is
// encoded as JSON and may be nil if the operation has no parameters. Use
// [encoding/json.RawMessage] to send a payload that is already encoded.
//
// The most common operations are available as methods of the fortgo package's
// Client.
func (c *Client) ProfileOperation(ctx context.Context, accountID, operation string, profileID mcp.ProfileID, payload any, opts ...ProfileOption) (mcp.Response, error) {
	cfg := profileConfig{route: ProfileRouteClient, revision: -1}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	query := url.Values{
		"profileId": {string(profileID)},
		"rvn":       {strconv.Itoa(cfg.revision)},
	}
	if cfg.lean {
		query.Set("leanResponse", "true")
	}
	if len(cfg.omit) > 0 {
		query["dataOmissionGroup"] = cfg.omit
	}
	if payload == nil {
		payload = struct{}{}
	}
	return request.Do[mcp.Response](ctx, c.HTTPClient, http.MethodPost, consts.FortniteMCPService,
		request.Path("fortnite/api/game/v2/profile/%s/%s/%s", accountID, string(cmp.Or(cfg.route, ProfileRouteClient)), operation),
		request.WithQueryParameters(query),
		request.WithJSONBody(payload))
}

// QueryPublicProfile returns the [ProfileCommonPublic] profile of any account.
func (c *Client) QueryPublicProfile(ctx context.Context, accountID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, accountID, "QueryPublicProfile", ProfileCommonPublic, nil, WithRoute(ProfileRoutePublic))
}
