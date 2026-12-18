package party

import (
	"maps"
	"testing"
	"time"
)

func TestLobbyAndBuildIDs(t *testing.T) {
	lobbyID := LobbyID("party1", "35235494")
	if lobbyID != "party1-35235494-default" {
		t.Fatalf("LobbyID = %q", lobbyID)
	}
	if got := EOSPartyID(lobbyID); got != "party1" {
		t.Errorf("EOSPartyID = %q", got)
	}
	if got := EOSPartyID("party1"); got != "party1" {
		t.Errorf("EOSPartyID(bare) = %q", got)
	}

	tests := map[string]string{
		"party1-35235494-default": "1:3:35235494",
		"party1":                  "",
		"-35235494-default":       "",
		"party1-35235494":         "",
		"party1-35235494-":        "",
		"party1--default":         "",
	}
	for input, want := range tests {
		if got := BuildID(input); got != want {
			t.Errorf("BuildID(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPrivacySettings(t *testing.T) {
	tests := []struct {
		privacy     Privacy
		joinability Joinability
		accepting   string
		wantErr     bool
	}{
		{PrivacyPublic, JoinabilityOpen, "true", false},
		{PrivacyFriendsOnly, JoinabilityOpen, "true", false},
		{PrivacyPrivate, JoinabilityInviteAndFormer, "false", false},
		{Privacy("Invalid"), "", "", true},
	}
	for _, tt := range tests {
		cfg, meta, err := tt.privacy.Settings()
		if (err != nil) != tt.wantErr {
			t.Fatalf("Privacy(%q).Settings() err = %v", tt.privacy, err)
		}
		if tt.wantErr {
			continue
		}
		if cfg.Joinability != tt.joinability || meta.Update[metaAcceptingMembers] != tt.accepting {
			t.Errorf("Privacy(%q): joinability=%q accepting=%q", tt.privacy, cfg.Joinability, meta.Update[metaAcceptingMembers])
		}
	}
}

func TestMetaHelpers(t *testing.T) {
	m := Meta{}
	if err := m.SetJSON("key_j", map[string]int{"a": 1}); err != nil {
		t.Fatal(err)
	}
	var out map[string]int
	if err := m.Decode("key_j", &out); err != nil || out["a"] != 1 {
		t.Errorf("Decode = %v, %v", out, err)
	}
	if err := m.Decode("missing_j", &out); err == nil {
		t.Error("expected error for missing key")
	}
	if err := m.SetSquadAssignments([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if m[MetaSquadInformation] == "" {
		t.Error("missing squad information")
	}

	// SetOutfit must not partially mutate m if metaLoadoutMeta is malformed.
	bad := Meta{
		metaLoadout:     `{"MpLoadout1":{"s":{"ac":{"i":"Old","v":[]}}}}`,
		metaLoadoutMeta: `{bad json`,
	}
	if err := bad.SetOutfit("New"); err == nil {
		t.Error("expected error for malformed metaLoadoutMeta")
	}
	if bad[metaLoadout] != `{"MpLoadout1":{"s":{"ac":{"i":"Old","v":[]}}}}` {
		t.Errorf("metaLoadout was mutated on error: %s", bad[metaLoadout])
	}
}

func TestMemberSetters(t *testing.T) {
	m := Meta{metaLoadout: `{"MpLoadout1":{"s":{"ac":{"i":"Old","v":[]},"ab":{"i":"BID_Old","v":["1"]}},"other":1}}`}
	for _, err := range []error{
		m.SetPickaxe("Pickaxe_ID", 2),
		m.SetShoes("Shoes_ID"),
		m.SetBanner("BRSeason01", "DefaultColor1"),
		m.SetBackpack(""),
		m.SetEmoji("Emoji_GG"),
		m.SetSittingOut(true),
		m.SetBattlePass(true, 50),
		m.SetInMatch(42, time.Date(2026, 1, 2, 3, 4, 5, 6e6, time.FixedZone("", 3600))),
		m.SetMapMarker(1.5, -2),
		m.SetCosmeticStats(3, 7),
		m.SetCosmeticStats(4, 7),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]string{
		metaLoadout:         `{"MpLoadout1":{"other":1,"s":{"ac":{"i":"Old","v":[]},"ap":{"i":"Pickaxe_ID","v":["2"]},"as":{"i":"Shoes_ID","v":[]},"lc":{"i":"DefaultColor1","v":[]},"li":{"i":"BRSeason01","v":[]}}}}`,
		metaFrontendEmote:   `{"FrontendEmote":{"emoteSection":-2,"pickable":"/BRCosmetics/Athena/Items/Cosmetics/Dances/Emoji/Emoji_GG.Emoji_GG"}}`,
		metaMatchmakingInfo: `{"MatchmakingInfo":{"readyInputType":"Count","readyStatus":"SittingOut","readyStatusMMId":""}}`,
		metaBattlePassInfo:  `{"BattlePassInfo":{"bHasPurchasedPass":true,"passLevel":50}}`,
		metaPackedState:     `{"PackedState":{"gameMode":"InBattleRoyale","location":"InGame"}}`,
		metaPlayersLeft:     "42",
		metaMatchStartedAt:  "2026-01-02T02:04:05.006Z",
		metaMapMarker:       `{"FrontEndMapMarker":{"bIsSet":true,"markerLocation":{"x":1.5,"y":-2}}}`,
		metaLoadoutMeta:     `{"LoadoutMeta":{"stats":[{"statName":"HabaneroProgression","statValue":7},{"statName":"TotalRoyalRoyales","statValue":4},{"statName":"TotalVictoryCrowns","statValue":4},{"statName":"HasCrown","statValue":1}]}}`,
	}
	for key, value := range want {
		if m[key] != value {
			t.Errorf("%s = %s\nwant %s", key, m[key], value)
		}
	}
}

func TestPartySetters(t *testing.T) {
	m := Meta{metaSelectedIsland: `{"SelectedIsland":{"linkId":{"mnemonic":"old","version":3},"session":{"iD":"x"}}}`}
	if err := m.SetPlaylist("playlist_defaultduo", -1); err != nil {
		t.Fatal(err)
	}
	m.SetRegion("EU")
	m.SetCustomMatchKey("key")
	m.SetSquadFill(false)
	want := Meta{
		metaSelectedIsland: `{"SelectedIsland":{"linkId":{"mnemonic":"playlist_defaultduo","version":-1},"session":{"iD":"x"}}}`,
		metaRegionID:       "EU",
		metaCustomMatchKey: "key",
		metaSquadFill:      "false",
	}
	if !maps.Equal(m, want) {
		t.Errorf("meta = %v\nwant %v", m, want)
	}
}
