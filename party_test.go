package fortgo

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/stomp"
)

// fakeParties implements the part of the party services that the client uses,
// for a single party at a time.
type fakeParties struct {
	mu        sync.Mutex
	created   int
	connected int
	keptAlive int
	social    *eos.Party
	lobby     *party.Party
	failLobby bool
}

const partyGoneJSON = `{"errorCode": "errors.com.epicgames.social.party.party_not_found"}`

func (f *fakeParties) register(t *testing.T, epic *fakeEpic) {
	encode := func(v any) (int, string) {
		data, err := json.Marshal(v)
		if err != nil {
			t.Error(err)
		}
		return http.StatusOK, string(data)
	}
	decode := func(body string, v any) {
		if err := json.Unmarshal([]byte(body), v); err != nil {
			t.Errorf("decode %q: %v", body, err)
		}
	}
	handle := func(pattern string, handler func(r *http.Request, body string) (int, string)) {
		epic.handle(pattern, func(r *http.Request, body string) (int, string) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return handler(r, body)
		})
	}
	const social, lobbies = "/epic/party/internal/v2/", "/party/api/v1/Fortnite/"

	handle("POST /fortnite/api/matchmaking/session/matchMakingRequest", func(*http.Request, string) (int, string) {
		return http.StatusOK, `[{"id": "session", "buildUniqueId": "123"}]`
	})
	handle("GET "+social+"users/me", func(*http.Request, string) (int, string) {
		return encode(eos.PartyUserState{Current: f.social})
	})
	handle("POST "+social+"parties", func(_ *http.Request, body string) (int, string) {
		var payload struct {
			Config eos.PartyConfig `json:"config"`
		}
		decode(body, &payload)
		f.created++
		f.social = &eos.Party{
			ID:       fmt.Sprintf("party%d", f.created),
			LeaderID: "me",
			Config:   payload.Config,
			Members:  []eos.PartyMember{{AccountID: "me"}},
		}
		return encode(f.social)
	})
	handle("POST "+social+"parties/{party}/members/me/join", func(r *http.Request, _ string) (int, string) {
		f.social = &eos.Party{
			ID:       r.PathValue("party"),
			LeaderID: "friend",
			Config:   eos.PartyConfig{Joinability: eos.JoinabilityOpen, MaxSize: 4},
			Members:  []eos.PartyMember{{AccountID: "friend"}, {AccountID: "me"}},
		}
		return http.StatusNoContent, ""
	})
	handle("GET "+social+"parties/{party}", func(*http.Request, string) (int, string) {
		return encode(f.social)
	})
	handle("PATCH "+social+"parties/{party}", func(_ *http.Request, body string) (int, string) {
		var payload eos.PartyUpdatePayload
		decode(body, &payload)
		f.social.Config = *payload.Config
		f.social.Revision++
		return encode(f.social)
	})
	handle("POST "+social+"parties/{party}/members/me/keep-alive", func(r *http.Request, _ string) (int, string) {
		if f.social == nil || f.social.ID != r.PathValue("party") {
			return http.StatusNotFound, partyGoneJSON
		}
		f.keptAlive++
		return http.StatusNoContent, ""
	})
	handle("DELETE "+social+"parties/{party}/members/me", func(*http.Request, string) (int, string) {
		if f.social == nil {
			return http.StatusNotFound, partyGoneJSON
		}
		f.social = nil
		return http.StatusNoContent, ""
	})
	handle("POST /epic/party/v2/{deployment}/parties/{party}/members/me/connect", func(_ *http.Request, body string) (int, string) {
		if !strings.Contains(body, `"conn#sub-eas-`) || strings.Contains(body, "private") {
			t.Errorf("connect = %s", body)
		}
		f.connected++
		return http.StatusNoContent, ""
	})

	handle("GET "+lobbies+"user/me", func(*http.Request, string) (int, string) {
		var state party.UserState
		if f.lobby != nil {
			state.Current = []party.Party{*f.lobby}
		}
		return encode(state)
	})
	handle("POST "+lobbies+"epic-parties/{party}/lobbies/{lobby}/members/me/join", func(r *http.Request, body string) (int, string) {
		if f.failLobby {
			return http.StatusForbidden, `{"errorCode": "nope"}`
		}
		var payload party.JoinLobbyPayload
		decode(body, &payload)
		if payload.JoinInfo.Connection.ID != "me@example.com/resource" || payload.JoinInfo.Meta[party.MetaDisplayName] != "Me" {
			t.Errorf("join lobby = %s", body)
		}
		f.lobby = &party.Party{
			ID:      r.PathValue("lobby"),
			Config:  payload.Config,
			Members: []party.Member{{AccountID: "me"}},
			Meta:    party.Meta{party.MetaBuildID: "1:3:123", "Default:RegionId_s": "NAE"},
		}
		return encode(f.lobby)
	})
	handle("GET "+lobbies+"parties/{lobby}", func(*http.Request, string) (int, string) {
		return encode(f.lobby)
	})
	handle("PATCH "+lobbies+"parties/{lobby}", func(_ *http.Request, body string) (int, string) {
		var payload party.UpdatePayload
		decode(body, &payload)
		if payload.Revision != f.lobby.Revision {
			return http.StatusConflict, `{"errorCode": "errors.com.epicgames.social.party.stale_revision"}`
		}
		if payload.Config != nil {
			f.lobby.Config = *payload.Config
		}
		f.lobby.Meta = applyMeta(f.lobby.Meta, payload.Meta)
		f.lobby.Revision++
		return http.StatusNoContent, ""
	})
	handle("PATCH "+lobbies+"parties/{lobby}/members/me/meta", func(_ *http.Request, body string) (int, string) {
		var update struct {
			Revision int `json:"revision"`
			party.MetaUpdate
		}
		decode(body, &update)
		if update.Revision != f.lobby.Members[0].Revision {
			return http.StatusConflict, `{"errorCode": "errors.com.epicgames.social.party.stale_revision"}`
		}
		f.lobby.Members[0].Meta = applyMeta(f.lobby.Members[0].Meta, update.MetaUpdate)
		f.lobby.Members[0].Revision++
		return http.StatusNoContent, ""
	})
	handle("DELETE "+lobbies+"parties/{lobby}/members/me", func(*http.Request, string) (int, string) {
		f.lobby = nil
		return http.StatusNoContent, ""
	})
}

func newPartyClient(t *testing.T, opts ...Option) (*Client, *fakeParties, <-chan string) {
	client, epic := newTestClient(t, append(opts, WithXMPP(), WithSTOMP())...)
	epic.handleConnect()
	epic.handle("DELETE /account/api/oauth/sessions/kill/{token}", func(*http.Request, string) (int, string) {
		return http.StatusNoContent, ""
	})
	published := useSTOMPServer(t, client, epic, 0)
	useXMPPServer(t, client)
	parties := &fakeParties{}
	parties.register(t, epic)
	t.Cleanup(func() {
		if err := client.Disconnect(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return client, parties, published
}

// waitForPresence waits until a presence that contains all parts is published.
func waitForPresence(t *testing.T, published <-chan string, parts ...string) {
	t.Helper()
	timeout := time.After(10 * time.Second)
	var last string
next:
	for {
		select {
		case last = <-published:
		case <-timeout:
			t.Fatalf("timed out waiting for a presence containing %q, last one: %s", parts, last)
		}
		for _, part := range parts {
			if !strings.Contains(last, part) {
				continue next
			}
		}
		return
	}
}

// waitForPartyUpdates waits until everything caused by events so far is done.
func waitForPartyUpdates(t *testing.T, client *Client) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		client.party.updateMu.Lock()
		running := client.party.updateRunning
		client.party.updateMu.Unlock()
		if !running {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for party updates")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWithParty(t *testing.T) {
	client, parties, published := newPartyClient(t, WithParty(PartyConfig{MaxSize: 4}))
	if err := client.Connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	waitForPresence(t, published, `"value":"Lobby - 1 / 4"`, `\"p\":\"party1-123-default\"`, `\"b\":\"1:3:123\"`)

	p, err := client.Party(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "party1-123-default" || p.Config.Joinability != party.JoinabilityOpen || p.Config.MaxSize != 4 {
		t.Errorf("party = %+v", p.Party)
	}
	if p.Meta["Default:RegionId_s"] != "NAE" || p.Meta["Default:PartyState_s"] != "BattleRoyaleView" {
		t.Errorf("meta = %v", p.Meta)
	}
	// Nothing is sent that is not needed, as it may break with game updates.
	if len(p.Members[0].Meta) != 0 {
		t.Errorf("member meta = %v", p.Members[0].Meta)
	}
	wantKeys := []string{
		party.MetaLeaderData, party.MetaPartyState, party.MetaPrivacySettings, "Default:RegionId_s", party.MetaSquadInformation,
		"urn:epic:cfg:accepting-members_b", party.MetaBuildID, "urn:epic:cfg:invite-perm_s", party.MetaPresencePermission,
	}
	if keys := slices.Sorted(maps.Keys(p.Meta)); !slices.Equal(keys, wantKeys) {
		t.Errorf("party meta = %v, want %v", keys, wantKeys)
	}

	// A friend joins.
	parties.mu.Lock()
	parties.social.Members = append(parties.social.Members, eos.PartyMember{AccountID: "friend"})
	parties.mu.Unlock()
	client.dispatch(&stomp.PartyMemberJoined{PartyMember: stomp.PartyMember{PartyID: "party1", AccountID: "friend"}})
	waitForPresence(t, published, `"value":"Lobby - 2 / 4"`)
	if err := p.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	if want := `"rawSquadAssignments":[{"memberId":"me","absoluteMemberIdx":0},{"memberId":"friend","absoluteMemberIdx":1}]`; !strings.Contains(p.Meta[party.MetaSquadInformation], want) {
		t.Errorf("squad = %s", p.Meta[party.MetaSquadInformation])
	}

	if err := p.SetPrivacy(t.Context(), party.PrivacyPrivate); err != nil {
		t.Fatal(err)
	}
	waitForPresence(t, published, `\"bIsPrivate\":true`)
	if p.Config.Joinability != party.JoinabilityInviteAndFormer || !strings.Contains(p.Meta[party.MetaPrivacySettings], `"Private"`) {
		t.Errorf("party = %+v", p.Party)
	}
	parties.mu.Lock()
	if parties.social.Config != (eos.PartyConfig{Joinability: eos.JoinabilityInviteOnly, MaxSize: 4}) {
		t.Errorf("EOS config = %+v", parties.social.Config)
	}

	// The account is kicked, so it gets a new party.
	parties.social, parties.lobby = nil, nil
	parties.mu.Unlock()
	client.dispatch(&stomp.PartyMemberKicked{PartyMember: stomp.PartyMember{PartyID: "party1", AccountID: "me"}})
	waitForPresence(t, published, `\"p\":\"party2-123-default\"`)

	// The party expired without an event, which is noticed when keeping it alive.
	client.party.mu.Lock()
	client.keepPartyAlive(t.Context())
	parties.mu.Lock()
	if parties.keptAlive != 1 {
		t.Errorf("kept alive %d times", parties.keptAlive)
	}
	parties.social, parties.lobby = nil, nil
	parties.mu.Unlock()
	client.keepPartyAlive(t.Context())
	client.party.mu.Unlock()
	waitForPresence(t, published, `\"p\":\"party3-123-default\"`)

	if err := client.Disconnect(t.Context()); err != nil {
		t.Error(err)
	}
	parties.mu.Lock()
	defer parties.mu.Unlock()
	if parties.social != nil || parties.lobby != nil || parties.created != 3 {
		t.Errorf("after disconnecting: %+v, %+v, %d created", parties.social, parties.lobby, parties.created)
	}
}

func TestJoinParty(t *testing.T) {
	client, parties, published := newPartyClient(t)
	if err := client.Connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Party(t.Context()); err != ErrNoParty {
		t.Errorf("err = %v", err)
	}
	if _, err := client.CreateParty(t.Context(), PartyConfig{Privacy: party.PrivacyPrivate}); err != nil {
		t.Fatal(err)
	}
	waitForPresence(t, published, `"value":"Lobby - 1 / 16"`, `\"bIsPrivate\":true`)

	p, err := client.JoinParty(t.Context(), "other")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "other-123-default" {
		t.Errorf("party = %+v", p.Party)
	}
	waitForPresence(t, published, `"value":"Lobby - 2 / 4"`, `\"p\":\"other-123-default\"`)

	// The connection was lost and is associated with the party again.
	waitForPartyUpdates(t, client)
	parties.mu.Lock()
	before := parties.connected
	parties.mu.Unlock()
	client.updatePartyContext(t.Context(), "", true)
	parties.mu.Lock()
	if parties.connected != before+1 {
		t.Errorf("connected %d times, want %d", parties.connected, before+1)
	}
	parties.failLobby = true
	parties.mu.Unlock()

	// Nothing is left behind if joining fails half way.
	if _, err := client.JoinParty(t.Context(), "broken-456-default"); err == nil {
		t.Error("joining did not fail")
	}
	if _, err := client.Party(t.Context()); err != ErrNoParty {
		t.Errorf("err = %v", err)
	}
	parties.mu.Lock()
	defer parties.mu.Unlock()
	if parties.social != nil {
		t.Errorf("EOS party = %+v", parties.social)
	}
}

func TestPartyMember(t *testing.T) {
	client, parties, _ := newPartyClient(t)
	if err := client.Connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	p, err := client.CreateParty(t.Context(), PartyConfig{})
	if err != nil {
		t.Fatal(err)
	}

	// Someone else changed the member meanwhile, which must not be reverted.
	parties.mu.Lock()
	parties.lobby.Members[0].Revision++
	parties.lobby.Members[0].Meta = party.Meta{
		"Default:BattlePassInfo_j": `{"BattlePassInfo":{"bHasPurchasedPass":true,"passLevel":1}}`,
		"Default:MpLoadout1_j":     `{"MpLoadout1":{"s":{"ac":{"i":"Old","v":[]},"ap":{"i":"DefaultPickaxe","v":[]}}}}`,
	}
	parties.mu.Unlock()

	for _, err := range []error{
		p.SetLevel(t.Context(), 200),
		p.SetOutfit(t.Context(), "CID_Test", 0, 2),
		p.SetReady(t.Context(), true),
		p.SetEmote(t.Context(), "EID_Floss"),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(want map[string]string) {
		t.Helper()
		parties.mu.Lock()
		defer parties.mu.Unlock()
		for key, part := range want {
			if got := parties.lobby.Members[0].Meta[key]; !strings.Contains(got, part) {
				t.Errorf("%s = %s, want it to contain %s", key, got, part)
			}
		}
	}
	check(map[string]string{
		"Default:BattlePassInfo_j":  `{"BattlePassInfo":{"bHasPurchasedPass":true,"passLevel":200}}`,
		"Default:MpLoadout1_j":      `"ac":{"i":"CID_Test","v":["0","2"]}`,
		"Default:MatchmakingInfo_j": `"readyStatus":"Ready"`,
		"Default:FrontendEmote_j":   `{"FrontendEmote":{"emoteSection":-2,"pickable":"/BRCosmetics/Athena/Items/Cosmetics/Dances/EID_Floss.EID_Floss"}}`,
	})
	if err := p.StopEmote(t.Context()); err != nil {
		t.Fatal(err)
	}
	check(map[string]string{
		"Default:FrontendEmote_j": `"pickable":"None"`,
		"Default:MpLoadout1_j":    `"ap":{"i":"DefaultPickaxe"`,
	})

	// The outfit and level are kept in other parties, without leaking unrelated fields.
	if _, err := client.CreateParty(t.Context(), PartyConfig{}); err != nil {
		t.Fatal(err)
	}
	check(map[string]string{
		"Default:BattlePassInfo_j": `"passLevel":200`,
		"Default:MpLoadout1_j":     `"i":"CID_Test"`,
	})
	parties.mu.Lock()
	if meta := parties.lobby.Members[0].Meta; len(meta) != 2 {
		t.Errorf("member meta = %v", meta)
	} else if strings.Contains(meta["Default:BattlePassInfo_j"], "bHasPurchasedPass") || strings.Contains(meta["Default:MpLoadout1_j"], "DefaultPickaxe") {
		t.Errorf("unrelated fields leaked into new party: %v", meta)
	}
	parties.mu.Unlock()

	// Invalid party ID starting with '-' is rejected.
	if _, err := client.JoinParty(t.Context(), "-123-default"); err == nil {
		t.Error("JoinParty with empty EOS party ID did not fail")
	}
}

// Friends must not be told about a party that expired without an event.
func TestExpiredPartyIsRemovedFromPresence(t *testing.T) {
	client, parties, published := newPartyClient(t)
	if err := client.Connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := client.CreateParty(t.Context(), PartyConfig{}); err != nil {
		t.Fatal(err)
	}
	waitForPresence(t, published, `"value":"Lobby - 1 / 16"`)
	waitForPartyUpdates(t, client)
	parties.mu.Lock()
	parties.social, parties.lobby = nil, nil
	parties.mu.Unlock()

	// Take the place of maintainParty, whose context is canceled by stop.
	client.party.mu.Lock()
	client.party.stop()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client.party.stop = cancel
	client.keepPartyAlive(ctx)
	client.party.mu.Unlock()

	var last string
	for len(published) > 0 {
		last = <-published
	}
	if last == "" || strings.Contains(last, "Lobby - ") {
		t.Errorf("last presence = %q, want one without a party", last)
	}
}

// Members of a new party are announced before its lobby exists.
func TestPartyWaitsUntilCreated(t *testing.T) {
	client, parties, _ := newPartyClient(t)

	client.party.mu.Lock() // as if it is being created
	result := make(chan error, 1)
	go func() {
		_, err := client.Party(t.Context())
		result <- err
	}()
	select {
	case err := <-result:
		t.Errorf("did not wait: %v", err)
		result <- err
	case <-time.After(50 * time.Millisecond):
	}
	parties.mu.Lock()
	parties.lobby = &party.Party{ID: "party1-123-default"}
	parties.mu.Unlock()
	client.party.mu.Unlock()

	if err := <-result; err != nil {
		t.Error(err)
	}
}

func TestPartySendMessage(t *testing.T) {
	client, epic := newTestClient(t)
	var sent []bool
	epic.handle("POST /publickey/v2/publickey/", func(*http.Request, string) (int, string) {
		return http.StatusOK, `{"jwt": "jwt", "expiration": "9999-12-31T23:59:59.999Z"}`
	})
	epic.handle("POST /epic/chat/v1/public/_/conversations/ep-party1/messages", func(_ *http.Request, body string) (int, string) {
		var payload struct {
			AllowedRecipients []string `json:"allowedRecipients"`
			IsReportable      bool     `json:"isReportable"`
		}
		if err := json.Unmarshal([]byte(body), &payload); err != nil || !slices.Equal(payload.AllowedRecipients, []string{"friend"}) {
			t.Errorf("message = %s, %v", body, err)
		}
		sent = append(sent, payload.IsReportable)
		if !payload.IsReportable {
			return http.StatusConflict, `{"errorCode": "errors.com.epicgames.social.chat.is_reportable_mismatch"}`
		}
		return http.StatusNoContent, ""
	})
	client.Services.EOS.HTTPClient = client.config.httpClient

	p := &ClientParty{client, "me", party.Party{
		ID:      "party1-123-default",
		Members: []party.Member{{AccountID: "me"}, {AccountID: "friend"}},
	}}
	// Only the first message is rejected, after which the flag is known.
	for range 2 {
		if err := p.SendMessage(t.Context(), "hi"); err != nil {
			t.Fatal(err)
		}
	}
	// The service may also tell what it expects.
	client.dispatch(&stomp.ConversationMembersJoined{Type: eos.ConversationTypeParty, Reportable: false})
	if err := p.SendMessage(t.Context(), "hi"); err != nil {
		t.Fatal(err)
	}
	if want := []bool{false, true, true, false, true}; !slices.Equal(sent, want) {
		t.Errorf("sent = %v, want %v", sent, want)
	}
}

func TestPartyCaptainSettings(t *testing.T) {
	client, parties, published := newPartyClient(t)
	if err := client.Connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	p, err := client.CreateParty(t.Context(), PartyConfig{})
	if err != nil {
		t.Fatal(err)
	}

	err = p.EditMeta(t.Context(), func(m party.Meta) error {
		m.SetSquadFill(false)
		delete(m, "Default:RegionId_s")
		return m.SetPlaylist("playlist_defaultduo", -1)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.SetMaxSize(t.Context(), 4); err != nil {
		t.Fatal(err)
	}
	waitForPresence(t, published, `Lobby - 1 / 4`)

	parties.mu.Lock()
	meta, maxSize := parties.lobby.Meta, parties.lobby.Config.MaxSize
	parties.lobby.Members = append(parties.lobby.Members, party.Member{AccountID: "friend"})
	parties.social.Members = append(parties.social.Members, eos.PartyMember{AccountID: "friend"})
	parties.mu.Unlock()
	if meta["Default:AthenaSquadFill_b"] != "false" || !strings.Contains(meta["Default:SelectedIsland_j"], `"mnemonic":"playlist_defaultduo"`) {
		t.Errorf("party meta = %v", meta)
	}
	if _, ok := meta["Default:RegionId_s"]; ok {
		t.Error("deleted key was not removed")
	}
	if maxSize != 4 {
		t.Errorf("max size = %d", maxSize)
	}

	squad := func() string {
		parties.mu.Lock()
		defer parties.mu.Unlock()
		return parties.lobby.Meta[party.MetaSquadInformation]
	}
	if err := p.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := p.SetHidden(t.Context(), "friend", true); err != nil {
		t.Fatal(err)
	}
	if s := squad(); strings.Contains(s, "friend") {
		t.Errorf("hidden member has a position: %s", s)
	}
	if err := p.SetHidden(t.Context(), "friend", false); err != nil {
		t.Fatal(err)
	}
	if s := squad(); !strings.Contains(s, "friend") {
		t.Errorf("shown member has no position: %s", s)
	}
}

func TestDiffMeta(t *testing.T) {
	meta := party.Meta{"keep": "1", "change": "1", "remove": "1"}
	update, err := diffMeta(meta, func(m party.Meta) error {
		m["change"] = "2"
		m["add"] = "1"
		delete(m, "remove")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := party.MetaUpdate{Update: party.Meta{"change": "2", "add": "1"}, Delete: []string{"remove"}}
	if !reflect.DeepEqual(update, want) {
		t.Errorf("update = %+v, want %+v", update, want)
	}
	if meta["change"] != "1" || meta["remove"] != "1" {
		t.Errorf("original meta was modified: %v", meta)
	}
}
