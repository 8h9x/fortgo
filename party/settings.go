package party

import "strconv"

const (
	metaSelectedIsland = "Default:SelectedIsland_j"
	metaRegionID       = "Default:RegionId_s"
	metaCustomMatchKey = "Default:CustomMatchKey_s"
	metaSquadFill      = "Default:AthenaSquadFill_b"
)

// SetPlaylist changes what a party plays: a playlist, such as
// "playlist_defaultduo", or the code of an island, such as "1111-1111-1111".
// A version of -1 is the latest one.
func (m Meta) SetPlaylist(mnemonic string, version int) error {
	return m.setFields(metaSelectedIsland, map[string]any{
		"linkId": map[string]any{"mnemonic": mnemonic, "version": version},
	})
}

// SetRegion changes the matchmaking region of a party, such as "EU".
func (m Meta) SetRegion(regionID string) {
	m[metaRegionID] = regionID
}

// SetCustomMatchKey changes the key of private matches. An empty key plays
// public matches.
func (m Meta) SetCustomMatchKey(key string) {
	m[metaCustomMatchKey] = key
}

// SetSquadFill changes whether a party is filled up with other players.
func (m Meta) SetSquadFill(fill bool) {
	m[metaSquadFill] = strconv.FormatBool(fill)
}
