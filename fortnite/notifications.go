package fortnite

import "github.com/8h9x/fortgo/mcp"

// Types of [mcp.Notification]. Decode them into the struct of the same name.
const (
	NotificationTypeCardPackResult        = "cardPackResult"
	NotificationTypeCatalogPurchase       = "catalogPurchase"
	NotificationTypeResearchedItem        = "collectionBookResearchedItem"
	NotificationTypeUnslottedItem         = "collectionBookUnslotItem"
	NotificationTypeDailyQuestReroll      = "dailyQuestReroll"
	NotificationTypeMissionAlertComplete  = "missionAlertComplete"
	NotificationTypePhoenixLevelUp        = "phoenixLevelUp"
	NotificationTypeQuestClaim            = "questClaim"
	NotificationTypeRedeemSTWTokens       = "redeemStwTokens"
	NotificationTypeSlotItemResult        = "slotItemResult"
	NotificationTypeTerminalCommandResult = "terminalCommandResult"
	NotificationTypeUpgradeItemRarity     = "upgradeItemRarityNotification"
)

// LootItem is an item that was granted. Note that ItemType is a template ID.
type LootItem struct {
	ItemType    string         `json:"itemType"`
	ItemGUID    string         `json:"itemGuid"`
	ItemProfile mcp.ProfileID  `json:"itemProfile"`
	Attributes  mcp.Attributes `json:"attributes"`
	Quantity    int            `json:"quantity"`
}

// Loot is a group of items that were granted together.
type Loot struct {
	TierGroupName string     `json:"tierGroupName"`
	Items         []LootItem `json:"items"`
}

// NotificationCardPackResult contains the content of an opened llama.
type NotificationCardPackResult struct {
	LootGranted   Loot   `json:"lootGranted"`
	DisplayLevel  int    `json:"displayLevel"`
	TierGroupName string `json:"tierGroupName"`
	Tier          int    `json:"tier"`
	OverrideTier  int    `json:"overrideTier"`
}

// NotificationCatalogPurchase contains the items of a purchased offer.
type NotificationCatalogPurchase struct {
	LootResult Loot `json:"lootResult"`
}

// NotificationResearchedItem identifies an item that was researched from the
// collection book.
type NotificationResearchedItem struct {
	ItemID     string `json:"researchedItemId"`
	TemplateID string `json:"researchedTemplateId"`
}

// NotificationUnslottedItem identifies an item that was removed from the
// collection book.
type NotificationUnslottedItem struct {
	ItemID string `json:"unslottedItemId"`
}

// NotificationDailyQuestReroll identifies the new daily quest.
type NotificationDailyQuestReroll struct {
	QuestID string `json:"questId"`
}

// NotificationMissionAlertComplete contains the rewards of a mission alert.
type NotificationMissionAlertComplete struct {
	LootGranted Loot `json:"lootGranted"`
}

// NotificationPhoenixLevelUp contains the rewards of a Ventures level.
type NotificationPhoenixLevelUp struct {
	Level int       `json:"level"`
	Loot  LootGrant `json:"loot"`
}

// LootGrant is loot along with where it came from.
type LootGrant struct {
	LootSource         string `json:"lootSource"`
	LootSourceInstance string `json:"lootSourceInstance"`
	LootGranted        Loot   `json:"lootGranted"`
}

// QuestLoot contains the rewards of a quest.
type QuestLoot struct {
	QuestID string `json:"questId"`
	Loot    Loot   `json:"loot"`
}

// NotificationQuestClaim contains the rewards of one or more quests.
type NotificationQuestClaim struct {
	QuestLoot
	QuestsAndRewards []QuestLoot `json:"questsAndRewards"`
}

// NotificationRedeemSTWTokens contains the experience transferred from Save
// the World to Battle Royale.
type NotificationRedeemSTWTokens struct {
	TotalMissionXPRedeemed int `json:"totalMissionXPRedeemed"`
	TotalQuestXPRedeemed   int `json:"totalQuestXPRedeemed"`
}

// NotificationSlotItemResult identifies an item that was added to the
// collection book.
type NotificationSlotItemResult struct {
	ItemID string `json:"slottedItemId"`
}

// NotificationTerminalCommandResult is the result of ExecuteTerminalCommand.
type NotificationTerminalCommandResult struct {
	CanRepeat        bool   `json:"canRepeat"`
	RewardGranted    bool   `json:"rewardGranted"`
	SuccessActionTag string `json:"successActionTag"`
}

// NotificationUpgradeItemRarity contains the upgraded item.
type NotificationUpgradeItemRarity struct {
	ItemsGranted []LootItem `json:"itemsGranted"`
}
