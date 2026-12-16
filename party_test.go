package fortgo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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
		var update party.MetaUpdate
		decode(body, &update)
		f.lobby.Members[0].Meta = applyMeta(f.lobby.Members[0].Meta, update)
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
	if p.Members[0].Meta["Default:MpLoadout1_j"] == "" {
		t.Error("member has no cosmetics")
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
	parties.mu.Lock()
	before := parties.connected
	parties.mu.Unlock()
	client.updateParty("", true)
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
