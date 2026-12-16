package fortnite

import (
	"encoding/json"
	"maps"
	"reflect"
	"testing"
	"time"

	"github.com/8h9x/fortgo/mcp"
)

func TestQuestObjectives(t *testing.T) {
	var item mcp.Item
	err := json.Unmarshal([]byte(`{"templateId": "Quest:test", "attributes": {
		"quest_state": "Active", "item_seen": true, "completion_kills": 3, "completion_wins": 0
	}}`), &item)
	if err != nil {
		t.Fatal(err)
	}

	quest, err := item.Attributes.As[QuestAttributes]()
	if err != nil || quest.State != "Active" || !quest.ItemSeen {
		t.Errorf("quest = %+v, %v", quest, err)
	}
	objectives, err := QuestObjectives(item.Attributes)
	if want := map[string]int{"kills": 3, "wins": 0}; err != nil || !maps.Equal(objectives, want) {
		t.Errorf("objectives = %v, %v", objectives, err)
	}

	// The same item can be built.
	built, err := mcp.NewItem("Quest:test", 1, quest)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetQuestObjectives(built.Attributes, objectives); err != nil {
		t.Fatal(err)
	}
	for name, want := range item.Attributes {
		if got := built.Attributes[name]; string(got) != string(want) {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestPutModularCosmeticLoadoutPayload(t *testing.T) {
	payload := PutModularCosmeticLoadoutPayload{
		LoadoutType: LoadoutTypeWraps,
		PresetID:    2,
		LoadoutData: LoadoutData{Slots: []LoadoutSlot{{SlotTemplate: "slot", EquippedItem: "item"}}},
	}
	data, err := json.Marshal(payload)
	want := `{"loadoutType":"CosmeticLoadout:LoadoutSchema_Wraps","presetId":2,"loadoutData":"{\"slots\":[{\"slot_template\":\"slot\",\"equipped_item\":\"item\"}]}"}`
	if err != nil || string(data) != want {
		t.Errorf("payload = %s, %v", data, err)
	}
	var decoded PutModularCosmeticLoadoutPayload
	if err := json.Unmarshal(data, &decoded); err != nil || !reflect.DeepEqual(decoded, payload) {
		t.Errorf("decoded = %+v, %v", decoded, err)
	}

	// Unmarshaling JSON null is a no-op, and empty loadoutData does not fail.
	if err := json.Unmarshal([]byte("null"), &decoded); err != nil || !reflect.DeepEqual(decoded, payload) {
		t.Errorf("unmarshal null = %+v, %v", decoded, err)
	}
	var empty PutModularCosmeticLoadoutPayload
	if err := json.Unmarshal([]byte(`{"loadoutType":"CosmeticLoadout:LoadoutSchema_Wraps","presetId":1}`), &empty); err != nil || empty.PresetID != 1 {
		t.Errorf("unmarshal empty loadoutData = %+v, %v", empty, err)
	}
}

func TestUnsetTimestamps(t *testing.T) {
	var stats mcp.Stats
	err := json.Unmarshal([]byte(`{"attributes": {
		"undo_timeout": "min",
		"mtx_affiliate_set_time": "",
		"mtx_purchase_history": {"purchases": [
			{"purchaseId": "1", "purchaseDate": "2024-01-02T03:04:05.678Z", "refundDate": null},
			{"purchaseId": "2", "purchaseDate": "min"}
		]},
		"gift_history": {"sentTo": {"friend": "2024-01-02T03:04:05.678Z"}}
	}}`), &stats)
	if err != nil {
		t.Fatal(err)
	}
	got, err := stats.Attributes.As[CommonCoreStats]()
	if err != nil {
		t.Fatal(err)
	}

	want := time.Date(2024, 1, 2, 3, 4, 5, 678e6, time.UTC)
	purchases := got.MtxPurchaseHistory.Purchases
	if len(purchases) != 2 || purchases[0].PurchaseDate == nil || !purchases[0].PurchaseDate.Equal(want) {
		t.Fatalf("purchases = %+v", purchases)
	}
	if sent := got.GiftHistory.SentTo["friend"]; sent == nil || !sent.Equal(want) {
		t.Errorf("sentTo = %v", sent)
	}
	if got.UndoTimeout != nil || got.MtxAffiliateSetTime != nil || got.DailyPurchases.LastInterval != nil ||
		purchases[0].RefundDate != nil || purchases[1].PurchaseDate != nil {
		t.Errorf("unset timestamps are not nil: %+v", got)
	}

	// Anything else that is malformed is still an error.
	stats.Attributes["undo_timeout"] = json.RawMessage(`"yesterday"`)
	if _, err := stats.Attributes.As[CommonCoreStats](); err == nil {
		t.Error("decoding a malformed timestamp did not fail")
	}
}
