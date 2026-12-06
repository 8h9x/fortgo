package fortnite

type EFortCollectedState string

const (
	EFortCollectedStateUnknown        EFortCollectedState = "Unknown"
	EFortCollectedStateNew            EFortCollectedState = "New"
	EFortCollectedStateKnown          EFortCollectedState = "Known"
	EFortCollectedStateNewlyCollected EFortCollectedState = "NewlyCollected"
	EFortCollectedStateCollected      EFortCollectedState = "Collected"
	EFortCollectedStateNewBest        EFortCollectedState = "NewBest"
	EFortCollectedStateNewRecord      EFortCollectedState = "NewRecord"
	EFortCollectedStateNewLocation    EFortCollectedState = "NewLocation"
	EFortCollectedStateNewlyCompleted EFortCollectedState = "NewlyCompleted"
	EFortCollectedStateComplete       EFortCollectedState = "Complete"
)

type SquadAttribute string

const (
	SquadAttributeMedicineEMTSquad            SquadAttribute = "Squad_Attribute_Medicine_EMTSquad"
	SquadAttributeArmsFireTeamAlpha           SquadAttribute = "Squad_Attribute_Arms_FireTeamAlpha"
	SquadAttributeScavengingGadgeteers        SquadAttribute = "Squad_Attribute_Scavenging_Gadgeteers"
	SquadAttributeSynthesisCorpsOfEngineering SquadAttribute = "Squad_Attribute_Synthesis_CorpsofEngineering"
	SquadAttributeMedicineTrainingTeam        SquadAttribute = "Squad_Attribute_Medicine_TrainingTeam"
	SquadAttributeArmsCloseAssaultSquad       SquadAttribute = "Squad_Attribute_Arms_CloseAssaultSquad"
	SquadAttributeScavengingScoutingParty     SquadAttribute = "Squad_Attribute_Scavenging_ScoutingParty"
	SquadAttributeSynthesisTheThinkTank       SquadAttribute = "Squad_Attribute_Synthesis_TheThinkTank"
)

type ESocialImportPanelPlatform string

const (
	ESocialImportPanelPlatformFacebook    ESocialImportPanelPlatform = "Facebook"
	ESocialImportPanelPlatformVK          ESocialImportPanelPlatform = "VK"
	ESocialImportPanelPlatformSteam       ESocialImportPanelPlatform = "Steam"
	ESocialImportPanelPlatformXbox        ESocialImportPanelPlatform = "Xbox"
	ESocialImportPanelPlatformPlaystation ESocialImportPanelPlatform = "Playstation"
	ESocialImportPanelPlatformSwitch      ESocialImportPanelPlatform = "Switch"
)

type RealMoneyPurchaseRefreshType string

const (
	RealMoneyPurchaseRefreshTypeDefault           RealMoneyPurchaseRefreshType = "Default"
	RealMoneyPurchaseRefreshTypeForceAll          RealMoneyPurchaseRefreshType = "ForceAll"
	RealMoneyPurchaseRefreshTypeForceCurrent      RealMoneyPurchaseRefreshType = "ForceCurrent"
	RealMoneyPurchaseRefreshTypeUpdateOfflineAuth RealMoneyPurchaseRefreshType = "UpdateOfflineAuth"
)

type RealMoneyPurchaseVerifierModeOverride string

const (
	RealMoneyPurchaseVerifierModeOverrideDefaultToConfig              RealMoneyPurchaseVerifierModeOverride = "DefaultToConfig"
	RealMoneyPurchaseVerifierModeOverrideDefaultToIapVersion          RealMoneyPurchaseVerifierModeOverride = "DefaultToIapVersion"
	RealMoneyPurchaseVerifierModeOverrideOccurrenceOnly               RealMoneyPurchaseVerifierModeOverride = "OccurrenceOnly"
	RealMoneyPurchaseVerifierModeOverrideOccurrenceOnlyRemoveReceipts RealMoneyPurchaseVerifierModeOverride = "OccurrenceOnlyRemoveReceipts"
	RealMoneyPurchaseVerifierModeOverrideOccurrencePrimary            RealMoneyPurchaseVerifierModeOverride = "OccurrencePrimary"
	RealMoneyPurchaseVerifierModeOverrideReceiptOnly                  RealMoneyPurchaseVerifierModeOverride = "ReceiptOnly"
	RealMoneyPurchaseVerifierModeOverrideReceiptPrimary               RealMoneyPurchaseVerifierModeOverride = "ReceiptPrimary"
)
