package party

import (
	"testing"

	"github.com/8h9x/fortgo/consts"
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

func TestDefaultMeta(t *testing.T) {
	p1 := DefaultPartyMeta()
	p2 := DefaultPartyMeta()
	if len(p1) == 0 {
		t.Fatal("DefaultPartyMeta returned empty map")
	}
	p1["mutated"] = "yes"
	if _, ok := p2["mutated"]; ok {
		t.Error("DefaultPartyMeta returned shared map")
	}

	m1, err := DefaultMemberMeta(consts.PlatformWindows)
	if err != nil {
		t.Fatal(err)
	}
	if m1["Default:PlatformData_j"] == "" {
		t.Error("missing PlatformData_j")
	}
	m2, err := DefaultMemberMeta(consts.PlatformPlaystationNetwork)
	if err != nil {
		t.Fatal(err)
	}
	m1["mutated"] = "yes"
	if _, ok := m2["mutated"]; ok {
		t.Error("DefaultMemberMeta returned shared map")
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
}
