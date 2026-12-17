package locker

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNilCollectionsAreSentAsEmpty(t *testing.T) {
	var body string
	client := New(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		data, err := io.ReadAll(r.Body)
		body = string(data)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}")), Request: r}, err
	})}, "")

	tests := []struct {
		payload UpdateActiveLockerLoadoutPayload
		want    string
	}{
		{UpdateActiveLockerLoadoutPayload{}, `{"loadouts":{}}`},
		{
			UpdateActiveLockerLoadoutPayload{Loadouts: map[CosmeticLoadoutSchema]Loadout{
				CosmeticLoadoutSchemaCharacter: {LoadoutSlots: []LoadoutSlot{{SlotTemplate: "slot"}}},
			}},
			`{"loadouts":{"` + string(CosmeticLoadoutSchemaCharacter) + `":{"loadoutSlots":[{"slotTemplate":"slot","itemCustomizations":[]}],"shuffleType":""}}}`,
		},
	}
	for _, tt := range tests {
		if _, err := client.UpdateActiveLoadoutGroup(t.Context(), "account", tt.payload); err != nil {
			t.Fatal(err)
		}
		if body != tt.want {
			t.Errorf("body = %s, want %s", body, tt.want)
		}
	}
}
