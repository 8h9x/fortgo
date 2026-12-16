package links

import (
	"time"
)

type Namespace string

const (
	NamespaceFortnite Namespace = "fn"
)

type MnemonicType string

const (
	MnemonicTypeBRPlaylist          MnemonicType = "BR:Playlist"
	MnemonicTypeCreativeIsland      MnemonicType = "Creative:Island"
	MnemonicTypeModeSet             MnemonicType = "ModeSet"
	MnemonicTypeValkyrieApplication MnemonicType = "valkyrie:application"
)

type ImageMap struct {
	ExtraSmall string `json:"url_xs"`
	Small      string `json:"url_s"`
	Medium     string `json:"url_m"`
	Large      string `json:"url_l"`
	Base       string `json:"url"`
}

type LocalizationMap map[string]string

type GetMnemonicInfoBulkPayload struct {
	Mnemonic string       `json:"mnemonic"`
	Type     MnemonicType `json:"type,omitempty"`
	Filter   bool         `json:"filter,omitempty"`
	Version  string       `json:"v,omitempty"`
}

type ActivationHistoryEntry struct {
	Mnemonic  string    `json:"mnemonic"`
	Version   int       `json:"version"`
	Activated time.Time `json:"activated"`
}

type MnemonicMetadataDynamicXPData struct {
	UniqueGameVersion int    `json:"uniqueGameVersion"`
	CalibrationPhase  string `json:"calibrationPhase"`
}

type MnemonicMetadataMatchmakingData struct {
	OverridePlaylist string `json:"override_playlist,omitempty"`
}

type MnemonicMetadata struct {
	ParentSet           string                          `json:"parent_set"`
	ParentExperience    string                          `json:"parent_experience,omitempty"`
	FavoriteOverride    string                          `json:"favorite_override"`
	PlayHistoryOverride string                          `json:"play_history_override"`
	AltTitle            LocalizationMap                 `json:"alt_title"`
	ImageURL            string                          `json:"image_url"`
	ProductTag          string                          `json:"product_tag"`
	ImageURLs           ImageMap                        `json:"image_urls"`
	DynamicXP           MnemonicMetadataDynamicXPData   `json:"dynamicXp"`
	Matchmaking         MnemonicMetadataMatchmakingData `json:"matchmaking"`
	VideoVUID           string                          `json:"video_vuid"`
	Title               string                          `json:"title"`
}

type RatingBoard struct {
	Descriptors         []string `json:"descriptors"`
	RatingOverridden    bool     `json:"rating_overridden"`
	Rating              string   `json:"rating"`
	InitialRating       string   `json:"initial_rating"`
	InteractiveElements []string `json:"interactive_elements"`
}

type UnlockCondition struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// UnlockConditionGroup is a list of conditions that belong together.
type UnlockConditionGroup struct {
	Conditions []UnlockCondition `json:"conditions"`
}

// UnlockConditions must be met to play an island.
type UnlockConditions struct {
	AllOf            UnlockConditionGroup `json:"allOf"`
	PartyEligibility string               `json:"partyEligibility"`
}

type LobbyBackgroundImage struct {
	URL string `json:"url"`
}

type MatchmakingV2 struct {
	RatingType string `json:"ratingType"`
	IsRanked   bool   `json:"isRanked"`
}

// Ratings contains the age ratings of an island by rating board.
type Ratings struct {
	RatingReceivedTime time.Time              `json:"rating_received_time"`
	Boards             map[string]RatingBoard `json:"boards"`
}

// FallbackLinks contains what to use if an island is not available.
type FallbackLinks struct {
	Graceful string `json:"graceful"`
}

type MnemonicMetadataExtended struct {
	MnemonicMetadata
	ExtraVideoVUIDs          []string             `json:"extra_video_vuids"`
	LobbyBackgroundImageURLs LobbyBackgroundImage `json:"lobby_background_image_urls"`
	BlogCategory             string               `json:"blog_category"`
	FrontendPlugin           string               `json:"frontend_plugin"`
	Locale                   string               `json:"locale"`
	UnlockConditions         UnlockConditions     `json:"unlockConditions"`
	SubLinkCodes             []string             `json:"sub_link_codes"`
	MatchmakingV2            MatchmakingV2        `json:"matchmakingV2"`
	AltTagline               LocalizationMap      `json:"alt_tagline"`
	ActivatedPublicDate      time.Time            `json:"activated_public_date,omitzero"`
	MatchmakingPlugins       []string             `json:"matchmaking_plugins"`
	Ratings                  Ratings              `json:"ratings"`
	CCUSourceLinks           []string             `json:"ccu_source_links"`
	WebSlug                  string               `json:"web_slug,omitempty"`
	FallbackLinks            FallbackLinks        `json:"fallback_links"`
	Tagline                  string               `json:"tagline"`
	ExtraImageURLs           []ImageMap           `json:"extra_image_urls"`
	SquareImageURLs          ImageMap             `json:"square_image_urls"`
	CorrespondingSets        map[string]string    `json:"corresponding_sets"`
	GenreLabels              []string             `json:"genre_labels,omitempty"`
	CategoryLabels           []string             `json:"category_labels,omitempty"`
	DefaultSubLinkCode       string               `json:"default_sub_link_code"`
}

type MnemonicData struct {
	Namespace         string                   `json:"namespace"`
	AccountID         string                   `json:"accountId"`
	CreatorName       string                   `json:"creatorName"`
	Mnemonic          string                   `json:"mnemonic"`
	LinkType          string                   `json:"linkType"`
	Metadata          MnemonicMetadataExtended `json:"metadata"`
	Version           int                      `json:"version"`
	Active            bool                     `json:"active"`
	Disabled          bool                     `json:"disabled"`
	Created           time.Time                `json:"created"`
	Published         time.Time                `json:"published"`
	Updated           time.Time                `json:"updated"`
	DescriptionTags   []string                 `json:"descriptionTags"`
	ModerationStatus  string                   `json:"moderationStatus"`
	LastActivatedDate time.Time                `json:"lastActivatedDate,omitzero"`
	DiscoveryIntent   string                   `json:"discoveryIntent,omitempty"`
	LinkCategory      string                   `json:"linkCategory,omitempty"`
}

type MnemonicDataWithActivationHistory struct {
	MnemonicData
	ActivationHistory []ActivationHistoryEntry `json:"activationHistory"`
}

type GetRelatedMnemonicsResponse struct {
	ParentLinks []MnemonicData          `json:"parentLinks"`
	Links       map[string]MnemonicData `json:"links"`
}

type CreateUserMnemonicPayload struct {
	CreatorName     string         `json:"creatorName"`
	LinkType        string         `json:"linkType"`
	Metadata        map[string]any `json:"metadata"`
	DescriptionTags []string       `json:"descriptionTags,omitempty"`
	DiscoveryIntent string         `json:"discoveryIntent,omitempty"`
}
