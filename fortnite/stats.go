package fortnite

import "time"

// The structs in this file are shapes for [mcp.Stats]. They are not exhaustive.
// Timestamps that may not be set are pointers.

// NamedStat is a counter that is identified by its name.
type NamedStat struct {
	Name  string `json:"statName"`
	Value int    `json:"statValue"`
}

// QuestManager tracks daily quests.
type QuestManager struct {
	DailyLoginInterval *time.Time     `json:"dailyLoginInterval,omitempty"`
	DailyQuestRerolls  int            `json:"dailyQuestRerolls"`
	QuestPoolStats     QuestPoolStats `json:"questPoolStats"`
}

// QuestPoolStats tracks the pools that daily quests are taken from.
type QuestPoolStats struct {
	DailyLoginInterval *time.Time  `json:"dailyLoginInterval,omitempty"`
	PoolStats          []QuestPool `json:"poolStats"`
}

// QuestPool is the state of a single pool of quests.
type QuestPool struct {
	PoolName         string     `json:"poolName"`
	NextRefresh      *time.Time `json:"nextRefresh,omitempty"`
	RerollsRemaining int        `json:"rerollsRemaining"`
	QuestHistory     []string   `json:"questHistory"`
}

// AthenaStats are the stats of [ProfileAthena].
type AthenaStats struct {
	AccountLevel           int                `json:"accountLevel"`
	Level                  int                `json:"level"`
	XP                     int                `json:"xp"`
	LifetimeWins           int                `json:"lifetime_wins"`
	SeasonNumber           int                `json:"season_num"`
	Season                 AthenaSeason       `json:"season"`
	PastSeasons            []AthenaPastSeason `json:"past_seasons"`
	BookPurchased          bool               `json:"book_purchased"`
	BookLevel              int                `json:"book_level"`
	BattleStars            int                `json:"battlestars"`
	BattleStarsSeasonTotal int                `json:"battlestars_season_total"`
	QuestManager           QuestManager       `json:"quest_manager"`
	PinnedQuest            string             `json:"pinned_quest"`
	PartyAssistQuest       string             `json:"party_assist_quest"`
	Loadouts               []string           `json:"loadouts"`
	LastAppliedLoadout     string             `json:"last_applied_loadout"`
	UseRandomLoadout       bool               `json:"use_random_loadout"`
	MFARewardClaimed       bool               `json:"mfa_reward_claimed"`
	LastMatchEnd           *time.Time         `json:"last_match_end_datetime,omitempty"`
	LastXPInteraction      *time.Time         `json:"last_xp_interaction,omitempty"`
}

// AthenaSeason contains the results of the current season.
type AthenaSeason struct {
	Wins             int `json:"numWins"`
	HighBracketCount int `json:"numHighBracket"`
	LowBracketCount  int `json:"numLowBracket"`
}

// AthenaPastSeason contains the results of a season that has ended.
type AthenaPastSeason struct {
	SeasonNumber     int  `json:"seasonNumber"`
	Wins             int  `json:"numWins"`
	HighBracketCount int  `json:"numHighBracket"`
	LowBracketCount  int  `json:"numLowBracket"`
	SeasonXP         int  `json:"seasonXp"`
	SeasonLevel      int  `json:"seasonLevel"`
	BookXP           int  `json:"bookXp"`
	BookLevel        int  `json:"bookLevel"`
	PurchasedVIP     bool `json:"purchasedVIP"`
	RoyalRoyales     int  `json:"numRoyalRoyales"`
}

// CampaignStats are the stats of [ProfileCampaign].
type CampaignStats struct {
	Level                   int                     `json:"level"`
	XP                      int                     `json:"xp"`
	RewardsClaimedPostMax   int                     `json:"rewards_claimed_post_max_level"`
	MatchesPlayed           int                     `json:"matches_played"`
	PacksGranted            int                     `json:"packs_granted"`
	LegacyResearchPoints    int                     `json:"legacy_research_points_spent"`
	SelectedHeroLoadout     string                  `json:"selected_hero_loadout"`
	Loadouts                []string                `json:"loadouts"`
	LastAppliedLoadout      string                  `json:"last_applied_loadout"`
	MFARewardClaimed        bool                    `json:"mfa_reward_claimed"`
	LatentXPMarker          string                  `json:"latent_xp_marker"` // not a timestamp
	MissionAlertRedemptions MissionAlertRedemptions `json:"mission_alert_redemption_record"`
	// NodeCosts maps pages of the skill tree to the cost of their next node by
	// template ID.
	NodeCosts      map[string]map[string]int `json:"node_costs"`
	ResearchLevels ResearchLevels            `json:"research_levels"`
	CollectionBook CollectionBook            `json:"collection_book"`
	QuestManager   QuestManager              `json:"quest_manager"`
	GameplayStats  []NamedStat               `json:"gameplay_stats"`
	EventCurrency  EventCurrency             `json:"event_currency"`
	DailyRewards   DailyRewards              `json:"daily_rewards"`
}

// MissionAlertRedemptions lists the mission alerts that were completed lately.
type MissionAlertRedemptions struct {
	ClaimData []MissionAlertClaim `json:"claimData"`
}

// MissionAlertClaim is a completed mission alert.
type MissionAlertClaim struct {
	MissionAlertID      string     `json:"missionAlertId"`
	RedemptionDate      *time.Time `json:"redemptionDateUtc,omitempty"`
	EvictClaimDataAfter *time.Time `json:"evictClaimDataAfterUtc,omitempty"`
}

// ResearchLevels are the levels of the FORT stats.
type ResearchLevels struct {
	Fortitude  int `json:"fortitude"`
	Offense    int `json:"offense"`
	Resistance int `json:"resistance"`
	Technology int `json:"technology"`
}

// CollectionBook is the progress of the collection book.
type CollectionBook struct {
	MaxBookXPLevelAchieved int `json:"maxBookXpLevelAchieved"`
}

// EventCurrency is the currency of the current event.
type EventCurrency struct {
	TemplateID string  `json:"templateId"`
	Amount     float64 `json:"cf"`
}

// DailyRewards tracks the rewards for logging in.
type DailyRewards struct {
	NextDefaultReward   int                            `json:"nextDefaultReward"`
	TotalDaysLoggedIn   int                            `json:"totalDaysLoggedIn"`
	LastClaimDate       *time.Time                     `json:"lastClaimDate,omitempty"`
	AdditionalSchedules map[string]DailyRewardSchedule `json:"additionalSchedules"`
}

// DailyRewardSchedule is an additional series of rewards for logging in.
type DailyRewardSchedule struct {
	RewardsClaimed int  `json:"rewardsClaimed"`
	ClaimedToday   bool `json:"claimedToday"`
}

// CommonCoreStats are the stats of [ProfileCommonCore].
type CommonCoreStats struct {
	CurrentMtxPlatform       string                   `json:"current_mtx_platform"`
	MtxAffiliate             string                   `json:"mtx_affiliate"`
	MtxAffiliateID           string                   `json:"mtx_affiliate_id"`
	MtxAffiliateSetTime      *time.Time               `json:"mtx_affiliate_set_time,omitempty"`
	MFAEnabled               bool                     `json:"mfa_enabled"`
	AllowedToSendGifts       bool                     `json:"allowed_to_send_gifts"`
	AllowedToReceiveGifts    bool                     `json:"allowed_to_receive_gifts"`
	IntroGamePlayed          bool                     `json:"intro_game_played"`
	ForcedIntroPlayed        string                   `json:"forced_intro_played"` // name of the intro
	DailyPurchases           PurchaseList             `json:"daily_purchases"`
	WeeklyPurchases          PurchaseList             `json:"weekly_purchases"`
	MonthlyPurchases         PurchaseList             `json:"monthly_purchases"`
	UndoTimeout              *time.Time               `json:"undo_timeout,omitempty"`
	UndoCooldowns            []UndoCooldown           `json:"undo_cooldowns"`
	MtxPurchaseHistory       MtxPurchaseHistory       `json:"mtx_purchase_history"`
	RealMoneyPurchaseHistory RealMoneyPurchaseHistory `json:"rmt_purchase_history"`
	InAppPurchases           InAppPurchases           `json:"in_app_purchases"`
	GiftHistory              GiftHistory              `json:"gift_history"`
}

// PurchaseList counts how often offers were purchased in an interval.
type PurchaseList struct {
	LastInterval *time.Time     `json:"lastInterval,omitempty"`
	PurchaseList map[string]int `json:"purchaseList"`
}

// UndoCooldown is how long the purchase of an offer can not be undone again.
type UndoCooldown struct {
	OfferID         string     `json:"offerId"`
	CooldownExpires *time.Time `json:"cooldownExpires,omitempty"`
}

// MtxPurchaseHistory lists the purchases that were made using V-Bucks.
type MtxPurchaseHistory struct {
	RefundsUsed               int           `json:"refundsUsed"`
	RefundCredits             int           `json:"refundCredits"`
	TokenRefreshReferenceTime *time.Time    `json:"tokenRefreshReferenceTime,omitempty"`
	Purchases                 []MtxPurchase `json:"purchases"`
}

// MtxPurchase is a purchase that was made using V-Bucks.
type MtxPurchase struct {
	PurchaseID         string     `json:"purchaseId"`
	OfferID            string     `json:"offerId"`
	PurchaseDate       *time.Time `json:"purchaseDate,omitempty"`
	RefundDate         *time.Time `json:"refundDate,omitempty"` // nil unless refunded
	UndoTimeout        *time.Time `json:"undoTimeout,omitempty"`
	FreeRefundEligible bool       `json:"freeRefundEligible"`
	TotalMtxPaid       int        `json:"totalMtxPaid"`
	GameContext        string     `json:"gameContext"`
	LootResult         []LootItem `json:"lootResult"`
}

// RealMoneyPurchaseHistory lists the purchases that were made using real money.
type RealMoneyPurchaseHistory struct {
	Purchases []RealMoneyPurchase `json:"purchases"`
}

// RealMoneyPurchase is a purchase that was made using real money.
type RealMoneyPurchase struct {
	FulfillmentID string     `json:"fulfillmentId"`
	PurchaseDate  *time.Time `json:"purchaseDate,omitempty"`
	LootResult    []LootItem `json:"lootResult"`
}

// InAppPurchases tracks which receipts have been redeemed.
type InAppPurchases struct {
	Receipts          []string       `json:"receipts"`
	IgnoredReceipts   []string       `json:"ignoredReceipts"`
	FulfillmentCounts map[string]int `json:"fulfillmentCounts"`
}

// GiftHistory lists the gifts that were sent and received. SentTo and
// ReceivedFrom map account IDs to the time of the last gift.
type GiftHistory struct {
	SentCount     int                   `json:"num_sent"`
	SentTo        map[string]*time.Time `json:"sentTo"`
	ReceivedCount int                   `json:"num_received"`
	ReceivedFrom  map[string]*time.Time `json:"receivedFrom"`
	Gifts         []SentGift            `json:"gifts"`
}

// SentGift is a gift that was sent to a friend.
type SentGift struct {
	Date        *time.Time `json:"date,omitempty"`
	OfferID     string     `json:"offerId"`
	ToAccountID string     `json:"toAccountId"`
}
