package mcp

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"
)

const fullResponse = `{
	"profileRevision": 5, "profileId": "athena", "profileChangesBaseRevision": 5, "profileCommandRevision": 3,
	"profileChanges": [{"changeType": "fullProfileUpdate", "profile": {
		"_id": "id", "accountId": "account", "profileId": "athena", "rvn": 5, "commandRevision": 3,
		"items": {
			"quest": {"templateId": "Quest:daily_kills", "attributes": {"quest_state": "Active", "completion_kills": 2}, "quantity": 1},
			"other": {"templateId": "FromAnotherGame:thing", "attributes": {"nested": {"a": [1]}}, "quantity": 7}
		},
		"stats": {"attributes": {"level": 10}}
	}}],
	"notifications": [{"type": "questClaim", "primary": true, "questId": "Quest:daily_kills"}],
	"serverTime": "2024-01-02T03:04:05.678Z", "responseVersion": 1
}`

const deltaResponse = `{
	"profileRevision": 6, "profileId": "athena", "profileChangesBaseRevision": 5, "profileCommandRevision": 4,
	"profileChanges": [
		{"changeType": "statModified", "name": "level", "value": 11},
		{"changeType": "itemAttrChanged", "itemId": "quest", "attributeName": "quest_state", "attributeValue": "Claimed"},
		{"changeType": "itemQuantityChanged", "itemId": "other", "quantity": 8},
		{"changeType": "itemAdded", "itemId": "new", "item": {"templateId": "Quest:second", "attributes": {}, "quantity": 1}}
	]
}`

func decodeResponse(t *testing.T, data string) Response {
	t.Helper()
	var res Response
	if err := json.Unmarshal([]byte(data), &res); err != nil {
		t.Fatal(err)
	}
	return res
}

func TestDecodeProfile(t *testing.T) {
	res := decodeResponse(t, fullResponse)
	profile, ok := res.Profile()
	if !ok {
		t.Fatal("response does not contain the full profile")
	}

	quests := 0
	for id, item := range profile.ItemsOfType("quest") {
		quests++
		attributes, err := item.Attributes.As[struct {
			State string `json:"quest_state"`
		}]()
		if err != nil {
			t.Fatal(err)
		}
		if id != "quest" || item.Name() != "daily_kills" || attributes.State != "Active" {
			t.Errorf("unexpected quest %s: %+v %+v", id, item, attributes)
		}
	}
	if quests != 1 {
		t.Errorf("quests = %d, want 1", quests)
	}
	if other := profile.Items["other"]; other.TemplateID != "FromAnotherGame:thing" || string(other.Attributes["nested"]) != `{"a": [1]}` {
		t.Errorf("unexpected item: %+v", other)
	}
	if level, err := profile.Stats.Attributes.Get[int]("level"); err != nil || level != 10 {
		t.Errorf("level = %d, %v", level, err)
	}
	if _, err := profile.Stats.Attributes.Get[string]("level"); err == nil {
		t.Error("decoding a number as string did not fail")
	}

	claim, err := res.Notifications[0].As[struct {
		QuestID string `json:"questId"`
	}]()
	if err != nil || claim.QuestID != "Quest:daily_kills" {
		t.Errorf("claim = %+v, %v", claim, err)
	}
}

func TestEncodeProfileRoundTrip(t *testing.T) {
	full := decodeResponse(t, fullResponse)
	profile, _ := full.Profile()
	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Profile
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Items) != 2 || string(decoded.Items["quest"].Attributes["completion_kills"]) != "2" || decoded.Revision != 5 {
		t.Errorf("unexpected profile: %+v", decoded)
	}
}

func TestApply(t *testing.T) {
	full := decodeResponse(t, fullResponse)
	profile, _ := full.Profile()
	snapshot := profile.Clone()
	delta := decodeResponse(t, deltaResponse)

	if err := profile.Apply(delta.Update); err != nil {
		t.Fatal(err)
	}
	if profile.Revision != 6 || profile.CommandRevision != 4 || len(profile.Items) != 3 || profile.Items["other"].Quantity != 8 {
		t.Errorf("unexpected profile: %+v", profile)
	}
	if got := string(profile.Items["quest"].Attributes["quest_state"]); got != `"Claimed"` {
		t.Errorf("quest_state = %s", got)
	}
	if got := string(snapshot.Items["quest"].Attributes["quest_state"]); got != `"Active"` {
		t.Errorf("clone was modified: quest_state = %s", got)
	}

	// The same update is not based on the new revision.
	if err := profile.Apply(delta.Update); !errors.Is(err, ErrRevisionMismatch) {
		t.Errorf("err = %v", err)
	}
	// A full update can always be applied.
	if err := profile.Apply(decodeResponse(t, fullResponse).Update); err != nil || profile.Revision != 5 || len(profile.Items) != 2 {
		t.Errorf("err = %v, profile = %+v", err, profile)
	}
	// Updates are applied completely or not at all.
	broken := delta.Update
	broken.Changes = append(broken.Changes[:1:1], Change{Type: ChangeItemQuantityChanged, ItemID: "missing"})
	if err := profile.Apply(broken); !errors.Is(err, ErrItemNotFound) || string(profile.Stats.Attributes["level"]) != "10" {
		t.Errorf("err = %v, level = %s", err, profile.Stats.Attributes["level"])
	}
}

// TestBuildResponse builds what a backend would respond with.
func TestBuildResponse(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	type attributes struct {
		Level    int        `json:"level"`
		Variants []string   `json:"variants"`
		Created  *time.Time `json:"created,omitempty"`
		Claimed  *time.Time `json:"claimed,omitempty"`
	}
	now := time.Date(2024, 1, 2, 4, 4, 5, 120_000_700, time.FixedZone("", 3600))

	item, err := NewItem("Type:name", 1, attributes{Level: 3, Created: &now})
	must(err)
	must(item.Attributes.Set("completion_kills", 0))
	attrChanged, err := NewItemAttrChanged("item", "level", 4)
	must(err)
	statModified, err := NewStatModified("loadouts", []string(nil))
	must(err)
	notification, err := NewNotification("levelUp", struct {
		Level int `json:"level"`
	}{4})
	must(err)

	res := Response{
		Update: Update{
			ProfileID: "main",
			Revision:  2,
			Changes: []Change{
				{Type: ChangeItemAdded, ItemID: "item", Item: &item},
				{Type: ChangeItemQuantityChanged, ItemID: "item"},
				attrChanged,
				statModified,
				{Type: ChangeItemAdded, ItemID: "empty", Item: &Item{TemplateID: "Type:empty", Quantity: 1}},
			},
		},
		MultiUpdate:   []Update{{ProfileID: "other"}},
		Notifications: []Notification{notification},
		ServerTime:    now,
	}
	data, err := json.Marshal(res)
	must(err)

	const want = `{"profileId":"main","profileRevision":2,"profileChangesBaseRevision":0,"profileCommandRevision":0,"profileChanges":[` +
		`{"changeType":"itemAdded","itemId":"item","item":{"templateId":"Type:name","attributes":{"completion_kills":0,"created":"2024-01-02T03:04:05.120Z","level":3,"variants":[]},"quantity":1}},` +
		`{"changeType":"itemQuantityChanged","itemId":"item","quantity":0},` +
		`{"changeType":"itemAttrChanged","itemId":"item","attributeName":"level","attributeValue":4},` +
		`{"changeType":"statModified","name":"loadouts","value":[]},` +
		`{"changeType":"itemAdded","itemId":"empty","item":{"templateId":"Type:empty","attributes":{},"quantity":1}}],` +
		`"multiUpdate":[{"profileId":"other","profileRevision":0,"profileChangesBaseRevision":0,"profileCommandRevision":0,"profileChanges":[]}],` +
		`"notifications":[{"level":4,"primary":false,"type":"levelUp"}],"serverTime":"2024-01-02T03:04:05.120Z","responseVersion":0}`
	if string(data) != want {
		t.Errorf("response = %s\nwant %s", data, want)
	}

	empty, err := json.Marshal(Profile{ProfileID: "main"})
	must(err)
	var fields map[string]json.RawMessage
	must(json.Unmarshal(empty, &fields))
	if string(fields["items"]) != "{}" || string(fields["stats"]) != `{"attributes":{}}` {
		t.Errorf("empty profile = %s", empty)
	}

	if _, err := NewAttributes("text"); err == nil {
		t.Error("a string was accepted as attributes")
	}
}

func TestNotificationRoundTrip(t *testing.T) {
	res := decodeResponse(t, fullResponse)
	n := res.Notifications[0]
	n.Primary = false // changes must not be lost
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"primary":false,"questId":"Quest:daily_kills","type":"questClaim"}`; string(data) != want {
		t.Errorf("notification = %s", data)
	}
	var decoded Notification
	if err := json.Unmarshal(data, &decoded); err != nil || !reflect.DeepEqual(decoded, n) {
		t.Errorf("decoded = %+v, %v", decoded, err)
	}

	// Stale common fields in Fields must not leak when ClientRequestID is empty.
	n.ClientRequestID = ""
	n.Fields["client_request_id"] = json.RawMessage(`"stale"`)
	data, err = json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"primary":false,"questId":"Quest:daily_kills","type":"questClaim"}`; string(data) != want {
		t.Errorf("notification with stale field = %s", data)
	}
}

func TestApplyEdgeCases(t *testing.T) {
	// Duplicate fullProfileUpdate pointing to the same *Profile must slice after the last one.
	base := &Profile{ProfileID: "athena", Revision: 1, Stats: Stats{Attributes: Attributes{}}}
	p := base.Clone()
	update := Update{
		ProfileID: "athena",
		Revision:  3,
		Changes: []Change{
			{Type: ChangeFullProfileUpdate, Profile: base},
			{Type: ChangeFullProfileUpdate, Profile: base},
			{Type: ChangeStatModified, Name: "empty"},
		},
	}
	if err := p.Apply(update); err != nil {
		t.Fatalf("Apply duplicate fullProfileUpdate: %v", err)
	}
	if got, err := p.Stats.Attributes.Get[string]("empty"); err != nil || got != "" {
		t.Errorf("empty stat = %q, %v", got, err)
	}

	// Nil profile in fullProfileUpdate returns a descriptive error (not ErrUnknownChange).
	err := p.Apply(Update{
		ProfileID:    "athena",
		BaseRevision: 3,
		Revision:     4,
		Changes:      []Change{{Type: ChangeFullProfileUpdate}},
	})
	if err == nil || errors.Is(err, ErrUnknownChange) {
		t.Errorf("err = %v, want non-nil non-ErrUnknownChange", err)
	}

	// Attributes.Get on empty RawMessage matches Attributes.Decode.
	attrs := Attributes{"k": nil}
	if got, err := attrs.Get[int]("k"); err != nil || got != 0 {
		t.Errorf("Get on nil raw = %d, %v", got, err)
	}

	// Clone on nil returns nil.
	if (*Profile)(nil).Clone() != nil {
		t.Error("nil Clone returned non-nil")
	}

	// Direct marshaling of nil Attributes / Item encodes nil maps as {}.
	if data, err := json.Marshal(Item{TemplateID: "T:n"}); err != nil || string(data) != `{"templateId":"T:n","attributes":{},"quantity":0}` {
		t.Errorf("Item marshal = %s, %v", data, err)
	}

	// Notification.UnmarshalJSON on null is a no-op, and differently cased common fields do not duplicate.
	n := Notification{Type: "keep", Primary: true}
	if err := json.Unmarshal([]byte("null"), &n); err != nil || n.Type != "keep" || !n.Primary {
		t.Errorf("unmarshal null notification = %+v, %v", n, err)
	}
	var cased Notification
	if err := json.Unmarshal([]byte(`{"TYPE":"questClaim","PRIMARY":true,"questId":"q1"}`), &cased); err != nil {
		t.Fatalf("unmarshal cased notification: %v", err)
	}
	if data, err := json.Marshal(cased); err != nil || string(data) != `{"primary":true,"questId":"q1","type":"questClaim"}` {
		t.Errorf("marshaled cased notification = %s, %v", data, err)
	}

	// Profile.Clone and ChangeItemAdded deep-clone json.RawMessage slices.
	raw := json.RawMessage(`"orig"`)
	orig := &Profile{
		ProfileID: "athena",
		Revision:  1,
		Stats:     Stats{Attributes: Attributes{"k": raw}},
		Items:     map[string]Item{"i1": {TemplateID: "T:1", Attributes: Attributes{"a": json.RawMessage(`"v1"`)}}},
	}
	cloned := orig.Clone()
	cloned.Stats.Attributes["k"][1] = 'X'
	cloned.Items["i1"].Attributes["a"][1] = 'Y'
	if string(orig.Stats.Attributes["k"]) != `"orig"` || string(orig.Items["i1"].Attributes["a"]) != `"v1"` {
		t.Errorf("mutating clone affected original: stats=%s item=%s", orig.Stats.Attributes["k"], orig.Items["i1"].Attributes["a"])
	}
	addedRaw := json.RawMessage(`"added"`)
	if err := orig.Apply(Update{
		ProfileID:    "athena",
		BaseRevision: 1,
		Revision:     2,
		Changes: []Change{{
			Type:   ChangeItemAdded,
			ItemID: "i2",
			Item:   &Item{TemplateID: "T:2", Attributes: Attributes{"b": addedRaw}},
		}},
	}); err != nil {
		t.Fatalf("Apply itemAdded: %v", err)
	}
	addedRaw[1] = 'Z'
	if string(orig.Items["i2"].Attributes["b"]) != `"added"` {
		t.Errorf("mutating source change affected profile: %s", orig.Items["i2"].Attributes["b"])
	}
}
