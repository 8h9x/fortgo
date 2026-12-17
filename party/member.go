package party

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"uuid"
)

const (
	metaLoadout         = "Default:MpLoadout1_j"
	metaLoadoutMeta     = "Default:LoadoutMeta_j"
	metaBattlePassInfo  = "Default:BattlePassInfo_j"
	metaFrontendEmote   = "Default:FrontendEmote_j"
	metaMatchmakingInfo = "Default:MatchmakingInfo_j"

	slotOutfit = "ac"

	emotePath = "/BRCosmetics/Athena/Items/Cosmetics/Dances/"
	noEmote   = "None"
)

type loadoutSlot struct {
	ID       string   `json:"i"`
	Variants []string `json:"v"`
}

// SetOutfit changes the outfit of a member. id is the part of its template ID
// behind the colon, such as "CID_028_Athena_Commando_F". variants are the
// indexes of the selected styles, one for each channel of the outfit.
func (m Meta) SetOutfit(id string, variants ...int) error {
	slot := loadoutSlot{ID: id, Variants: make([]string, len(variants))}
	for i, variant := range variants {
		slot.Variants[i] = strconv.Itoa(variant)
	}

	loadout, err := m.fields(metaLoadout)
	if err != nil {
		return err
	}
	slots := map[string]json.RawMessage{}
	if raw, ok := loadout["s"]; ok {
		if err := json.Unmarshal(raw, &slots); err != nil {
			return fmt.Errorf("party: decode meta %q: %w", metaLoadout, err)
		}
	}
	if slots == nil { // was null
		slots = map[string]json.RawMessage{}
	}
	if slots[slotOutfit], err = json.Marshal(slot); err != nil {
		return err
	}
	if loadout["s"], err = json.Marshal(slots); err != nil {
		return fmt.Errorf("party: encode meta %q: %w", metaLoadout, err)
	}
	loadoutValue, err := json.Marshal(map[string]any{fieldsName(metaLoadout): loadout})
	if err != nil {
		return fmt.Errorf("party: encode meta %q: %w", metaLoadout, err)
	}

	// Prepare any metaLoadoutMeta update before mutating m so errors leave m unchanged.
	var loadoutMetaValue []byte
	if _, ok := m[metaLoadoutMeta]; ok {
		metaFields, err := m.fields(metaLoadoutMeta)
		if err != nil {
			return err
		}
		metaFields["scratchpad"] = json.RawMessage("[]")
		if loadoutMetaValue, err = json.Marshal(map[string]any{fieldsName(metaLoadoutMeta): metaFields}); err != nil {
			return fmt.Errorf("party: encode meta %q: %w", metaLoadoutMeta, err)
		}
	}

	m[metaLoadout] = string(loadoutValue)
	if loadoutMetaValue != nil {
		// This belongs to the previous outfit.
		m[metaLoadoutMeta] = string(loadoutMetaValue)
	}
	return nil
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

// SetLevel changes the level that is displayed for a member.
func (m Meta) SetLevel(level int) error {
	return m.setFields(metaBattlePassInfo, map[string]any{"passLevel": level})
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
