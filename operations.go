package fortgo

import (
	"context"

	"github.com/8h9x/fortgo/fortnite"
	"github.com/8h9x/fortgo/mcp"
)

// This file contains a method for every known profile operation. They act on
// the authenticated account and respond with the resulting profile, see
// [mcp.Update.Profile].

// AbandonExpedition abandons an expedition.
func (c *Client) AbandonExpedition(ctx context.Context, expeditionID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AbandonExpedition", fortnite.ProfileCampaign, fortnite.AbandonExpeditionPayload{ExpeditionID: expeditionID})
}

// ActivateConsumable activates a consumable, such as an XP boost, for
// targetAccountID.
func (c *Client) ActivateConsumable(ctx context.Context, targetItemID, targetAccountID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ActivateConsumable", fortnite.ProfileCampaign, fortnite.ActivateConsumablePayload{
		TargetItemID:    targetItemID,
		TargetAccountID: targetAccountID,
	})
}

// ActivateDelilahShopToken activates the pirate shop.
func (c *Client) ActivateDelilahShopToken(ctx context.Context, tokenTemplateID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ActivateDelilahShopToken", fortnite.ProfileCommonCore, fortnite.ActivateDelilahShopTokenPayload{TokenTemplateID: tokenTemplateID})
}

// AddToCollection adds an entry to the fishing or character collection. It
// requires the permissions of a dedicated server.
func (c *Client) AddToCollection(ctx context.Context, payload fortnite.AddToCollectionPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AddToCollection", fortnite.ProfileCollections, payload, fortnite.WithRoute(fortnite.ProfileRouteDedicatedServer))
}

// ApplyVote votes in an election.
func (c *Client) ApplyVote(ctx context.Context, offerID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ApplyVote", fortnite.ProfileAthena, fortnite.ApplyVotePayload{OfferID: offerID})
}

// AssignDefenderToLoadout assigns a defender to a loadout.
func (c *Client) AssignDefenderToLoadout(ctx context.Context, payload fortnite.AssignDefenderToLoadoutPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AssignDefenderToLoadout", fortnite.ProfileCampaign, payload)
}

// AssignGadgetToLoadout assigns a gadget to a loadout. slotIndex is either 0 or
// 1.
func (c *Client) AssignGadgetToLoadout(ctx context.Context, gadgetID, loadoutID string, slotIndex uint8) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AssignGadgetToLoadout", fortnite.ProfileCampaign, fortnite.AssignGadgetToLoadoutPayload{
		GadgetID:  gadgetID,
		LoadoutID: loadoutID,
		SlotIndex: slotIndex,
	})
}

// AssignHeroToLoadout assigns a hero to a loadout.
func (c *Client) AssignHeroToLoadout(ctx context.Context, payload fortnite.AssignHeroToLoadoutPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AssignHeroToLoadout", fortnite.ProfileCampaign, payload)
}

// AssignTeamPerkToLoadout assigns a team perk to a loadout.
func (c *Client) AssignTeamPerkToLoadout(ctx context.Context, payload fortnite.AssignTeamPerkToLoadoutPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AssignTeamPerkToLoadout", fortnite.ProfileCampaign, payload)
}

// AssignWeaponToDefender assigns a weapon schematic to a defender.
func (c *Client) AssignWeaponToDefender(ctx context.Context, payload fortnite.AssignWeaponToDefenderPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AssignWeaponToDefender", fortnite.ProfileCampaign, payload)
}

// AssignWorkerToSquad assigns a survivor to a squad.
func (c *Client) AssignWorkerToSquad(ctx context.Context, payload fortnite.AssignWorkerToSquadPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AssignWorkerToSquad", fortnite.ProfileCampaign, payload)
}

// AssignWorkerToSquadBatch assigns several survivors to squads.
func (c *Client) AssignWorkerToSquadBatch(ctx context.Context, payload fortnite.AssignWorkerToSquadBatchPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AssignWorkerToSquadBatch", fortnite.ProfileCampaign, payload)
}

// AthenaPinQuest pins a quest. It was replaced by [Client.AthenaTrackQuests].
func (c *Client) AthenaPinQuest(ctx context.Context, pinnedQuest string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AthenaPinQuest", fortnite.ProfileAthena, fortnite.AthenaPinQuestPayload{PinnedQuest: pinnedQuest})
}

// AthenaRemoveQuests removes quests.
func (c *Client) AthenaRemoveQuests(ctx context.Context, removedQuests []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AthenaRemoveQuests", fortnite.ProfileAthena, fortnite.AthenaRemoveQuestsPayload{RemovedQuests: removedQuests})
}

// AthenaTrackQuests tracks quests by their template IDs.
func (c *Client) AthenaTrackQuests(ctx context.Context, questTemplateIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "AthenaTrackQuests", fortnite.ProfileAthena, fortnite.AthenaTrackQuestsPayload{TrackedQuestTemplateIDs: questTemplateIDs})
}

// BulkUpdateCollections updates several entries of the fishing or character
// collection. It requires the permissions of a dedicated server.
func (c *Client) BulkUpdateCollections(ctx context.Context, payload fortnite.BulkUpdateCollectionsPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "BulkUpdateCollections", fortnite.ProfileCollections, payload, fortnite.WithRoute(fortnite.ProfileRouteDedicatedServer))
}

// CancelOrResumeSubscription cancels or resumes a subscription, such as
// Fortnite Crew.
func (c *Client) CancelOrResumeSubscription(ctx context.Context, payload fortnite.CancelOrResumeSubscriptionPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "CancelOrResumeSubscription", fortnite.ProfileCommonCore, payload)
}

// ChallengeBundleLevelUp levels up a challenge bundle.
func (c *Client) ChallengeBundleLevelUp(ctx context.Context, bundleIDToLevel string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ChallengeBundleLevelUp", fortnite.ProfileAthena, fortnite.ChallengeBundleLevelUpPayload{BundleIDToLevel: bundleIDToLevel})
}

// ClaimCollectedResources claims collected resources, such as research points.
func (c *Client) ClaimCollectedResources(ctx context.Context, collectorsToClaim []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimCollectedResources", fortnite.ProfileCampaign, fortnite.ClaimCollectedResourcesPayload{CollectorsToClaim: collectorsToClaim})
}

// ClaimCollectionBookPageRewards claims the rewards of a collection book page.
// profileID is [fortnite.ProfileCollectionBookPeople0] or
// [fortnite.ProfileCollectionBookSchematics0].
func (c *Client) ClaimCollectionBookPageRewards(ctx context.Context, profileID mcp.ProfileID, payload fortnite.ClaimCollectionBookPageRewardsPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimCollectionBookPageRewards", profileID, payload)
}

// ClaimCollectionBookRewards claims the rewards of a collection book level.
func (c *Client) ClaimCollectionBookRewards(ctx context.Context, payload fortnite.ClaimCollectionBookRewardsPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimCollectionBookRewards", fortnite.ProfileCampaign, payload)
}

// ClaimImportFriendsReward claims the reward for importing friends.
func (c *Client) ClaimImportFriendsReward(ctx context.Context, network fortnite.ESocialImportPanelPlatform) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimImportFriendsReward", fortnite.ProfileCommonCore, fortnite.ClaimImportFriendsRewardPayload{Network: network})
}

// ClaimLoginReward claims the daily reward.
func (c *Client) ClaimLoginReward(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimLoginReward", fortnite.ProfileCampaign, nil)
}

// ClaimMFAEnabled claims the reward for enabling two-factor authentication.
func (c *Client) ClaimMFAEnabled(ctx context.Context, claimForSTW bool) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimMfaEnabled", fortnite.ProfileCommonCore, fortnite.ClaimMFAEnabledPayload{ClaimForSTW: claimForSTW})
}

// ClaimMissionAlertRewards claims the rewards of completed mission alerts.
func (c *Client) ClaimMissionAlertRewards(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimMissionAlertRewards", fortnite.ProfileCampaign, nil)
}

// ClaimQuestReward claims the reward of a quest. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) ClaimQuestReward(ctx context.Context, profileID mcp.ProfileID, payload fortnite.ClaimQuestRewardPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimQuestReward", profileID, payload)
}

// ClaimSubscriptionRewards claims the rewards of a subscription, such as
// Fortnite Crew.
func (c *Client) ClaimSubscriptionRewards(ctx context.Context, payload fortnite.ClaimSubscriptionRewardsPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClaimSubscriptionRewards", fortnite.ProfileCommonCore, payload)
}

// ClearHeroLoadout resets a hero loadout.
func (c *Client) ClearHeroLoadout(ctx context.Context, loadoutID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClearHeroLoadout", fortnite.ProfileCampaign, fortnite.ClearHeroLoadoutPayload{LoadoutID: loadoutID})
}

// ClientQuestLogin generates daily quests, unless this was already done.
// streamingAppKey may be empty. profileID is [fortnite.ProfileAthena] or
// [fortnite.ProfileCampaign].
func (c *Client) ClientQuestLogin(ctx context.Context, profileID mcp.ProfileID, streamingAppKey string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ClientQuestLogin", profileID, fortnite.ClientQuestLoginPayload{StreamingAppKey: streamingAppKey})
}

// CollectExpedition collects the rewards of an expedition.
func (c *Client) CollectExpedition(ctx context.Context, payload fortnite.CollectExpeditionPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "CollectExpedition", fortnite.ProfileCampaign, payload)
}

// CompletePlayerSurvey marks a survey as completed.
func (c *Client) CompletePlayerSurvey(ctx context.Context, payload fortnite.CompletePlayerSurveyPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "CompletePlayerSurvey", fortnite.ProfileCommonCore, payload)
}

// ConvertItem evolves an item.
func (c *Client) ConvertItem(ctx context.Context, payload fortnite.ConvertItemPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ConvertItem", fortnite.ProfileCampaign, payload)
}

// ConvertLegacyAlterations converts the legacy perks of a schematic.
func (c *Client) ConvertLegacyAlterations(ctx context.Context, targetItemID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ConvertLegacyAlterations", fortnite.ProfileCampaign, fortnite.ConvertLegacyAlterationsPayload{TargetItemID: targetItemID})
}

// ConvertSlottedItem evolves an item in the collection book. profileID is
// [fortnite.ProfileCollectionBookPeople0] or
// [fortnite.ProfileCollectionBookSchematics0].
func (c *Client) ConvertSlottedItem(ctx context.Context, profileID mcp.ProfileID, payload fortnite.ConvertSlottedItemPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ConvertSlottedItem", profileID, payload)
}

// CopyCosmeticLoadout copies a cosmetic loadout. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) CopyCosmeticLoadout(ctx context.Context, profileID mcp.ProfileID, payload fortnite.CopyCosmeticLoadoutPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "CopyCosmeticLoadout", profileID, payload)
}

// CraftWorldItem crafts an item.
func (c *Client) CraftWorldItem(ctx context.Context, payload fortnite.CraftWorldItemPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "CraftWorldItem", fortnite.ProfileTheater0, payload)
}

// DeleteBattleLabIsland deletes a Battle Lab island.
func (c *Client) DeleteBattleLabIsland(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "DeleteBattleLabIsland", fortnite.ProfileCreative, nil)
}

// DeleteCosmeticLoadout deletes a cosmetic loadout. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) DeleteCosmeticLoadout(ctx context.Context, profileID mcp.ProfileID, payload fortnite.DeleteCosmeticLoadoutPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "DeleteCosmeticLoadout", profileID, payload)
}

// DeleteModularCosmeticLoadout deletes a preset of a section of the locker.
func (c *Client) DeleteModularCosmeticLoadout(ctx context.Context, payload fortnite.ModularCosmeticLoadoutPresetPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "DeleteModularCosmeticLoadout", fortnite.ProfileAthena, payload)
}

// DestroyWorldItems destroys items without returning any resources. profileID
// is [fortnite.ProfileOutpost0], [fortnite.ProfileTheater0],
// [fortnite.ProfileTheater1] or [fortnite.ProfileTheater2].
func (c *Client) DestroyWorldItems(ctx context.Context, profileID mcp.ProfileID, itemIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "DestroyWorldItems", profileID, fortnite.DestroyWorldItemsPayload{ItemIDs: itemIDs})
}

// DisassembleWorldItems recycles items into resources. profileID is
// [fortnite.ProfileTheater0], [fortnite.ProfileTheater1] or
// [fortnite.ProfileTheater2].
func (c *Client) DisassembleWorldItems(ctx context.Context, profileID mcp.ProfileID, payload fortnite.DisassembleWorldItemsPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "DisassembleWorldItems", profileID, payload)
}

// EquipModularCosmeticLoadoutPreset equips a preset of a section of the locker.
func (c *Client) EquipModularCosmeticLoadoutPreset(ctx context.Context, payload fortnite.ModularCosmeticLoadoutPresetPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "EquipModularCosmeticLoadoutPreset", fortnite.ProfileAthena, payload)
}

// ExchangeGameCurrencyForBattlePassOffer buys battle pass items using battle
// stars.
func (c *Client) ExchangeGameCurrencyForBattlePassOffer(ctx context.Context, offerItemIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ExchangeGameCurrencyForBattlePassOffer", fortnite.ProfileAthena, fortnite.ExchangeGameCurrencyForBattlePassOfferPayload{OfferItemIDList: offerItemIDs})
}

// ExchangeGameCurrencyForSeasonPassOffer buys season pass items using battle
// stars.
func (c *Client) ExchangeGameCurrencyForSeasonPassOffer(ctx context.Context, payload fortnite.ExchangeGameCurrencyForSeasonPassOfferPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ExchangeGameCurrencyForSeasonPassOffer", fortnite.ProfileAthena, payload)
}

// ExchangeGiftToken exchanges a gift token.
func (c *Client) ExchangeGiftToken(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ExchangeGiftToken", fortnite.ProfileAthena, nil)
}

// ExecuteTerminalCommand submits a command to the lobby terminal.
func (c *Client) ExecuteTerminalCommand(ctx context.Context, command string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ExecuteTerminalCommand", fortnite.ProfileAthena, fortnite.ExecuteTerminalCommandPayload{Command: command})
}

// FortRerollDailyQuest replaces a daily quest. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) FortRerollDailyQuest(ctx context.Context, profileID mcp.ProfileID, questID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "FortRerollDailyQuest", profileID, fortnite.FortRerollDailyQuestPayload{QuestID: questID})
}

// GiftCatalogEntry buys an offer for friends using the account's own V-Bucks.
func (c *Client) GiftCatalogEntry(ctx context.Context, payload fortnite.GiftCatalogEntryPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "GiftCatalogEntry", fortnite.ProfileCommonCore, payload)
}

// InitializeTheater initializes a theater, such as Stonewood. profileID is
// [fortnite.ProfileTheater0], [fortnite.ProfileTheater1] or
// [fortnite.ProfileTheater2]. It requires the permissions of a dedicated
// server.
func (c *Client) InitializeTheater(ctx context.Context, profileID mcp.ProfileID, theaterGUID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "InitializeTheater", profileID, fortnite.InitializeTheaterPayload{TheaterGUID: theaterGUID}, fortnite.WithRoute(fortnite.ProfileRouteDedicatedServer))
}

// IssueFriendCode issues a friend code.
func (c *Client) IssueFriendCode(ctx context.Context, codeTokenType string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "IssueFriendCode", fortnite.ProfileCommonCore, fortnite.IssueFriendCodePayload{CodeTokenType: codeTokenType})
}

// MarkCollectedItemsSeen marks entries of the fishing or character collection
// as seen.
func (c *Client) MarkCollectedItemsSeen(ctx context.Context, payload fortnite.MarkCollectedItemsSeenPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "MarkCollectedItemsSeen", fortnite.ProfileCollections, payload)
}

// MarkItemSeen marks items as seen. profileID is [fortnite.ProfileAthena],
// [fortnite.ProfileCampaign] or [fortnite.ProfileCommonCore].
func (c *Client) MarkItemSeen(ctx context.Context, profileID mcp.ProfileID, itemIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "MarkItemSeen", profileID, fortnite.MarkItemSeenPayload{ItemIDs: itemIDs})
}

// MarkNewQuestNotificationSent marks the notifications of new quests as sent.
// profileID is [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) MarkNewQuestNotificationSent(ctx context.Context, profileID mcp.ProfileID, itemIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "MarkNewQuestNotificationSent", profileID, fortnite.MarkNewQuestNotificationSentPayload{ItemIDs: itemIDs})
}

// ModifyQuickbar sets the items of the quickbar. profileID is
// [fortnite.ProfileTheater0], [fortnite.ProfileTheater1] or
// [fortnite.ProfileTheater2].
func (c *Client) ModifyQuickbar(ctx context.Context, profileID mcp.ProfileID, payload fortnite.ModifyQuickbarPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ModifyQuickbar", profileID, payload)
}

// OpenCardPack opens a card pack, such as a llama or a chest.
func (c *Client) OpenCardPack(ctx context.Context, payload fortnite.OpenCardPackPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "OpenCardPack", fortnite.ProfileCampaign, payload)
}

// OpenCardPackBatch opens several card packs.
func (c *Client) OpenCardPackBatch(ctx context.Context, cardPackItemIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "OpenCardPackBatch", fortnite.ProfileCampaign, fortnite.OpenCardPackBatchPayload{CardPackItemIDs: cardPackItemIDs})
}

// PopulatePrerolledOffers determines the content of the X-ray llamas in the
// shop.
func (c *Client) PopulatePrerolledOffers(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "PopulatePrerolledOffers", fortnite.ProfileCampaign, nil)
}

// PromoteItem supercharges a schematic. profileID is
// [fortnite.ProfileCampaign], [fortnite.ProfileCollectionBookPeople0] or
// [fortnite.ProfileCollectionBookSchematics0].
func (c *Client) PromoteItem(ctx context.Context, profileID mcp.ProfileID, targetItemID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "PromoteItem", profileID, fortnite.PromoteItemPayload{TargetItemID: targetItemID})
}

// PurchaseCatalogEntry buys an offer from the catalog.
func (c *Client) PurchaseCatalogEntry(ctx context.Context, payload fortnite.PurchaseCatalogEntryPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "PurchaseCatalogEntry", fortnite.ProfileCommonCore, payload)
}

// PurchaseMultipleCatalogEntries buys several offers from the catalog.
func (c *Client) PurchaseMultipleCatalogEntries(ctx context.Context, payload fortnite.PurchaseMultipleCatalogEntriesPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "PurchaseMultipleCatalogEntries", fortnite.ProfileCommonCore, payload)
}

// PurchaseOrUpgradeHomebaseNode buys or upgrades a gadget or tool.
func (c *Client) PurchaseOrUpgradeHomebaseNode(ctx context.Context, nodeID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "PurchaseOrUpgradeHomebaseNode", fortnite.ProfileCampaign, fortnite.PurchaseOrUpgradeHomebaseNodePayload{NodeID: nodeID})
}

// PurchaseResearchStatUpgrade buys a research level.
func (c *Client) PurchaseResearchStatUpgrade(ctx context.Context, statID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "PurchaseResearchStatUpgrade", fortnite.ProfileCampaign, fortnite.PurchaseResearchStatUpgradePayload{StatID: statID})
}

// PutModularCosmeticLoadout changes a preset of a section of the locker.
func (c *Client) PutModularCosmeticLoadout(ctx context.Context, payload fortnite.PutModularCosmeticLoadoutPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "PutModularCosmeticLoadout", fortnite.ProfileAthena, payload)
}

// QueryProfile returns a profile without changing it. It contains the full
// profile unless [fortnite.WithRevision] is used.
func (c *Client) QueryProfile(ctx context.Context, profileID mcp.ProfileID, opts ...fortnite.ProfileOption) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "QueryProfile", profileID, nil, opts...)
}

// RecordCampaignMatchEnded is sent by the game at the end of a Save the World
// match.
func (c *Client) RecordCampaignMatchEnded(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RecordCampaignMatchEnded", fortnite.ProfileAthena, nil)
}

// RecycleItem recycles an item.
func (c *Client) RecycleItem(ctx context.Context, targetItemID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RecycleItem", fortnite.ProfileCampaign, fortnite.RecycleItemPayload{TargetItemID: targetItemID})
}

// RecycleItemBatch recycles several items.
func (c *Client) RecycleItemBatch(ctx context.Context, targetItemIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RecycleItemBatch", fortnite.ProfileCampaign, fortnite.RecycleItemBatchPayload{TargetItemIDs: targetItemIDs})
}

// RedeemRealMoneyPurchases claims the items of real money purchases.
func (c *Client) RedeemRealMoneyPurchases(ctx context.Context, payload fortnite.RedeemRealMoneyPurchasesPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RedeemRealMoneyPurchases", fortnite.ProfileCommonCore, payload)
}

// RedeemResearchToken researches the schematic of a looted weapon.
func (c *Client) RedeemResearchToken(ctx context.Context, index int) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RedeemResearchToken", fortnite.ProfileCampaign, fortnite.RedeemResearchTokenPayload{Index: index})
}

// RedeemSTWAccoladeTokens transfers experience that was gained in Save the
// World to Battle Royale.
func (c *Client) RedeemSTWAccoladeTokens(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RedeemSTWAccoladeTokens", fortnite.ProfileAthena, nil)
}

// RefreshExpeditions generates new expeditions.
func (c *Client) RefreshExpeditions(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RefreshExpeditions", fortnite.ProfileCampaign, nil)
}

// RefundItem resets an item and returns the spent resources.
func (c *Client) RefundItem(ctx context.Context, targetItemID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RefundItem", fortnite.ProfileCampaign, fortnite.RefundItemPayload{TargetItemID: targetItemID})
}

// RefundMtxPurchase refunds an offer that was bought using V-Bucks.
func (c *Client) RefundMtxPurchase(ctx context.Context, payload fortnite.RefundMtxPurchasePayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RefundMtxPurchase", fortnite.ProfileCommonCore, payload)
}

// RemoveGiftBox removes gift boxes from any profile.
func (c *Client) RemoveGiftBox(ctx context.Context, profileID mcp.ProfileID, giftBoxItemIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RemoveGiftBox", profileID, fortnite.RemoveGiftBoxPayload{GiftBoxItemIDs: giftBoxItemIDs})
}

// RequestRestedStateIncrease adds supercharged XP. It only works during
// Winterfest.
func (c *Client) RequestRestedStateIncrease(ctx context.Context, payload fortnite.RequestRestedStateIncreasePayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RequestRestedStateIncrease", fortnite.ProfileAthena, payload)
}

// ResearchItemFromCollectionBook researches an item from the collection book.
// profileID is [fortnite.ProfileCampaign], [fortnite.ProfileTheater0],
// [fortnite.ProfileTheater1] or [fortnite.ProfileTheater2].
func (c *Client) ResearchItemFromCollectionBook(ctx context.Context, profileID mcp.ProfileID, templateID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ResearchItemFromCollectionBook", profileID, fortnite.ResearchItemFromCollectionBookPayload{TemplateID: templateID})
}

// RespecAlteration replaces a perk of a schematic.
func (c *Client) RespecAlteration(ctx context.Context, payload fortnite.RespecAlterationPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RespecAlteration", fortnite.ProfileCampaign, payload)
}

// RespecResearch resets all research levels.
func (c *Client) RespecResearch(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RespecResearch", fortnite.ProfileCampaign, nil)
}

// RespecUpgrades resets all upgrades.
func (c *Client) RespecUpgrades(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "RespecUpgrades", fortnite.ProfileCampaign, nil)
}

// SetActiveArchetype selects the active archetype of a cosmetic, such as the
// kind of vehicle.
func (c *Client) SetActiveArchetype(ctx context.Context, payload fortnite.SetActiveArchetypePayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetActiveArchetype", fortnite.ProfileAthena, payload)
}

// SetActiveHeroLoadout selects the active hero loadout.
func (c *Client) SetActiveHeroLoadout(ctx context.Context, selectedLoadout string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetActiveHeroLoadout", fortnite.ProfileCampaign, fortnite.SetActiveHeroLoadoutPayload{SelectedLoadout: selectedLoadout})
}

// SetAffiliateName selects the supported creator.
func (c *Client) SetAffiliateName(ctx context.Context, affiliateName string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetAffiliateName", fortnite.ProfileCommonCore, fortnite.SetAffiliateNamePayload{AffiliateName: affiliateName})
}

// SetCosmeticLockerBanner sets the banner of a loadout. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
//
// Deprecated: The game uses the locker service instead, see
// [github.com/8h9x/fortgo/locker.Client.UpdateActiveLoadoutGroup].
func (c *Client) SetCosmeticLockerBanner(ctx context.Context, profileID mcp.ProfileID, payload fortnite.SetCosmeticLockerBannerPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetCosmeticLockerBanner", profileID, payload)
}

// SetCosmeticLockerName renames a loadout. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
//
// Deprecated: The game uses the locker service instead, see
// [github.com/8h9x/fortgo/locker.Client.UpdateActiveLoadoutGroup].
func (c *Client) SetCosmeticLockerName(ctx context.Context, profileID mcp.ProfileID, payload fortnite.SetCosmeticLockerNamePayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetCosmeticLockerName", profileID, payload)
}

// SetCosmeticLockerSlot changes a slot of a loadout. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
//
// Deprecated: The game uses the locker service instead, see
// [github.com/8h9x/fortgo/locker.Client.UpdateActiveLoadoutGroup].
func (c *Client) SetCosmeticLockerSlot(ctx context.Context, profileID mcp.ProfileID, payload fortnite.SetCosmeticLockerSlotPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetCosmeticLockerSlot", profileID, payload)
}

// SetCosmeticLockerSlots changes several slots of a loadout. profileID is
// [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
//
// Deprecated: The game uses the locker service instead, see
// [github.com/8h9x/fortgo/locker.Client.UpdateActiveLoadoutGroup].
func (c *Client) SetCosmeticLockerSlots(ctx context.Context, profileID mcp.ProfileID, payload fortnite.SetCosmeticLockerSlotsPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetCosmeticLockerSlots", profileID, payload)
}

// SetFactionChoice chooses a faction.
func (c *Client) SetFactionChoice(ctx context.Context, factionTokenTemplateID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetFactionChoice", fortnite.ProfileAthena, fortnite.SetFactionChoicePayload{FactionTokenTemplateID: factionTokenTemplateID})
}

// SetForcedIntroPlayed marks an intro as played.
func (c *Client) SetForcedIntroPlayed(ctx context.Context, forcedIntroName string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetForcedIntroPlayed", fortnite.ProfileCommonCore, fortnite.SetForcedIntroPlayedPayload{ForcedIntroName: forcedIntroName})
}

// SetGameplayStats sets gameplay stats.
func (c *Client) SetGameplayStats(ctx context.Context, stats []fortnite.NamedStat) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetGameplayStats", fortnite.ProfileCampaign, fortnite.SetGameplayStatsPayload{GameplayStats: stats})
}

// SetHardcoreModifier enables or disables hardcore modifiers.
func (c *Client) SetHardcoreModifier(ctx context.Context, payload fortnite.SetHardcoreModifierPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetHardcoreModifier", fortnite.ProfileAthena, payload)
}

// SetHeroCosmeticVariants sets the styles of a hero.
func (c *Client) SetHeroCosmeticVariants(ctx context.Context, payload fortnite.SetHeroCosmeticVariantsPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetHeroCosmeticVariants", fortnite.ProfileCampaign, payload)
}

// SetHomebaseBanner sets the banner that is visible to everyone.
func (c *Client) SetHomebaseBanner(ctx context.Context, payload fortnite.SetHomebaseBannerPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetHomebaseBanner", fortnite.ProfileCommonPublic, payload)
}

// SetHomebaseName renames the homebase.
//
// Deprecated: Homebases no longer have a name.
func (c *Client) SetHomebaseName(ctx context.Context, homebaseName string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetHomebaseName", fortnite.ProfileCommonPublic, fortnite.SetHomebaseNamePayload{HomebaseName: homebaseName})
}

// SetIntroGamePlayed marks the intro game as played.
func (c *Client) SetIntroGamePlayed(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetIntroGamePlayed", fortnite.ProfileCommonCore, nil)
}

// SetItemArchivedStatusBatch archives or restores cosmetics.
func (c *Client) SetItemArchivedStatusBatch(ctx context.Context, payload fortnite.SetItemArchivedStatusBatchPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetItemArchivedStatusBatch", fortnite.ProfileAthena, payload)
}

// SetItemFavoriteStatus adds or removes an item from the favorites. profileID
// is [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) SetItemFavoriteStatus(ctx context.Context, profileID mcp.ProfileID, payload fortnite.SetItemFavoriteStatusPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetItemFavoriteStatus", profileID, payload)
}

// SetItemFavoriteStatusBatch adds or removes several items from the favorites.
// profileID is [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) SetItemFavoriteStatusBatch(ctx context.Context, profileID mcp.ProfileID, payload fortnite.SetItemFavoriteStatusBatchPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetItemFavoriteStatusBatch", profileID, payload)
}

// SetLoadoutShuffleEnabled enables or disables shuffling a section of the
// locker.
func (c *Client) SetLoadoutShuffleEnabled(ctx context.Context, payload fortnite.SetLoadoutShuffleEnabledPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetLoadoutShuffleEnabled", fortnite.ProfileAthena, payload)
}

// SetMatchmakingBansViewed marks matchmaking bans as viewed. It fails if there
// are none.
func (c *Client) SetMatchmakingBansViewed(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetMatchmakingBansViewed", fortnite.ProfileCommonCore, nil)
}

// SetMtxPlatform selects the platform whose V-Bucks are spent.
func (c *Client) SetMtxPlatform(ctx context.Context, newPlatform string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetMtxPlatform", fortnite.ProfileCommonCore, fortnite.SetMtxPlatformPayload{NewPlatform: newPlatform})
}

// SetPartyAssistQuest selects the quest that party members help with.
func (c *Client) SetPartyAssistQuest(ctx context.Context, questID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetPartyAssistQuest", fortnite.ProfileAthena, fortnite.SetPartyAssistQuestPayload{QuestID: questID})
}

// SetPinnedQuests pins quests.
func (c *Client) SetPinnedQuests(ctx context.Context, pinnedQuestIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetPinnedQuests", fortnite.ProfileCampaign, fortnite.SetPinnedQuestsPayload{PinnedQuestIDs: pinnedQuestIDs})
}

// SetRandomCosmeticLoadoutFlag sets whether a random loadout is used. profileID
// is [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) SetRandomCosmeticLoadoutFlag(ctx context.Context, profileID mcp.ProfileID, random bool) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetRandomCosmeticLoadoutFlag", profileID, fortnite.SetRandomCosmeticLoadoutFlagPayload{Random: random})
}

// SetReceiveGiftsEnabled sets whether the account can receive gifts.
func (c *Client) SetReceiveGiftsEnabled(ctx context.Context, receiveGifts bool) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetReceiveGiftsEnabled", fortnite.ProfileCommonCore, fortnite.SetReceiveGiftsEnabledPayload{ReceiveGifts: receiveGifts})
}

// SetRewardGraphConfig sets the config of a reward graph.
func (c *Client) SetRewardGraphConfig(ctx context.Context, payload fortnite.SetRewardGraphConfigPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetRewardGraphConfig", fortnite.ProfileAthena, payload)
}

// SetSeasonPassAutoClaim sets whether the rewards of passes are claimed
// automatically.
func (c *Client) SetSeasonPassAutoClaim(ctx context.Context, seasonIDs []string, enabled bool) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SetSeasonPassAutoClaim", fortnite.ProfileAthena, fortnite.SetSeasonPassAutoClaimPayload{SeasonIDs: seasonIDs, Enabled: enabled})
}

// SkipTutorial skips the tutorial.
func (c *Client) SkipTutorial(ctx context.Context) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "SkipTutorial", fortnite.ProfileCampaign, nil)
}

// StartExpedition starts an expedition.
func (c *Client) StartExpedition(ctx context.Context, payload fortnite.StartExpeditionPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "StartExpedition", fortnite.ProfileCampaign, payload)
}

// StorageTransfer moves items between the backpack and the storage.
func (c *Client) StorageTransfer(ctx context.Context, payload fortnite.StorageTransferPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "StorageTransfer", fortnite.ProfileTheater0, payload)
}

// ToggleQuestActiveState toggles whether quests are active.
func (c *Client) ToggleQuestActiveState(ctx context.Context, questIDs []string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "ToggleQuestActiveState", fortnite.ProfileAthena, fortnite.ToggleQuestActiveStatePayload{QuestIDs: questIDs})
}

// UnassignAllSquads removes all survivors from squads.
func (c *Client) UnassignAllSquads(ctx context.Context, squadIDs []fortnite.SquadAttribute) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UnassignAllSquads", fortnite.ProfileCampaign, fortnite.UnassignAllSquadsPayload{SquadIDs: squadIDs})
}

// UnlockRewardNode unlocks a reward, such as a Winterfest present.
func (c *Client) UnlockRewardNode(ctx context.Context, payload fortnite.UnlockRewardNodePayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UnlockRewardNode", fortnite.ProfileAthena, payload)
}

// UnslotItemFromCollectionBook moves an item from the collection book back into
// the inventory. profileID is [fortnite.ProfileCampaign].
func (c *Client) UnslotItemFromCollectionBook(ctx context.Context, profileID mcp.ProfileID, payload fortnite.UnslotItemFromCollectionBookPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UnslotItemFromCollectionBook", profileID, payload)
}

// UpdateQuestClientObjectives advances quest objectives that are tracked by the
// client. profileID is [fortnite.ProfileAthena] or [fortnite.ProfileCampaign].
func (c *Client) UpdateQuestClientObjectives(ctx context.Context, profileID mcp.ProfileID, payload fortnite.UpdateQuestClientObjectivesPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UpdateQuestClientObjectives", profileID, payload)
}

// UpgradeAlteration upgrades a perk of a schematic.
func (c *Client) UpgradeAlteration(ctx context.Context, payload fortnite.UpgradeAlterationPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UpgradeAlteration", fortnite.ProfileCampaign, payload)
}

// UpgradeItem upgrades an item by one level.
func (c *Client) UpgradeItem(ctx context.Context, targetItemID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UpgradeItem", fortnite.ProfileCampaign, fortnite.UpgradeItemPayload{TargetItemID: targetItemID})
}

// UpgradeItemBulk upgrades an item to the desired level and tier.
func (c *Client) UpgradeItemBulk(ctx context.Context, payload fortnite.UpgradeItemBulkPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UpgradeItemBulk", fortnite.ProfileCampaign, payload)
}

// UpgradeItemRarity upgrades the rarity of a hero or schematic.
func (c *Client) UpgradeItemRarity(ctx context.Context, targetItemID string) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UpgradeItemRarity", fortnite.ProfileCampaign, fortnite.UpgradeItemRarityPayload{TargetItemID: targetItemID})
}

// UpgradeSlottedItem upgrades an item in the collection book. profileID is
// [fortnite.ProfileCollectionBookPeople0] or
// [fortnite.ProfileCollectionBookSchematics0].
func (c *Client) UpgradeSlottedItem(ctx context.Context, profileID mcp.ProfileID, payload fortnite.UpgradeSlottedItemPayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "UpgradeSlottedItem", profileID, payload)
}

// VerifyRealMoneyPurchase verifies the receipt of a real money purchase.
func (c *Client) VerifyRealMoneyPurchase(ctx context.Context, payload fortnite.VerifyRealMoneyPurchasePayload) (mcp.Response, error) {
	return c.ProfileOperation(ctx, "VerifyRealMoneyPurchase", fortnite.ProfileCommonCore, payload)
}
