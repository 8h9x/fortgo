package tournaments

import (
	"encoding/json"
	"time"
)

// Player is what the events service knows about an account.
type Player struct {
	GameID    string   `json:"gameId"`
	AccountID string   `json:"accountId"`
	Tokens    []string `json:"tokens"` // such as "Arena_S24_Division1"
	// Teams maps "eventId:windowId" to the account IDs of a team.
	Teams            map[string][]string        `json:"teams"`
	PendingPayouts   []json.RawMessage          `json:"pendingPayouts"`
	PendingPenalties map[string]json.RawMessage `json:"pendingPenalties"`
	PersistentScores map[string]int64           `json:"persistentScores"`
	GroupIdentity    map[string]string          `json:"groupIdentity"`
}

// AccountTokens are the tokens of an account, which grant access to events.
type AccountTokens struct {
	AccountID string   `json:"accountId"`
	Tokens    []string `json:"tokens"`
}

// Link is the island or playlist an event is played on.
type Link struct {
	Type    string `json:"type"` // such as "br:tournament"
	Code    string `json:"code"`
	Version int    `json:"version"`
}

// ScoreLocation is a leaderboard an event window contributes to.
type ScoreLocation struct {
	LeaderboardDefID        string          `json:"leaderboardDefId"`
	WindowEndCondition      json.RawMessage `json:"windowEndCondition"`
	IsMainWindowLeaderboard bool            `json:"isMainWindowLeaderboard"`
}

// EventWindow is a period of time in which an event can be played, such as a
// round.
type EventWindow struct {
	EventWindowID      string            `json:"eventWindowId"`
	EventTemplateID    string            `json:"eventTemplateId"`
	CountdownBeginTime time.Time         `json:"countdownBeginTime"`
	BeginTime          time.Time         `json:"beginTime"`
	EndTime            time.Time         `json:"endTime"`
	BlackoutPeriods    []json.RawMessage `json:"blackoutPeriods"`
	Round              int               `json:"round"`
	PayoutDelay        int               `json:"payoutDelay"`
	IsTBD              bool              `json:"isTBD"`
	CanLiveSpectate    bool              `json:"canLiveSpectate"`
	ScoreLocations     []ScoreLocation   `json:"scoreLocations"`
	Visibility         string            `json:"visibility"`
	// Tokens a team as a whole, or the caller, must hold to participate.
	RequireAllTokens        []string `json:"requireAllTokens"`
	RequireAnyTokens        []string `json:"requireAnyTokens"`
	RequireNoneTokensCaller []string `json:"requireNoneTokensCaller"`
	RequireAllTokensCaller  []string `json:"requireAllTokensCaller"`
	RequireAnyTokensCaller  []string `json:"requireAnyTokensCaller"`
	// AdditionalRequirements are such as "mfa" or "eula:s25_fill_rules".
	AdditionalRequirements []string          `json:"additionalRequirements"`
	TeammateEligibility    string            `json:"teammateEligibility"`
	RegionMappings         map[string]string `json:"regionMappings"`
	Metadata               map[string]any    `json:"metadata"`
}

// Event is a tournament.
type Event struct {
	GameID           string            `json:"gameId"`
	EventID          string            `json:"eventId"`
	Regions          []string          `json:"regions"`
	RegionMappings   map[string]string `json:"regionMappings"`
	Platforms        []string          `json:"platforms"`
	PlatformMappings map[string]string `json:"platformMappings"`
	// DisplayDataID refers to the "tournamentinformation" section of the
	// content package's fortnite-game page.
	DisplayDataID    string         `json:"displayDataId"`
	EventGroup       string         `json:"eventGroup"`
	AnnouncementTime time.Time      `json:"announcementTime"`
	AppID            string         `json:"appId"`
	Environment      string         `json:"environment"`
	Link             Link           `json:"link"`
	Metadata         map[string]any `json:"metadata"`
	EventWindows     []EventWindow  `json:"eventWindows"`
	BeginTime        time.Time      `json:"beginTime"`
	EndTime          time.Time      `json:"endTime"`
}

// TiebreakerComponent is a stat that breaks ties between equal scores.
type TiebreakerComponent struct {
	TrackedStat string  `json:"trackedStat"`
	Bits        int     `json:"bits"`
	Multiplier  float64 `json:"multiplier"`
	Aggregation string  `json:"aggregation"` // such as "sum" or "avg"
}

// TiebreakerFormula packs points and tiebreakers into a single score.
type TiebreakerFormula struct {
	BasePointsBits int                   `json:"basePointsBits"`
	Components     []TiebreakerComponent `json:"components"`
}

// RewardTier awards points once a stat reaches a value.
type RewardTier struct {
	KeyValue       float64 `json:"keyValue"`
	PointsEarned   int     `json:"pointsEarned"`
	Multiplicative bool    `json:"multiplicative"`
}

// ScoringRule awards points for a tracked stat of a match.
type ScoringRule struct {
	TrackedStat string       `json:"trackedStat"` // such as "PLACEMENT_STAT_INDEX"
	MatchRule   string       `json:"matchRule"`   // such as "lte" or "gte"
	RewardTiers []RewardTier `json:"rewardTiers"`
}

// Payout is a reward.
type Payout struct {
	RewardType string `json:"rewardType"` // such as "token"
	RewardMode string `json:"rewardMode"`
	Value      string `json:"value"`
	Quantity   int    `json:"quantity"`
}

// PayoutRank pays out to teams that reach a threshold.
type PayoutRank struct {
	Threshold float64  `json:"threshold"`
	Payouts   []Payout `json:"payouts"`
}

// PayoutTable determines the rewards of an event window.
type PayoutTable struct {
	ScoreID     string       `json:"scoreId"`
	ScoringType string       `json:"scoringType"` // such as "value" or "rank"
	Ranks       []PayoutRank `json:"ranks"`
}

// Template holds the rules of event windows.
type Template struct {
	GameID                string            `json:"gameId"`
	EventTemplateID       string            `json:"eventTemplateId"`
	PlaylistID            string            `json:"playlistId"`
	MatchCap              int               `json:"matchCap"`
	LiveSessionAttributes []json.RawMessage `json:"liveSessionAttributes"`
	ScoringRules          []ScoringRule     `json:"scoringRules"`
	TiebreakerFormula     TiebreakerFormula `json:"tiebreakerFormula"`
	PayoutTable           []PayoutTable     `json:"payoutTable"`
	OnlyScoreTopN         int               `json:"onlyScoreTopN"`
	ClampsToZero          bool              `json:"clampsToZero"`
}

// LeaderboardDef determines how a leaderboard is scored.
type LeaderboardDef struct {
	GameID                               string            `json:"gameId"`
	LeaderboardDefID                     string            `json:"leaderboardDefId"`
	LeaderboardStorageID                 string            `json:"leaderboardStorageId"`
	LeaderboardInstanceGroupingKeyFormat string            `json:"leaderboardInstanceGroupingKeyFormat"`
	LeaderboardInstanceIDFormat          string            `json:"leaderboardInstanceIdFormat"`
	MaxSessionHistorySize                int               `json:"maxSessionHistorySize"`
	OnlyScoreTopN                        int               `json:"onlyScoreTopN"`
	UseIndividualScores                  bool              `json:"useIndividualScores"`
	TiebreakerFormula                    TiebreakerFormula `json:"tiebreakerFormula"`
	ScoringRuleSetID                     string            `json:"scoringRuleSetId"`
	ClampsToZero                         bool              `json:"clampsToZero"`
	PayoutsConfig                        json.RawMessage   `json:"payoutsConfig"`
	BestNTeams                           int               `json:"bestNTeams"`
	HidePlayerScores                     bool              `json:"hidePlayerScores"`
	PercentileAccuracy                   float64           `json:"percentileAccuracy"`
	RequiredPlayerListings               []json.RawMessage `json:"requiredPlayerListings"`
}

// Events lists events together with everything needed to score them.
type Events struct {
	Player          *Player                    `json:"player"` // nil unless from Client.GetEvents
	Events          []Event                    `json:"events"`
	Templates       []Template                 `json:"templates"`
	LeaderboardDefs []LeaderboardDef           `json:"leaderboardDefs"`
	ScoringRuleSets map[string][]ScoringRule   `json:"scoringRuleSets"`
	PayoutTables    map[string]json.RawMessage `json:"payoutTables"`
	Scores          []Score                    `json:"scores"`
	// ResolvedWindowLocations maps "gameId:eventId:windowId" to the windows
	// whose scores it includes.
	ResolvedWindowLocations map[string][]string `json:"resolvedWindowLocations"`
}

// ScoreKey identifies the event window a score belongs to.
type ScoreKey struct {
	GameID        string `json:"gameId"`
	EventID       string `json:"eventId"`
	EventWindowID string `json:"eventWindowId"`
	ScoreID       string `json:"_scoreId"`
}

// PointBreakdown counts how often a scoring rule was met.
type PointBreakdown struct {
	TimesAchieved int `json:"timesAchieved"`
	PointsEarned  int `json:"pointsEarned"`
}

// Session is a match played in an event window.
type Session struct {
	SessionID    string           `json:"sessionId"`
	EndTime      time.Time        `json:"endTime"`
	TrackedStats map[string]int64 `json:"trackedStats"`
}

// Score is the result of a team in an event window.
type Score struct {
	ScoreKey       ScoreKey `json:"scoreKey"`
	TeamID         string   `json:"teamId"`
	TeamAccountIDs []string `json:"teamAccountIds"`
	LiveSessionID  string   `json:"liveSessionId"`
	PointsEarned   int      `json:"pointsEarned"`
	// Score combines the points with tiebreakers, see TiebreakerFormula.
	Score      float64 `json:"score"`
	Rank       int     `json:"rank"`
	Percentile float64 `json:"percentile"`
	// PointBreakdown maps "STAT:keyValue" to how often it was achieved.
	PointBreakdown   map[string]PointBreakdown `json:"pointBreakdown"`
	SessionHistory   []Session                 `json:"sessionHistory"`
	UnscoredSessions []Session                 `json:"unscoredSessions"`
}

// Leaderboard is a page of the leaderboard of an event window.
type Leaderboard struct {
	GameID        string                     `json:"gameId"`
	EventID       string                     `json:"eventId"`
	EventWindowID string                     `json:"eventWindowId"`
	Page          int                        `json:"page"`
	TotalPages    int                        `json:"totalPages"`
	UpdatedTime   time.Time                  `json:"updatedTime"`
	Entries       []Score                    `json:"entries"`
	LiveSessions  map[string]json.RawMessage `json:"liveSessions"`
}
