package fortnite

import (
	"fmt"
	"strings"
	"time"

	"github.com/8h9x/fortgo/mcp"
)

// Types of commonly used items, for use with [mcp.Profile.ItemsOfType]. Items
// that have a struct below list it.
const (
	ItemTypeCurrency        = "Currency"            // CurrencyAttributes
	ItemTypeQuest           = "Quest"               // QuestAttributes
	ItemTypeHero            = "Hero"                // HeroAttributes
	ItemTypeWorker          = "Worker"              // WorkerAttributes
	ItemTypeSchematic       = "Schematic"           // SchematicAttributes
	ItemTypeHeroLoadout     = "CampaignHeroLoadout" // HeroLoadoutAttributes
	ItemTypeAccountResource = "AccountResource"
	ItemTypeCardPack        = "CardPack"
	ItemTypeGiftBox         = "GiftBox"
	ItemTypeAthenaCharacter = "AthenaCharacter" // CosmeticAttributes
	ItemTypeAthenaBackpack  = "AthenaBackpack"  // CosmeticAttributes
	ItemTypeAthenaPickaxe   = "AthenaPickaxe"   // CosmeticAttributes
	ItemTypeAthenaGlider    = "AthenaGlider"    // CosmeticAttributes
	ItemTypeAthenaDance     = "AthenaDance"     // CosmeticAttributes
	ItemTypeAthenaItemWrap  = "AthenaItemWrap"  // CosmeticAttributes
	ItemTypeAthenaMusicPack = "AthenaMusicPack" // CosmeticAttributes
)

// CommonAttributes are shared by most items.
type CommonAttributes struct {
	ItemSeen bool `json:"item_seen"`
	Favorite bool `json:"favorite"`
}

// CurrencyAttributes are the attributes of V-Bucks. Platform determines where
// they can be spent, the amount is the quantity of the item.
type CurrencyAttributes struct {
	Platform string `json:"platform"`
}

// CosmeticVariant is a style of a cosmetic.
type CosmeticVariant struct {
	Channel string   `json:"channel"`
	Active  string   `json:"active"`
	Owned   []string `json:"owned,omitempty"`
}

// CosmeticAttributes are the attributes of Battle Royale cosmetics.
type CosmeticAttributes struct {
	CommonAttributes
	Variants []CosmeticVariant `json:"variants"`
}

// QuestAttributes are the attributes of quests, except for the progress of
// each objective.
type QuestAttributes struct {
	CommonAttributes
	State                string     `json:"quest_state"` // such as Active or Claimed
	Level                int        `json:"level"`
	XP                   int        `json:"xp"`
	CreationTime         *time.Time `json:"creation_time,omitempty"`
	LastStateChangeTime  *time.Time `json:"last_state_change_time,omitempty"`
	ChallengeBundleID    string     `json:"challenge_bundle_id"`
	SentNewNotification  bool       `json:"sent_new_notification"`
	ChallengeLinkedQuest string     `json:"challenge_linked_quest_given"`
}

const questObjectivePrefix = "completion_"

// QuestObjectives returns the progress of each objective of a quest. They are
// separate attributes whose names depend on the quest.
func QuestObjectives(attributes mcp.Attributes) (map[string]int, error) {
	objectives := make(map[string]int)
	for name := range attributes {
		objective, ok := strings.CutPrefix(name, questObjectivePrefix)
		if !ok {
			continue
		}
		progress, err := attributes.Get[int](name)
		if err != nil {
			return nil, fmt.Errorf("quest objective: %w", err)
		}
		objectives[objective] = progress
	}
	return objectives, nil
}

// SetQuestObjectives sets the progress of each objective of a quest. It is the
// counterpart of [QuestObjectives]. Objectives that are not listed are kept.
// Like any map, attributes must not be nil.
func SetQuestObjectives(attributes mcp.Attributes, objectives map[string]int) error {
	for objective, progress := range objectives {
		if err := attributes.Set(questObjectivePrefix+objective, progress); err != nil {
			return err
		}
	}
	return nil
}

// HeroAttributes are the attributes of Save the World heroes.
type HeroAttributes struct {
	CommonAttributes
	Level             int               `json:"level"`
	XP                int               `json:"xp"`
	MaxLevelBonus     int               `json:"max_level_bonus"`
	HeroName          string            `json:"hero_name"`
	Portrait          string            `json:"portrait"`
	SquadID           string            `json:"squad_id"`
	SquadSlotIndex    int               `json:"squad_slot_idx"`
	OutfitVariants    []CosmeticVariant `json:"outfitvariants"`
	BackblingVariants []CosmeticVariant `json:"backblingvariants"`
	Refundable        bool              `json:"refundable"`
}

// WorkerAttributes are the attributes of Save the World survivors.
type WorkerAttributes struct {
	CommonAttributes
	Level          int    `json:"level"`
	XP             int    `json:"xp"`
	MaxLevelBonus  int    `json:"max_level_bonus"`
	Personality    string `json:"personality"`
	SetBonus       string `json:"set_bonus"`
	ManagerSynergy string `json:"managerSynergy"` // only lead survivors
	Portrait       string `json:"portrait"`
	SquadID        string `json:"squad_id"`
	SquadSlotIndex int    `json:"squad_slot_idx"`
}

// SchematicAttributes are the attributes of Save the World schematics.
type SchematicAttributes struct {
	CommonAttributes
	Level                  int      `json:"level"`
	XP                     int      `json:"xp"`
	MaxLevelBonus          int      `json:"max_level_bonus"`
	Alterations            []string `json:"alterations"`
	AlterationBaseRarities []string `json:"alteration_base_rarities"`
	Refundable             bool     `json:"refundable"`
}

// HeroLoadoutAttributes are the attributes of Save the World hero loadouts.
type HeroLoadoutAttributes struct {
	Name     string `json:"loadout_name"`
	Index    int    `json:"loadout_index"`
	TeamPerk string `json:"team_perk"`
	// CrewMembers maps slots, such as "commanderslot", to item IDs.
	CrewMembers map[string]string   `json:"crew_members"`
	Gadgets     []HeroLoadoutGadget `json:"gadgets"`
}

// HeroLoadoutGadget is a gadget that is equipped in a hero loadout.
type HeroLoadoutGadget struct {
	Gadget    string `json:"gadget"`
	SlotIndex int    `json:"slot_index"`
}
