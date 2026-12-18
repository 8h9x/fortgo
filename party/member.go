package party

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"
)

const (
	metaLoadout         = "Default:MpLoadout1_j"
	metaLoadoutMeta     = "Default:LoadoutMeta_j"
	metaBattlePassInfo  = "Default:BattlePassInfo_j"
	metaFrontendEmote   = "Default:FrontendEmote_j"
	metaMatchmakingInfo = "Default:MatchmakingInfo_j"
	metaPackedState     = "Default:PackedState_j"
	metaPlayersLeft     = "Default:NumAthenaPlayersLeft_U"
	metaMatchStartedAt  = "Default:UtcTimeStartedMatchAthena_s"
	metaMapMarker       = "Default:FrontEndMapMarker_j"

	slotOutfit      = "ac"
	slotBackpack    = "ab"
	slotPickaxe     = "ap"
	slotShoes       = "as"
	slotBannerIcon  = "li"
	slotBannerColor = "lc"

	emotePath = "/BRCosmetics/Athena/Items/Cosmetics/Dances/"
	emojiPath = emotePath + "Emoji/"
	noEmote   = "None"
)

type loadoutSlot struct {
	ID       string   `json:"i"`
	Variants []string `json:"v"`
}

func newSlot(id string, variants []int) *loadoutSlot {
	slot := &loadoutSlot{ID: id, Variants: make([]string, len(variants))}
	for i, variant := range variants {
		slot.Variants[i] = strconv.Itoa(variant)
	}
	return slot
}

// optionalSlot is like newSlot, but an empty ID removes the slot.
func optionalSlot(id string, variants []int) *loadoutSlot {
	if id == "" {
		return nil
	}
	return newSlot(id, variants)
}

// SetOutfit changes the outfit of a member. id is the part of its template ID
// behind the colon, such as "CID_028_Athena_Commando_F". variants are the
// indexes of the selected styles, one for each channel of the outfit.
func (m Meta) SetOutfit(id string, variants ...int) error {
	// The scratchpad belongs to the previous outfit. Its reset is encoded first
	// so that errors leave m unchanged.
	var loadoutMeta []byte
	if _, ok := m[metaLoadoutMeta]; ok {
		fields, err := m.fields(metaLoadoutMeta)
		if err != nil {
			return err
		}
		fields["scratchpad"] = json.RawMessage("[]")
		if loadoutMeta, err = json.Marshal(map[string]any{fieldsName(metaLoadoutMeta): fields}); err != nil {
			return fmt.Errorf("party: encode meta %q: %w", metaLoadoutMeta, err)
		}
	}
	if err := m.setLoadout(map[string]*loadoutSlot{slotOutfit: newSlot(id, variants)}); err != nil {
		return err
	}
	if loadoutMeta != nil {
		m[metaLoadoutMeta] = string(loadoutMeta)
	}
	return nil
}

// SetBackpack changes the back bling of a member, which includes pets, like
// [Meta.SetOutfit]. An empty ID removes it.
func (m Meta) SetBackpack(id string, variants ...int) error {
	return m.setLoadout(map[string]*loadoutSlot{slotBackpack: optionalSlot(id, variants)})
}

// SetPickaxe changes the harvesting tool of a member, like [Meta.SetOutfit].
func (m Meta) SetPickaxe(id string, variants ...int) error {
	return m.setLoadout(map[string]*loadoutSlot{slotPickaxe: newSlot(id, variants)})
}

// SetShoes changes the kicks of a member. An empty ID removes them.
func (m Meta) SetShoes(id string) error {
	return m.setLoadout(map[string]*loadoutSlot{slotShoes: optionalSlot(id, nil)})
}

// SetBanner changes the banner of a member, such as "BRSeason01" in the color
// "DefaultColor1".
func (m Meta) SetBanner(iconID, colorID string) error {
	return m.setLoadout(map[string]*loadoutSlot{
		slotBannerIcon:  newSlot(iconID, nil),
		slotBannerColor: newSlot(colorID, nil),
	})
}

// setLoadout replaces slots of the loadout and keeps the others. A nil slot is
// removed. m is only changed if there is no error.
func (m Meta) setLoadout(update map[string]*loadoutSlot) error {
	loadout, err := m.fields(metaLoadout)
	if err != nil {
		return err
	}
	var slots map[string]json.RawMessage
	if raw, ok := loadout["s"]; ok {
		if err := json.Unmarshal(raw, &slots); err != nil {
			return fmt.Errorf("party: decode meta %q: %w", metaLoadout, err)
		}
	}
	if slots == nil { // missing or null
		slots = map[string]json.RawMessage{}
	}
	for name, slot := range update {
		if slot == nil {
			delete(slots, name)
			continue
		}
		if slots[name], err = json.Marshal(slot); err != nil {
			return fmt.Errorf("party: encode meta %q: %w", metaLoadout, err)
		}
	}
	if loadout["s"], err = json.Marshal(slots); err != nil {
		return fmt.Errorf("party: encode meta %q: %w", metaLoadout, err)
	}
	return m.SetJSON(metaLoadout, map[string]any{fieldsName(metaLoadout): loadout})
}

// SetEmote makes a member perform an emote. id is the part of its template ID
// behind the colon, such as "EID_Floss", or the path of an asset for emotes that
// are not next to the others in the game files. An empty ID ends the emote.
func (m Meta) SetEmote(id string) error {
	if _, ok := m[metaFrontendEmote]; !ok && id == "" {
		return nil
	}
	asset, section := noEmote, -1
	switch {
	case strings.HasPrefix(id, "/"):
		asset, section = id, -2
	case id != "":
		asset, section = emotePath+id+"."+id, -2
	}
	return m.setFields(metaFrontendEmote, map[string]any{"pickable": asset, "emoteSection": section})
}

// SetEmoji makes a member show an emoticon, such as "Emoji_GG". An empty ID
// ends it, like [Meta.SetEmote].
func (m Meta) SetEmoji(id string) error {
	if id == "" {
		return m.SetEmote("")
	}
	return m.SetEmote(emojiPath + id + "." + id)
}

// SetReady changes whether a member is ready to play.
func (m Meta) SetReady(ready bool) error {
	status, inputType, id := "NotReady", "Count", ""
	if ready {
		status, inputType = "Ready", "Touch"
		id = strings.ToUpper(strings.ReplaceAll(uuid.New().String(), "-", ""))
	}
	return m.setFields(metaMatchmakingInfo, map[string]any{
		"readyStatus":     status,
		"readyInputType":  inputType,
		"readyStatusMMId": id,
	})
}

// SetSittingOut changes whether a member sits out of matches. Either way they
// are not ready afterwards.
func (m Meta) SetSittingOut(sittingOut bool) error {
	status := "NotReady"
	if sittingOut {
		status = "SittingOut"
	}
	return m.setFields(metaMatchmakingInfo, map[string]any{
		"readyStatus":     status,
		"readyInputType":  "Count",
		"readyStatusMMId": "",
	})
}

// SetLevel changes the level that is displayed for a member.
func (m Meta) SetLevel(level int) error {
	return m.setFields(metaBattlePassInfo, map[string]any{"passLevel": level})
}

// SetBattlePass changes whether a member owns the battle pass, and its level.
func (m Meta) SetBattlePass(purchased bool, level int) error {
	return m.setFields(metaBattlePassInfo, map[string]any{"bHasPurchasedPass": purchased, "passLevel": level})
}

// SetInMatch makes a member appear to be in a Battle Royale match with
// playersLeft remaining players, which the game displays as at most 255.
func (m Meta) SetInMatch(playersLeft int, startedAt time.Time) error {
	if err := m.setFields(metaPackedState, map[string]any{"location": "InGame", "gameMode": "InBattleRoyale"}); err != nil {
		return err
	}
	m[metaPlayersLeft] = strconv.Itoa(playersLeft)
	m[metaMatchStartedAt] = startedAt.UTC().Format("2006-01-02T15:04:05.000Z")
	return nil
}

// SetInLobby undoes [Meta.SetInMatch].
func (m Meta) SetInLobby() error {
	return m.setFields(metaPackedState, map[string]any{"location": "PreLobby", "gameMode": "None"})
}

// SetMapMarker places the marker of a member on the map of the pre-game lobby.
// The coordinates are those the game stores, with 0, 0 at the center.
func (m Meta) SetMapMarker(x, y float64) error {
	return m.setFields(metaMapMarker, map[string]any{
		"bIsSet":         true,
		"markerLocation": map[string]float64{"x": x, "y": y},
	})
}

// ClearMapMarker removes the marker placed by [Meta.SetMapMarker].
func (m Meta) ClearMapMarker() error {
	return m.setFields(metaMapMarker, map[string]any{"bIsSet": false})
}

type cosmeticStat struct {
	Name  string `json:"statName"`
	Value int    `json:"statValue"`
}

// SetCosmeticStats changes the stats some cosmetics display: the crowns shown
// by the "EID_Coronet" emote and the ranked progression.
func (m Meta) SetCosmeticStats(crowns, rankedProgression int) error {
	fields, err := m.fields(metaLoadoutMeta)
	if err != nil {
		return err
	}
	var stats []cosmeticStat
	if raw, ok := fields["stats"]; ok {
		if err := json.Unmarshal(raw, &stats); err != nil {
			return fmt.Errorf("party: decode meta %q: %w", metaLoadoutMeta, err)
		}
	}
	set := func(name string, value int) {
		if i := slices.IndexFunc(stats, func(s cosmeticStat) bool { return s.Name == name }); i >= 0 {
			stats[i].Value = value
		} else {
			stats = append(stats, cosmeticStat{name, value})
		}
	}
	hasCrown := 0
	if crowns > 0 {
		hasCrown = 1
	}
	set("HabaneroProgression", rankedProgression)
	set("TotalRoyalRoyales", crowns)
	set("TotalVictoryCrowns", crowns)
	set("HasCrown", hasCrown)
	return m.setFields(metaLoadoutMeta, map[string]any{"stats": stats})
}

// fieldsName returns the name of the only field of a JSON value, which contains
// all others: that of "Default:LobbyState_j" is "LobbyState".
func fieldsName(key string) string {
	return strings.TrimSuffix(strings.TrimPrefix(key, "Default:"), "_j")
}

// fields returns the fields of a JSON value. There are none if it does not exist.
func (m Meta) fields(key string) (map[string]json.RawMessage, error) {
	var value map[string]map[string]json.RawMessage
	if _, ok := m[key]; ok {
		if err := m.Decode(key, &value); err != nil {
			return nil, err
		}
	}
	fields := value[fieldsName(key)]
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	return fields, nil
}

// setFields changes some fields of a JSON value and keeps the others.
func (m Meta) setFields(key string, update map[string]any) error {
	fields, err := m.fields(key)
	if err != nil {
		return err
	}
	for name, v := range update {
		if fields[name], err = json.Marshal(v); err != nil {
			return fmt.Errorf("party: encode meta %q: %w", key, err)
		}
	}
	return m.SetJSON(key, map[string]any{fieldsName(key): fields})
}
