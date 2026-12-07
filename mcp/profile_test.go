package mcp_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/8h9x/fortgo/mcp"
)

func TestProfileRoundTripAndMultiUpdate(t *testing.T) {
	input := `{
		"profileRevision": 42,
		"profileId": "common_core",
		"profileChangesBaseRevision": 41,
		"profileChanges": [
			{
				"changeType": "fullProfileUpdate",
				"profile": {
					"created": "2024-01-15T10:20:30.123Z",
					"updated": "2025-05-01T12:00:00Z",
					"rvn": 42,
					"wipeNumber": 1,
					"accountId": "acc-123",
					"profileId": "common_core",
					"version": "fortnite_start",
					"stats": {
						"attributes": {
							"mtx_affiliate": "creator",
							"mfa_enabled": true
						}
					},
					"commandRevision": 10,
					"_id": "snap-1",
					"items": {
						"mtx-1": {
							"templateId": "Currency:MtxPurchased",
							"attributes": {
								"platform": "EpicPC"
							},
							"quantity": 1000
						}
					}
				}
			}
		],
		"profileCommandRevision": 10,
		"serverTime": "2025-05-01T12:00:01Z",
		"responseVersion": 1,
		"profileLockExpiration": "2025-05-01T12:05:00Z",
		"multiUpdate": [
			{
				"profileRevision": 7,
				"profileId": "athena",
				"profileChangesBaseRevision": 6,
				"profileChanges": [
					{
						"changeType": "statModified",
						"name": "level",
						"value": 55
					}
				],
				"profileCommandRevision": 4
			}
		],
		"notifications": [
			{
				"type": "CatalogPurchase",
				"primary": true,
				"client_request_id": "req-99",
				"lootResult": {
					"items": [
						{
							"itemType": "AthenaCharacter:CID_001",
							"itemGuid": "guid-1",
							"itemProfile": "athena",
							"quantity": 1
						}
					]
				}
			}
		]
	}`

	var prof mcp.Profile
	if err := json.Unmarshal([]byte(input), &prof); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if prof.ProfileRevision != 42 || prof.ProfileID != mcp.ProfileIDCommonCore {
		t.Fatalf("unexpected header: %+v", prof.ProfileUpdate)
	}
	if prof.ResponseVersion != 1 || prof.ServerTime.IsZero() || prof.ProfileLockExpiration.IsZero() {
		t.Fatalf("unexpected envelope metadata: serverTime=%v lock=%v respVer=%d",
			prof.ServerTime, prof.ProfileLockExpiration, prof.ResponseVersion)
	}
	if len(prof.MultiUpdate) != 1 || prof.MultiUpdate[0].ProfileID != mcp.ProfileIDAthena {
		t.Fatalf("unexpected multiUpdate: %+v", prof.MultiUpdate)
	}
	if len(prof.Notifications) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(prof.Notifications))
	}

	out, err := json.Marshal(prof)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(out, &raw); err != nil {
		t.Fatalf("re-unmarshal failed: %v", err)
	}

	for _, key := range []string{
		"profileRevision", "profileId", "profileChangesBaseRevision",
		"profileChanges", "profileCommandRevision", "serverTime",
		"responseVersion", "profileLockExpiration", "multiUpdate", "notifications",
	} {
		if _, ok := raw[key]; !ok {
			t.Errorf("outer Profile missing expected key %q", key)
		}
	}

	multi, ok := raw["multiUpdate"].([]any)
	if !ok || len(multi) != 1 {
		t.Fatalf("unexpected raw multiUpdate: %#v", raw["multiUpdate"])
	}
	sub, ok := multi[0].(map[string]any)
	if !ok {
		t.Fatalf("unexpected sub-update type: %T", multi[0])
	}
	for _, forbidden := range []string{"serverTime", "responseVersion", "creationTime", "multiUpdate", "notifications"} {
		if _, exists := sub[forbidden]; exists {
			t.Errorf("multiUpdate entry must not contain %q, got %#v", forbidden, sub)
		}
	}
}

func TestZeroValueMarshaling(t *testing.T) {
	pBytes, err := json.Marshal(mcp.Profile{})
	if err != nil {
		t.Fatalf("Profile{} Marshal failed: %v", err)
	}
	if !strings.Contains(string(pBytes), `"profileChanges":[]`) {
		t.Errorf("expected profileChanges:[], got %s", pBytes)
	}

	uBytes, err := json.Marshal(mcp.ProfileUpdate{})
	if err != nil {
		t.Fatalf("ProfileUpdate{} Marshal failed: %v", err)
	}
	if !strings.Contains(string(uBytes), `"profileChanges":[]`) {
		t.Errorf("expected profileChanges:[], got %s", uBytes)
	}

	entryBytes, err := json.Marshal(mcp.ProfileChangeProfileEntry{})
	if err != nil {
		t.Fatalf("ProfileChangeProfileEntry{} Marshal failed: %v", err)
	}
	if !strings.Contains(string(entryBytes), `"items":{}`) {
		t.Errorf("expected items:{}, got %s", entryBytes)
	}
	if !strings.Contains(string(entryBytes), `"stats":{"attributes":{}}`) {
		t.Errorf("expected stats.attributes:{}, got %s", entryBytes)
	}

	statsBytes, err := json.Marshal(mcp.ProfileStats{})
	if err != nil {
		t.Fatalf("ProfileStats{} Marshal failed: %v", err)
	}
	if string(statsBytes) != `{"attributes":{}}` {
		t.Errorf("expected {\"attributes\":{}}, got %s", statsBytes)
	}

	itemBytes, err := json.Marshal(mcp.ProfileItem{})
	if err != nil {
		t.Fatalf("ProfileItem{} Marshal failed: %v", err)
	}
	if !strings.Contains(string(itemBytes), `"attributes":{}`) {
		t.Errorf("expected attributes:{}, got %s", itemBytes)
	}

	emptyNonNil := mcp.ProfileItem{
		TemplateID: "Token:test",
		Attributes: mcp.Attributes{},
		Quantity:   1,
	}
	nonNilBytes, err := json.Marshal(emptyNonNil)
	if err != nil {
		t.Fatalf("non-nil empty Attributes Marshal failed: %v", err)
	}
	if !strings.Contains(string(nonNilBytes), `"attributes":{}`) {
		t.Errorf("expected attributes:{}, got %s", nonNilBytes)
	}
}

func TestProfileChangeEdgeCases(t *testing.T) {
	raw := `[
		{"changeType": "itemQuantityChanged", "itemId": "item-1", "quantity": 0},
		{"changeType": "fullProfileUpdate", "enableConstructDelta": false},
		{"changeType": "itemAttrChanged", "itemId": "item-1", "attributeName": "cleared", "attributeValue": null},
		{"changeType": "itemAttrChanged", "itemId": "item-1", "attributeName": "flag", "attributeValue": false},
		{"changeType": "statModified", "name": "zero_stat", "value": 0},
		{"changeType": "statModified", "name": "empty_str", "value": ""},
		{"changeType": "futureChangeType", "itemId": "item-9", "customScalar": 123, "customObj": {"nested": true}}
	]`

	var changes []mcp.ProfileChange
	if err := json.Unmarshal([]byte(raw), &changes); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if len(changes) != 7 {
		t.Fatalf("expected 7 changes, got %d", len(changes))
	}

	if changes[0].Quantity == nil || *changes[0].Quantity != 0 {
		t.Fatalf("expected Quantity=0 pointer, got %v", changes[0].Quantity)
	}
	if changes[1].EnableConstructDelta == nil || *changes[1].EnableConstructDelta != false {
		t.Fatalf("expected EnableConstructDelta=false pointer, got %v", changes[1].EnableConstructDelta)
	}
	if string(changes[2].AttributeValue) != "null" {
		t.Fatalf("expected AttributeValue=null, got %q", changes[2].AttributeValue)
	}
	if string(changes[3].AttributeValue) != "false" {
		t.Fatalf("expected AttributeValue=false, got %q", changes[3].AttributeValue)
	}
	if string(changes[4].Value) != "0" {
		t.Fatalf("expected Value=0, got %q", changes[4].Value)
	}
	if string(changes[5].Value) != `""` {
		t.Fatalf("expected Value=\"\", got %q", changes[5].Value)
	}
	if len(changes[6].Extra) != 2 {
		t.Fatalf("expected 2 Extra keys on futureChangeType, got %+v", changes[6].Extra)
	}

	// Verify struct fields override any conflicting key in Extra.
	changes[6].Extra["itemId"] = json.RawMessage(`"stale-id"`)

	reencoded, err := json.Marshal(changes)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var roundTripped []map[string]any
	if err := json.Unmarshal(reencoded, &roundTripped); err != nil {
		t.Fatalf("re-unmarshal failed: %v", err)
	}

	if got, ok := roundTripped[0]["quantity"].(float64); !ok || got != 0 {
		t.Errorf("quantity: 0 dropped on round-trip: %#v", roundTripped[0])
	}
	if got, ok := roundTripped[1]["enableConstructDelta"].(bool); !ok || got != false {
		t.Errorf("enableConstructDelta: false dropped on round-trip: %#v", roundTripped[1])
	}
	if val, exists := roundTripped[2]["attributeValue"]; !exists || val != nil {
		t.Errorf("attributeValue: null not preserved: %#v", roundTripped[2])
	}
	if roundTripped[6]["itemId"] != "item-9" {
		t.Errorf("expected struct field itemId to override Extra, got %#v", roundTripped[6]["itemId"])
	}
	if roundTripped[6]["customScalar"] != float64(123) {
		t.Errorf("expected customScalar preserved, got %#v", roundTripped[6]["customScalar"])
	}
	customObj, ok := roundTripped[6]["customObj"].(map[string]any)
	if !ok || customObj["nested"] != true {
		t.Errorf("expected customObj preserved, got %#v", roundTripped[6]["customObj"])
	}
}

func TestProfileNotificationEdgeCases(t *testing.T) {
	input := `{
		"type": "giftReceived",
		"primary": false,
		"client_request_id": "req-1",
		"senderId": "sender-42",
		"lootResult": {
			"items": [
				{
					"itemType": "AthenaDance:EID_Test",
					"itemGuid": "guid-9",
					"itemProfile": "athena",
					"quantity": 1,
					"attributes": {"gifted": true}
				},
				{
					"itemType": "Token:test",
					"itemGuid": "guid-10",
					"itemProfile": "common_core",
					"quantity": 2
				}
			]
		}
	}`

	var notif mcp.ProfileNotification
	if err := json.Unmarshal([]byte(input), &notif); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	// Mutate known struct fields and verify MarshalJSON preserves both mutations and extra fields.
	notif.Type = "giftClaimed"
	notif.Primary = true
	notif.ClientRequestID = "req-2"

	marshaled, err := json.Marshal(notif)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(marshaled, &raw); err != nil {
		t.Fatalf("re-unmarshal failed: %v", err)
	}
	if raw["type"] != "giftClaimed" || raw["primary"] != true || raw["client_request_id"] != "req-2" {
		t.Errorf("struct mutations not reflected in marshaled JSON: %#v", raw)
	}
	if raw["senderId"] != "sender-42" {
		t.Errorf("extra field senderId lost on marshal: %#v", raw)
	}

	// LootResult helper and omitempty on LootItem.Attributes.
	loot, err := notif.LootResult()
	if err != nil {
		t.Fatalf("LootResult failed: %v", err)
	}
	if len(loot.Items) != 2 || loot.Items[0].ItemGUID != "guid-9" || loot.Items[0].ItemProfile != mcp.ProfileIDAthena {
		t.Fatalf("unexpected loot result: %+v", loot)
	}
	lootJSON, err := json.Marshal(loot)
	if err != nil {
		t.Fatalf("loot Marshal failed: %v", err)
	}
	if strings.Count(string(lootJSON), `"attributes"`) != 1 {
		t.Errorf("expected second LootItem without attributes to omit it, got %s", lootJSON)
	}

	// Construct in Go -> SetField / Encode / Decode / DeleteField.
	constructed := mcp.ProfileNotification{
		Type:    "custom",
		Primary: true,
	}
	if err := constructed.SetField("client_request_id", "req-constructed"); err != nil {
		t.Fatalf("SetField known key failed: %v", err)
	}
	if constructed.ClientRequestID != "req-constructed" {
		t.Errorf("SetField did not sync ClientRequestID: %q", constructed.ClientRequestID)
	}
	if err := constructed.SetField("count", 5); err != nil {
		t.Fatalf("SetField extra key failed: %v", err)
	}
	if !constructed.HasField("count") || !constructed.HasField("client_request_id") {
		t.Errorf("HasField failed on constructed notification")
	}

	var decoded struct {
		Type            string `json:"type"`
		Primary         bool   `json:"primary"`
		ClientRequestID string `json:"client_request_id"`
		Count           int    `json:"count"`
	}
	if err := constructed.Decode(&decoded); err != nil {
		t.Fatalf("Decode on constructed notification failed: %v", err)
	}
	if decoded.Count != 5 || decoded.ClientRequestID != "req-constructed" || !decoded.Primary {
		t.Fatalf("unexpected decoded struct: %+v", decoded)
	}

	constructed.DeleteField("count")
	constructed.DeleteField("client_request_id")
	if constructed.HasField("count") || constructed.HasField("client_request_id") {
		t.Errorf("DeleteField failed to clear fields")
	}

	var missing string
	if err := constructed.GetField("missing_key", &missing); !errors.Is(err, mcp.ErrFieldNotFound) {
		t.Errorf("expected ErrFieldNotFound, got %v", err)
	}

	var encoded mcp.ProfileNotification
	if err := encoded.Encode(struct {
		Type    string `json:"type"`
		Primary bool   `json:"primary"`
		Extra   string `json:"extra"`
	}{Type: "encoded", Primary: true, Extra: "ok"}); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	var extraVal string
	if err := encoded.GetField("extra", &extraVal); err != nil || extraVal != "ok" {
		t.Errorf("expected extra='ok', got %q (err=%v)", extraVal, err)
	}
}

func TestAttributesAndValueReceivers(t *testing.T) {
	var a mcp.Attributes
	if err := json.Unmarshal([]byte("null"), &a); err != nil {
		t.Fatalf("Unmarshal null failed: %v", err)
	}
	if !a.IsEmpty() {
		t.Errorf("expected null Attributes to be empty")
	}

	var parsed map[string]any
	if err := a.Read(&parsed); err != nil {
		t.Fatalf("Read on empty Attributes failed: %v", err)
	}
	if len(parsed) != 0 {
		t.Errorf("expected empty map, got %v", parsed)
	}

	var s string
	if err := a.Get("missing", &s); !errors.Is(err, mcp.ErrAttributeNotFound) {
		t.Errorf("expected ErrAttributeNotFound, got %v", err)
	}

	if err := a.Set("level", 10); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if err := a.SetRaw("variants", json.RawMessage(`[{"channel":"Parts"}]`)); err != nil {
		t.Fatalf("SetRaw failed: %v", err)
	}
	if err := a.Merge(struct {
		Level    int  `json:"level"`
		Favorite bool `json:"favorite"`
	}{Level: 12, Favorite: true}); err != nil {
		t.Fatalf("Merge failed: %v", err)
	}

	keys, err := a.Keys()
	if err != nil {
		t.Fatalf("Keys failed: %v", err)
	}
	if strings.Join(keys, ",") != "favorite,level,variants" {
		t.Errorf("unexpected keys: %v", keys)
	}
	if !a.Has("variants") {
		t.Errorf("expected Merge to preserve unmodeled 'variants' key")
	}

	if err := a.Delete("variants"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if a.Has("variants") {
		t.Errorf("expected 'variants' to be deleted")
	}

	// Verify value-receiver calls work directly on non-addressable map index expressions.
	entry := mcp.ProfileChangeProfileEntry{
		Items: map[string]mcp.ProfileItem{
			"skin-1": {
				TemplateID: "AthenaCharacter:CID_001",
				Attributes: mcp.Attributes(`{"item_seen":true,"level":3}`),
				Quantity:   1,
			},
		},
	}

	var seen bool
	if err := entry.Items["skin-1"].GetAttribute("item_seen", &seen); err != nil || !seen {
		t.Errorf("direct map-index GetAttribute failed: seen=%v err=%v", seen, err)
	}
	var itemAttrs struct {
		Level int `json:"level"`
	}
	if err := entry.Items["skin-1"].ReadAttributes(&itemAttrs); err != nil || itemAttrs.Level != 3 {
		t.Errorf("direct map-index ReadAttributes failed: %+v err=%v", itemAttrs, err)
	}
}

func TestTimestampParsingAndOmitzero(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantZero bool
		wantUTC  string
	}{
		{name: "rfc3339nano", input: `"2025-02-03T04:05:06.123456Z"`, wantUTC: "2025-02-03T04:05:06.123456Z"},
		{name: "empty_string", input: `""`, wantZero: true},
		{name: "null", input: `null`, wantZero: true},
		{name: "plus0000", input: `"2025-02-03T04:05:06.500+0000"`, wantUTC: "2025-02-03T04:05:06.5Z"},
		{name: "no_timezone", input: `"2025-02-03T04:05:06"`, wantUTC: "2025-02-03T04:05:06Z"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var ts mcp.Timestamp
			if err := json.Unmarshal([]byte(tc.input), &ts); err != nil {
				t.Fatalf("Unmarshal(%s) failed: %v", tc.input, err)
			}
			if tc.wantZero {
				if !ts.IsZero() {
					t.Fatalf("expected zero timestamp, got %v", ts)
				}
				return
			}
			got := ts.UTC().Format(time.RFC3339Nano)
			if got != tc.wantUTC {
				t.Errorf("got %s, want %s", got, tc.wantUTC)
			}
		})
	}

	var invalid mcp.Timestamp
	if err := json.Unmarshal([]byte(`"not-a-timestamp"`), &invalid); err == nil {
		t.Errorf("expected error for invalid timestamp")
	}

	// Verify omitzero omits zero Timestamp fields on Profile and ProfileChangeProfileEntry.
	b, err := json.Marshal(mcp.Profile{})
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	s := string(b)
	for _, omitted := range []string{"creationTime", "serverTime", "profileLockExpiration"} {
		if strings.Contains(s, omitted) {
			t.Errorf("expected zero %s to be omitted, got %s", omitted, s)
		}
	}
}

func TestApplyChangeUpdateResponseLifecycle(t *testing.T) {
	initial := &mcp.ProfileChangeProfileEntry{
		AccountID: "acc-1",
		ProfileID: mcp.ProfileIDAthena,
		RVN:       1,
		Stats: mcp.ProfileStats{
			Attributes: mcp.Attributes(`{"level":1}`),
		},
		Items: map[string]mcp.ProfileItem{
			"old-item": {
				TemplateID: "AthenaCharacter:CID_Old",
				Quantity:   1,
			},
		},
	}

	fullResp := mcp.Profile{
		ProfileUpdate: mcp.ProfileUpdate{
			ProfileRevision:        10,
			ProfileID:              mcp.ProfileIDAthena,
			ProfileCommandRevision: 5,
			ProfileChanges: []mcp.ProfileChange{
				mcp.NewFullProfileUpdateChange(initial),
			},
		},
		ServerTime: mcp.NewTimestamp(time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC)),
	}

	// FullProfile() extraction & independent clone check.
	extracted, ok := fullResp.FullProfile()
	if !ok || extracted.AccountID != "acc-1" {
		t.Fatalf("FullProfile failed: ok=%v extracted=%+v", ok, extracted)
	}

	var snapshot mcp.ProfileSnapshot
	if err := snapshot.ApplyResponse(fullResp); err != nil {
		t.Fatalf("ApplyResponse(full) failed: %v", err)
	}

	// Mutating snapshot must not alias initial.
	snapshot.SetItem("extra", mcp.ProfileItem{TemplateID: "AthenaPickaxe:Pick_1", Quantity: 1})
	if _, exists := initial.GetItem("extra"); exists {
		t.Fatalf("snapshot aliased initial ProfileChangeProfileEntry")
	}

	// Delta lifecycle: itemAdded -> itemQuantityChanged(0) -> itemAttrChanged -> statModified -> itemRemoved.
	attrChange, err := mcp.NewItemAttrChangedChange("consumable-1", "favorite", true)
	if err != nil {
		t.Fatalf("NewItemAttrChangedChange failed: %v", err)
	}
	statChange, err := mcp.NewStatModifiedChange("level", 99)
	if err != nil {
		t.Fatalf("NewStatModifiedChange failed: %v", err)
	}

	deltaResp := mcp.Profile{
		ProfileUpdate: mcp.ProfileUpdate{
			ProfileRevision:        2,
			ProfileID:              mcp.ProfileIDCommonCore,
			ProfileCommandRevision: 1,
		},
		ServerTime: mcp.NewTimestamp(time.Date(2025, 6, 1, 11, 0, 0, 0, time.UTC)),
		MultiUpdate: []mcp.ProfileUpdate{
			{
				ProfileRevision:        11,
				ProfileID:              mcp.ProfileIDAthena,
				ProfileCommandRevision: 6,
				ProfileChanges: []mcp.ProfileChange{
					mcp.NewItemAddedChange("consumable-1", &mcp.ProfileItem{
						TemplateID: "AthenaCharacter:CID_New",
						Attributes: mcp.Attributes(`{"item_seen":false}`),
						Quantity:   3,
					}),
					mcp.NewItemQuantityChangedChange("consumable-1", 0),
					attrChange,
					statChange,
					mcp.NewItemRemovedChange("old-item"),
					mcp.NewItemRemovedChange("extra"),
				},
			},
		},
	}

	if err := snapshot.ApplyResponse(deltaResp); err != nil {
		t.Fatalf("ApplyResponse(delta) failed: %v", err)
	}

	if snapshot.RVN != 11 || snapshot.CommandRevision != 6 {
		t.Errorf("unexpected revisions: rvn=%d cmd=%d", snapshot.RVN, snapshot.CommandRevision)
	}
	if !snapshot.Updated.Time.Equal(deltaResp.ServerTime.Time) {
		t.Errorf("expected Updated=%v, got %v", deltaResp.ServerTime, snapshot.Updated)
	}
	if _, exists := snapshot.GetItem("old-item"); exists {
		t.Errorf("expected old-item to be removed")
	}

	item, exists := snapshot.GetItem("consumable-1")
	if !exists {
		t.Fatalf("expected consumable-1 to exist")
	}
	if item.Quantity != 0 {
		t.Errorf("expected quantity=0, got %d", item.Quantity)
	}
	fav, err := mcp.GetAttribute[bool](item.Attributes, "favorite")
	if err != nil || !fav {
		t.Errorf("expected favorite=true, got %v (err=%v)", fav, err)
	}
	lvl, err := mcp.GetAttribute[int](snapshot.Stats.Attributes, "level")
	if err != nil || lvl != 99 {
		t.Errorf("expected level=99, got %d (err=%v)", lvl, err)
	}

	byExact := snapshot.FindItemsByTemplate("AthenaCharacter:CID_New")
	if len(byExact) != 1 {
		t.Errorf("FindItemsByTemplate expected 1, got %d", len(byExact))
	}
	byPrefix := snapshot.FindItemsByTemplatePrefix("AthenaCharacter:")
	if len(byPrefix) != 1 {
		t.Errorf("FindItemsByTemplatePrefix expected 1, got %d", len(byPrefix))
	}

	if _, found := deltaResp.FindUpdate(mcp.ProfileIDAthena); !found {
		t.Errorf("FindUpdate(athena) should succeed")
	}
	if len(deltaResp.AllUpdates()) != 2 {
		t.Errorf("AllUpdates expected 2, got %d", len(deltaResp.AllUpdates()))
	}

	// Error paths.
	err = snapshot.ApplyChange(mcp.NewItemQuantityChangedChange("missing", 5))
	if !errors.Is(err, mcp.ErrItemNotFound) {
		t.Errorf("expected ErrItemNotFound, got %v", err)
	}
	err = snapshot.ApplyChange(mcp.ProfileChange{ChangeType: "unknownType"})
	if !errors.Is(err, mcp.ErrUnsupportedChangeType) {
		t.Errorf("expected ErrUnsupportedChangeType, got %v", err)
	}
	otherSnap := mcp.ProfileSnapshot{ProfileID: mcp.ProfileIDCampaign}
	err = otherSnap.ApplyResponse(deltaResp)
	if !errors.Is(err, mcp.ErrProfileSnapshotNotFound) {
		t.Errorf("expected ErrProfileSnapshotNotFound, got %v", err)
	}
}

func TestGenericDecodeHelpers(t *testing.T) {
	attrs := mcp.Attributes(`{"accountLevel": 250, "pinned_quest": "q-1"}`)

	type athenaStats struct {
		AccountLevel int    `json:"accountLevel"`
		PinnedQuest  string `json:"pinned_quest"`
	}
	decoded, err := mcp.DecodeAttributes[athenaStats](attrs)
	if err != nil {
		t.Fatalf("DecodeAttributes failed: %v", err)
	}
	if decoded.AccountLevel != 250 || decoded.PinnedQuest != "q-1" {
		t.Fatalf("unexpected decoded stats: %+v", decoded)
	}

	lvl, err := mcp.GetAttribute[int](attrs, "accountLevel")
	if err != nil || lvl != 250 {
		t.Fatalf("GetAttribute failed: lvl=%d err=%v", lvl, err)
	}

	var notif mcp.ProfileNotification
	if err := json.Unmarshal([]byte(`{"type":"reward","primary":true,"rewardTier":4}`), &notif); err != nil {
		t.Fatalf("notif unmarshal failed: %v", err)
	}
	type rewardNotif struct {
		Type       string `json:"type"`
		Primary    bool   `json:"primary"`
		RewardTier int    `json:"rewardTier"`
	}
	rn, err := mcp.DecodeNotification[rewardNotif](notif)
	if err != nil || rn.RewardTier != 4 || rn.Type != "reward" {
		t.Fatalf("DecodeNotification failed: %+v err=%v", rn, err)
	}

	statCh, err := mcp.NewStatModifiedChange("xp", 12345)
	if err != nil {
		t.Fatalf("NewStatModifiedChange failed: %v", err)
	}
	xp, err := mcp.DecodeChangeValue[int](statCh)
	if err != nil || xp != 12345 {
		t.Fatalf("DecodeChangeValue failed: xp=%d err=%v", xp, err)
	}

	attrCh, err := mcp.NewItemAttrChangedChange("i-1", "variants", []string{"v1", "v2"})
	if err != nil {
		t.Fatalf("NewItemAttrChangedChange failed: %v", err)
	}
	variants, err := mcp.DecodeChangeAttributeValue[[]string](attrCh)
	if err != nil || len(variants) != 2 || variants[1] != "v2" {
		t.Fatalf("DecodeChangeAttributeValue failed: %v err=%v", variants, err)
	}
}
