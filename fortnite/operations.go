package fortnite

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// This file contains the payloads of profile operations. Each is named after its
// operation, where it is documented.

type AbandonExpeditionPayload struct {
	ExpeditionID string `json:"expeditionId"`
}

type ActivateConsumablePayload struct {
	TargetItemID    string `json:"targetItemId"`
	TargetAccountID string `json:"targetAccountId"`
}

type AddToCollectionPayload struct {
	Category    string              `json:"category"`
	Variant     string              `json:"variant"`
	ContextTags []string            `json:"contextTags"`
	Properties  map[string]any      `json:"properties"`
	SeenState   EFortCollectedState `json:"seenState"`
	Count       int                 `json:"count"`
}

type ApplyVotePayload struct {
	OfferID string `json:"offerId"`
}

type AssignGadgetToLoadoutPayload struct {
	GadgetID  string `json:"gadgetId"`
	LoadoutID string `json:"loadoutId"`
	SlotIndex uint8  `json:"slotIndex"` // either 0 or 1
}

type AssignHeroToLoadoutPayload struct {
	HeroID    string `json:"heroId"`
	LoadoutID string `json:"loadoutId"`
	SlotName  string `json:"slotName"`
}

type AssignTeamPerkToLoadoutPayload struct {
	TeamPerkID string `json:"teamPerkId"`
	LoadoutID  string `json:"loadoutId"`
}

type AssignWorkerToSquadPayload struct {
	CharacterID string         `json:"characterId"`
	SquadID     SquadAttribute `json:"squadId"`
	SlotIndex   uint8          `json:"slotIndex"`
}

type AssignWorkerToSquadBatchPayload struct {
	CharacterIDs []string         `json:"characterIds"`
	SquadIDs     []SquadAttribute `json:"squadIds"`
	SlotIndices  []int            `json:"slotIndices"`
}

type AthenaPinQuestPayload struct {
	PinnedQuest string `json:"pinnedQuest"`
}

type AthenaRemoveQuestsPayload struct {
	RemovedQuests []string `json:"removedQuests"`
}

type BulkUpdateCollectionsPayload struct {
	Items []AddToCollectionPayload `json:"items"`
}

type CancelOrResumeSubscriptionPayload struct {
	AppStore             string `json:"appStore"`
	UniqueSubscriptionID string `json:"uniqueSubscriptionId"`
	WillAutoRenew        bool   `json:"willAutoRenew"`
}

type ChallengeBundleLevelUpPayload struct {
	BundleIDToLevel string `json:"bundleIdToLevel"`
}

type ClaimCollectedResourcesPayload struct {
	CollectorsToClaim []string `json:"collectorsToClaim"`
}

type ClaimCollectionBookPageRewardsPayload struct {
	PageTemplateID      string `json:"pageTemplateId"`
	SectionID           string `json:"sectionId"`
	SelectedRewardIndex int    `json:"selectedRewardIndex"`
}

type ClaimCollectionBookRewardsPayload struct {
	RequiredXP          int `json:"requiredXP"`
	SelectedRewardIndex int `json:"selectedRewardIndex"`
}

type ClaimImportFriendsRewardPayload struct {
	Network ESocialImportPanelPlatform `json:"network"`
}

type ClaimMFAEnabledPayload struct {
	ClaimForSTW bool `json:"bClaimForStw"`
}

type ClaimQuestRewardPayload struct {
	QuestID             string `json:"questId"`
	SelectedRewardIndex int    `json:"selectedRewardIndex"`
}

type ClaimSubscriptionRewardsPayload struct {
	AppStore             string `json:"appStore"`
	UniqueSubscriptionID string `json:"uniqueSubscriptionId"`
	ReceiptInfo          string `json:"receiptInfo"`
}

type ClearHeroLoadoutPayload struct {
	LoadoutID string `json:"loadoutId"`
}

type ClientQuestLoginPayload struct {
	StreamingAppKey string `json:"streamingAppKey"`
}

type CollectExpeditionPayload struct {
	ExpeditionTemplate string `json:"expeditionTemplate"`
	ExpeditionID       string `json:"expeditionId"`
}

type CompletePlayerSurveyPayload struct {
	SurveyID                 string `json:"surveyId"`
	UpdateAllSurveysMetadata bool   `json:"bUpdateAllSurveysMetadata"`
}

type ConvertItemPayload struct {
	TargetItemID    string `json:"targetItemId"`
	ConversionIndex uint8  `json:"conversionIndex"`
}

type ConvertSlottedItemPayload struct {
	TargetItemID    string `json:"targetItemId"`
	ConversionIndex uint8  `json:"ConversionIndex"`
}

type CopyCosmeticLoadoutPayload struct {
	SourceIndex         int    `json:"sourceIndex"`
	TargetIndex         int    `json:"targetIndex"`
	OptNewNameForTarget string `json:"optNewNameForTarget"`
}

type CraftWorldItemPayload struct {
	TargetSchematicItemID string `json:"targetSchematicItemId"`
	NumTimesToCraft       int    `json:"numTimesToCraft"`
	TargetSchematicTier   string `json:"targetSchematicTier"`
}

type DeleteCosmeticLoadoutPayload struct {
	Index                int  `json:"index"`
	FallbackLoadoutIndex int  `json:"fallbackLoadoutIndex"`
	LeaveNullSlot        bool `json:"leaveNullSlot"`
}

type DestroyWorldItemsPayload struct {
	ItemIDs []string `json:"itemIds"`
}

type DisassembleWorldItemsPayload struct {
	TargetItemIDAndQuantityPairs []ItemIDAndQuantity `json:"targetItemIdAndQuantityPairs"`
}

// ItemIDAndQuantity selects some of a stack of items.
type ItemIDAndQuantity struct {
	ItemID   string `json:"itemId"`
	Quantity int    `json:"quantity"`
}

type ExchangeBattlePassAdditionalData struct {
	IslandID           string         `json:"islandId,omitempty"`
	IslandTitle        string         `json:"islandTitle,omitempty"`
	ProductTag         string         `json:"productTag,omitempty"`
	StoreContext       string         `json:"storeContext,omitempty"`
	SourceContext      string         `json:"sourceContext,omitempty"`
	CheckoutProperties map[string]any `json:"checkoutProperties,omitempty"`
	Storefront         string         `json:"storefront,omitempty"`
	StoreID            string         `json:"storeId,omitempty"`
	GroupID            string         `json:"groupId,omitempty"`
}

type ExchangeGameCurrencyForBattlePassOfferPayload struct {
	OfferItemIDList []string                          `json:"offerItemIdList"`
	AdditionalData  *ExchangeBattlePassAdditionalData `json:"additionalData,omitempty"`
}

type FortRerollDailyQuestPayload struct {
	QuestID string `json:"questId"`
}

type GiftCatalogEntryPayload struct {
	OfferID            string   `json:"offerId"`
	Currency           string   `json:"currency"`
	CurrencySubType    string   `json:"currencySubType"`
	ExpectedTotalPrice int      `json:"expectedTotalPrice"`
	GameContext        string   `json:"gameContext"`
	ReceiverAccountIDs []string `json:"receiverAccountIds"`
	GiftWrapTemplateID string   `json:"giftWrapTemplateId"`
	PersonalMessage    string   `json:"personalMessage"`
}

type InitializeTheaterPayload struct {
	TheaterGUID string `json:"theaterGuid"`
}

type IssueFriendCodePayload struct {
	CodeTokenType string `json:"codeTokenType"`
}

type MarkCollectedItemsSeenPayload struct {
	Variants []MarkCollectedItemsSeenPayloadVariants `json:"variants"`
}

type MarkCollectedItemsSeenPayloadVariants struct {
	Category string `json:"category"`
	Variant  string `json:"variant"`
}

type MarkItemSeenPayload struct {
	ItemIDs []string `json:"itemIds"`
}

type MarkNewQuestNotificationSentPayload struct {
	ItemIDs []string `json:"itemIds"`
}

type ModifyQuickbarPayload struct {
	PrimaryQuickbarChoices  []string `json:"primaryQuickbarChoices"`
	SecondaryQuickbarChoice string   `json:"secondaryQuickbarChoice"`
}

type OpenCardPackPayload struct {
	CardPackItemID string `json:"cardPackItemId"`
	SelectionIndex int    `json:"selectionIdx"`
}

type OpenCardPackBatchPayload struct {
	CardPackItemIDs []string `json:"cardPackItemIds"`
}

type PromoteItemPayload struct {
	TargetItemID string `json:"targetItemId"`
}

type ItemShopFilterContext struct {
	ActiveFilters   []string `json:"activeFilters"`
	InactiveFilters []string `json:"inactiveFilters"`
}

type PurchaseAdditionalData struct {
	IslandID              string                 `json:"islandId,omitempty"`
	IslandTitle           string                 `json:"islandTitle,omitempty"`
	ProductTag            string                 `json:"productTag,omitempty"`
	StoreContext          string                 `json:"storeContext,omitempty"`
	SourceContext         string                 `json:"sourceContext,omitempty"`
	CheckoutProperties    map[string]any         `json:"checkoutProperties,omitempty"`
	ItemShopFilterContext *ItemShopFilterContext `json:"itemShopFilterContext,omitempty"`
	StoreFront            string                 `json:"storeFront,omitempty"`
	StoreID               string                 `json:"storeId,omitempty"`
	GroupID               string                 `json:"groupId,omitempty"`
}

type PurchaseCatalogEntryPayload struct {
	OfferID            string                  `json:"offerId"`
	PurchaseQuantity   int                     `json:"purchaseQuantity"`
	Currency           string                  `json:"currency"`
	CurrencySubType    string                  `json:"currencySubType"`
	ExpectedTotalPrice int                     `json:"expectedTotalPrice"`
	GameContext        string                  `json:"gameContext"`
	ClientRequestID    string                  `json:"client_request_id,omitempty"`
	AdditionalData     *PurchaseAdditionalData `json:"additionalData,omitempty"`
}

type PurchaseMultipleCatalogEntriesPayload struct {
	PurchaseInfoList []PurchaseCatalogEntryPayload `json:"purchaseInfoList"`
}

type PurchaseOrUpgradeHomebaseNodePayload struct {
	NodeID string `json:"nodeId"`
}

type PurchaseResearchStatUpgradePayload struct {
	StatID string `json:"statId"`
}

type RecycleItemPayload struct {
	TargetItemID string `json:"targetItemId"`
}

type RecycleItemBatchPayload struct {
	TargetItemIDs []string `json:"targetItemIds"`
}

type RedeemRealMoneyPurchasesPayload struct {
	AppStore              string                                `json:"appStore"`
	AuthTokens            []string                              `json:"authTokens"`
	ReceiptIDs            []string                              `json:"receiptIds"`
	RefreshType           RealMoneyPurchaseRefreshType          `json:"refreshType"`
	VerifierModeOverride  RealMoneyPurchaseVerifierModeOverride `json:"verifierModeOverride"`
	PurchaseCorrelationID string                                `json:"purchaseCorrelationId"`
}

type RefundItemPayload struct {
	TargetItemID string `json:"targetItemId"`
}

type RefundMtxPurchasePayload struct {
	PurchaseID  string `json:"purchaseId"`
	QuickReturn bool   `json:"quickReturn"`
	GameContext string `json:"gameContext"`
}

type RemoveGiftBoxPayload struct {
	GiftBoxItemIDs []string `json:"giftBoxItemIds"`
}

type RequestRestedStateIncreasePayload struct {
	TimeToCompensateFor    int `json:"timeToCompensateFor"`
	RestedXPGenAccumulated int `json:"restedXpGenAccumulated"`
}

type ResearchItemFromCollectionBookPayload struct {
	TemplateID string `json:"templateId"`
}

type RespecAlterationPayload struct {
	TargetItemID   string `json:"targetItemId"`
	AlterationSlot int    `json:"alterationSlot"`
	AlterationID   string `json:"alterationId"`
}

type SetActiveHeroLoadoutPayload struct {
	SelectedLoadout string `json:"selectedLoadout"`
}

type SetAffiliateNamePayload struct {
	AffiliateName string `json:"affiliateName"`
}

type SetCosmeticLockerBannerPayload struct {
	LockerItem              string `json:"lockerItem"`
	BannerIconTemplateName  string `json:"bannerIconTemplateName"`
	BannerColorTemplateName string `json:"bannerColorTemplateName"`
}

type SetCosmeticLockerNamePayload struct {
	LockerItem string `json:"lockerItem"`
	Name       string `json:"name"`
}

type SetCosmeticLockerSlotPayload struct {
	LockerItem                string                                      `json:"lockerItem"`
	Category                  string                                      `json:"category"`
	ItemToSlot                string                                      `json:"itemToSlot"`
	SlotIndex                 int                                         `json:"slotIndex"`
	VariantUpdates            []SetCosmeticLockerSlotPayloadVariantUpdate `json:"variantUpdates"`
	OptLockerUseCountOverride int                                         `json:"optLockerUseCountOverride"`
}

type SetCosmeticLockerSlotPayloadVariantUpdate struct {
	Channel string   `json:"channel"`
	Active  string   `json:"active"`
	Owned   []string `json:"owned"`
}

type SetCosmeticLockerSlotsPayload struct {
	LockerItem  string                                     `json:"lockerItem"`
	LoadoutData []SetCosmeticLockerSlotsPayloadLoadoutData `json:"loadoutData"`
}

type SetCosmeticLockerSlotsPayloadLoadoutData struct {
	Category       string                                      `json:"category"`
	ItemToSlot     string                                      `json:"itemToSlot"`
	SlotIndex      int                                         `json:"slotIndex"`
	VariantUpdates []SetCosmeticLockerSlotPayloadVariantUpdate `json:"variantUpdates"`
}

type SetForcedIntroPlayedPayload struct {
	ForcedIntroName string `json:"forcedIntroName"`
}

type SetHardcoreModifierPayload struct {
	Updates []SetHardcoreModifierPayloadUpdates `json:"updates"`
}

type SetHardcoreModifierPayloadUpdates struct {
	ModifierID string `json:"modifierId"`
	Enabled    bool   `json:"bEnabled"`
}

type SetHeroCosmeticVariantsPayload struct {
	HeroItem          string                                   `json:"heroItem"`
	OutfitVariants    []SetHeroCosmeticVariantsPayloadVariants `json:"outfitVariants"`
	BackblingVariants []SetHeroCosmeticVariantsPayloadVariants `json:"backblingVariants"`
}

type SetHeroCosmeticVariantsPayloadVariants struct {
	Channel string   `json:"channel"`
	Active  string   `json:"active"`
	Owned   []string `json:"owned"`
}

type SetHomebaseBannerPayload struct {
	HomebaseBannerIconID  string `json:"homebaseBannerIconId"`
	HomebaseBannerColorID string `json:"homebaseBannerColorId"`
}

type SetHomebaseNamePayload struct {
	HomebaseName string `json:"homebaseName"`
}

type SetItemArchivedStatusBatchPayload struct {
	ItemIDs  []string `json:"itemIds"`
	Archived bool     `json:"archived"`
}

type SetItemFavoriteStatusPayload struct {
	TargetItemID string `json:"targetItemId"`
	Favorite     bool   `json:"bFavorite"`
}

type SetItemFavoriteStatusBatchPayload struct {
	ItemIDs       []string `json:"itemIds"`
	ItemFavStatus []bool   `json:"itemFavStatus"`
}

type SetMtxPlatformPayload struct {
	NewPlatform string `json:"newPlatform"`
}

type SetPinnedQuestsPayload struct {
	PinnedQuestIDs []string `json:"pinnedQuestIds"`
}

type SetRandomCosmeticLoadoutFlagPayload struct {
	Random bool `json:"random"`
}

type SetReceiveGiftsEnabledPayload struct {
	ReceiveGifts bool `json:"bReceiveGifts"`
}

type SetRewardGraphConfigPayload struct {
	State         []string `json:"state"`
	RewardGraphID string   `json:"rewardGraphId"`
}

type StartExpeditionPayload struct {
	ExpeditionID string   `json:"expeditionId"`
	SquadID      string   `json:"squadId"`
	ItemIDs      []string `json:"itemIds"`
	SlotIndices  []int    `json:"slotIndices"`
}

type StorageTransferPayload struct {
	TransferOperations []StorageTransferPayloadTransferOperations `json:"transferOperations"`
}

type StorageTransferPayloadTransferOperations struct {
	ItemID        string `json:"itemId"`
	Quantity      int    `json:"quantity"`
	ToStorage     bool   `json:"toStorage"`
	NewItemIDHint string `json:"newItemIdHint"`
}

type ToggleQuestActiveStatePayload struct {
	QuestIDs []string `json:"questIds"`
}

type UnassignAllSquadsPayload struct {
	SquadIDs []SquadAttribute `json:"squadIds"`
}

type UnlockRewardNodePayload struct {
	NodeID        string `json:"nodeId"`
	RewardGraphID string `json:"rewardGraphId"`
	RewardCFG     string `json:"rewardCfg"`
}

type UnslotItemFromCollectionBookPayload struct {
	TemplateID string `json:"templateId"`
	ItemID     string `json:"itemId"`
	Specific   string `json:"specific"`
}

type UpdateQuestClientObjectivesPayload struct {
	Advance []UpdateQuestClientObjectivesPayloadAdvance `json:"advance"`
}

type UpdateQuestClientObjectivesPayloadAdvance struct {
	StatName        string `json:"statName"`
	Count           int    `json:"count"`
	TimestampOffset int    `json:"timestampOffset"`
}

type UpgradeAlterationPayload struct {
	TargetItemID   string `json:"targetItemId"`
	AlterationSlot uint8  `json:"alterationSlot"`
}

type UpgradeItemPayload struct {
	TargetItemID string `json:"targetItemId"`
}

type UpgradeItemBulkPayload struct {
	TargetItemID                string `json:"targetItemId"`
	DesiredLevel                int    `json:"desiredLevel"`
	DesiredTier                 string `json:"desiredTier"`
	ConversionRecipeIndexChoice int    `json:"conversionRecipeIndexChoice"`
}

type UpgradeItemRarityPayload struct {
	TargetItemID string `json:"targetItemId"`
}

type UpgradeSlottedItemPayload struct {
	TargetItemID string `json:"targetItemId"`
	DesiredLevel int    `json:"desiredLevel"`
}

type VerifyRealMoneyPurchasePayload struct {
	AppStore              string `json:"appStore"`
	AppStoreID            string `json:"appStoreId"`
	ReceiptID             string `json:"receiptId"`
	ReceiptInfo           string `json:"receiptInfo"`
	PurchaseCorrelationID string `json:"purchaseCorrelationId"`
}

type ActivateDelilahShopTokenPayload struct {
	TokenTemplateID string `json:"tokenTemplateId"`
}

type AssignDefenderToLoadoutPayload struct {
	DefenderID string `json:"defenderId"`
	LoadoutID  string `json:"loadoutId"`
	SlotName   string `json:"slotName"` // DefenderSlot1 to DefenderSlot3
}

type AssignWeaponToDefenderPayload struct {
	WeaponSchematicID string `json:"weaponSchematicId"`
	DefenderID        string `json:"defenderId"`
}

type AthenaTrackQuestsPayload struct {
	TrackedQuestTemplateIDs []string `json:"trackedQuestTemplateIds"`
}

type ConvertLegacyAlterationsPayload struct {
	TargetItemID string `json:"targetItemId"`
}

// LoadoutType is a section of the modular locker.
type LoadoutType string

const (
	LoadoutTypeCharacter   LoadoutType = "CosmeticLoadout:LoadoutSchema_Character"
	LoadoutTypeEmotes      LoadoutType = "CosmeticLoadout:LoadoutSchema_Emotes"
	LoadoutTypeWraps       LoadoutType = "CosmeticLoadout:LoadoutSchema_Wraps"
	LoadoutTypeLobby       LoadoutType = "CosmeticLoadout:LoadoutSchema_Platform"
	LoadoutTypeInstruments LoadoutType = "CosmeticLoadout:LoadoutSchema_Sparks"
	LoadoutTypeJamTracks   LoadoutType = "CosmeticLoadout:LoadoutSchema_Jam"
	LoadoutTypeVehicle     LoadoutType = "CosmeticLoadout:LoadoutSchema_Vehicle"
)

// ModularCosmeticLoadoutPresetPayload is the payload of both
// DeleteModularCosmeticLoadout and EquipModularCosmeticLoadoutPreset.
type ModularCosmeticLoadoutPresetPayload struct {
	LoadoutType LoadoutType `json:"loadoutType"`
	PresetID    int         `json:"presetId"`
}

// LoadoutCustomization is a style of an equipped cosmetic.
type LoadoutCustomization struct {
	ChannelTag string `json:"channel_tag"`
	VariantTag string `json:"variant_tag"`
}

// LoadoutSlot is a slot of a preset. It is empty if EquippedItem is.
type LoadoutSlot struct {
	SlotTemplate      string                 `json:"slot_template"`
	EquippedItem      string                 `json:"equipped_item,omitempty"`
	CustomizationInfo []LoadoutCustomization `json:"customization_info,omitempty"`
}

// LoadoutData is the content of a preset.
type LoadoutData struct {
	Slots       []LoadoutSlot `json:"slots"`
	DisplayName string        `json:"display_name,omitempty"`
}

type PutModularCosmeticLoadoutPayload struct {
	LoadoutType LoadoutType
	PresetID    int
	LoadoutData LoadoutData
}

// encodedLoadoutPayload is how a [PutModularCosmeticLoadoutPayload] is sent: its
// LoadoutData is a string that contains JSON.
type encodedLoadoutPayload struct {
	LoadoutType LoadoutType `json:"loadoutType"`
	PresetID    int         `json:"presetId"`
	LoadoutData string      `json:"loadoutData"`
}

// MarshalJSON implements [json.Marshaler].
func (p PutModularCosmeticLoadoutPayload) MarshalJSON() ([]byte, error) {
	loadoutData := p.LoadoutData
	if loadoutData.Slots == nil {
		loadoutData.Slots = []LoadoutSlot{}
	}
	data, err := json.Marshal(loadoutData)
	if err != nil {
		return nil, err
	}
	return json.Marshal(encodedLoadoutPayload{p.LoadoutType, p.PresetID, string(data)})
}

// UnmarshalJSON implements [json.Unmarshaler].
func (p *PutModularCosmeticLoadoutPayload) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var encoded encodedLoadoutPayload
	if err := json.Unmarshal(data, &encoded); err != nil {
		return err
	}
	decoded := PutModularCosmeticLoadoutPayload{LoadoutType: encoded.LoadoutType, PresetID: encoded.PresetID}
	if encoded.LoadoutData != "" {
		if err := json.Unmarshal([]byte(encoded.LoadoutData), &decoded.LoadoutData); err != nil {
			return fmt.Errorf("decode loadoutData: %w", err)
		}
	}
	*p = decoded
	return nil
}

type ExchangeGameCurrencyForSeasonPassOfferPayload struct {
	OfferItemIDList      []string       `json:"offerItemIdList"`
	SeasonPassTemplateID string         `json:"seasonPassTemplateId"`
	AdditionalData       map[string]any `json:"additionalData,omitempty"`
}

type ExecuteTerminalCommandPayload struct {
	Command string `json:"command"`
}

type RedeemResearchTokenPayload struct {
	Index int `json:"index"`
}

type SetActiveArchetypePayload struct {
	ArchetypeGroup string `json:"archetypeGroup"` // such as CosmeticArchetype:LoadoutArchetype_Vehicles
	Archetype      string `json:"archetype"`      // such as Vehicle.Archetype.SUV
}

type SetFactionChoicePayload struct {
	FactionTokenTemplateID string `json:"factionTokenTemplateId"`
}

type SetGameplayStatsPayload struct {
	GameplayStats []NamedStat `json:"gameplayStats"`
}

type SetLoadoutShuffleEnabledPayload struct {
	LoadoutType LoadoutType `json:"loadoutType"`
	Enabled     bool        `json:"bEnabled"`
}

type SetPartyAssistQuestPayload struct {
	QuestID string `json:"questToPinAsPartyAssist"` // empty to unset
}

type SetSeasonPassAutoClaimPayload struct {
	SeasonIDs []string `json:"seasonIds"` // br, figment, musicpass or juno
	Enabled   bool     `json:"bEnabled"`
}
