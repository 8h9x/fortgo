package mcp

import (
	"encoding/json"
	"fmt"
	"time"
)

type Profile struct {
	ProfileRevision            int                   `json:"profileRevision"`
	ProfileID                  string                `json:"profileId"`
	ProfileChangesBaseRevision int                   `json:"profileChangesBaseRevision"`
	ProfileChanges             []ProfileChange       `json:"profileChanges"`
	ProfileCommandRevision     int                   `json:"profileCommandRevision"`
	CreationTime               time.Time             `json:"creationTime,omitzero"`
	ServerTime                 time.Time             `json:"serverTime"`
	ResponseVersion            int                   `json:"responseVersion"`
	ProfileLockExpiration      time.Time             `json:"profileLockExpiration,omitzero"`
	MultiUpdate                []Profile             `json:"multiUpdate,omitempty"`
	Notifications              []ProfileNotification `json:"notifications,omitempty"`
}

type ProfileChange struct {
	ChangeType           string                     `json:"changeType"`
	EnableConstructDelta bool                       `json:"enableConstructDelta,omitempty"`
	Profile              *ProfileChangeProfileEntry `json:"profile,omitempty"`
	ItemID               string                     `json:"itemId,omitempty"`
	Item                 *ProfileItem               `json:"item,omitempty"`
	AttributeName        string                     `json:"attributeName,omitempty"`
	AttributeValue       json.RawMessage            `json:"attributeValue,omitempty"`
	Quantity             int                        `json:"quantity,omitempty"`
	Name                 string                     `json:"name,omitempty"`
	Value                json.RawMessage            `json:"value,omitempty"`
}

type ProfileChangeProfileEntry struct {
	Created         time.Time              `json:"created"`
	Updated         time.Time              `json:"updated"`
	RVN             int                    `json:"rvn"`
	WipeNumber      int                    `json:"wipeNumber"`
	AccountID       string                 `json:"accountId"`
	ProfileID       string                 `json:"profileId"`
	Version         string                 `json:"version"` // migrations
	Stats           ProfileStats           `json:"stats"`
	CommandRevision int                    `json:"commandRevision"`
	ID              string                 `json:"_id"`
	Items           map[string]ProfileItem `json:"items"`
}

type ProfileStatsAttributes = json.RawMessage

type ProfileStats struct {
	Attributes ProfileStatsAttributes `json:"attributes"`
}

func (i *ProfileStats) ReadAttributes(v any) error {
	return json.Unmarshal(i.Attributes, v)
}

func (i *ProfileStats) WriteAttributes(v any) error {
	attrs, err := json.Marshal(v)
	if err != nil {
		return err
	}
	i.Attributes = attrs
	return nil
}

func (i *ProfileItem) GetAttribute(key string, v any) error {
	var m map[string]json.RawMessage
	if err := i.ReadAttributes(&m); err != nil {
		return err
	}
	raw, ok := m[key]
	if !ok {
		return fmt.Errorf("attribute %q not found", key)
	}
	return json.Unmarshal(raw, v)
}

func (i *ProfileItem) SetAttribute(key string, value any) error {
	var m map[string]json.RawMessage
	if len(i.Attributes) > 0 {
		if err := i.ReadAttributes(&m); err != nil {
			return err
		}
	}
	if m == nil {
		m = make(map[string]json.RawMessage)
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	m[key] = encoded

	return i.WriteAttributes(m)
}

type ProfileItemAttributes = json.RawMessage

type ProfileItem struct {
	TemplateID string                `json:"templateId"`
	Attributes ProfileItemAttributes `json:"attributes"`
	Quantity   int                   `json:"quantity"`
}

func (i *ProfileItem) ReadAttributes(v any) error {
	return json.Unmarshal(i.Attributes, v)
}

func (i *ProfileItem) WriteAttributes(v any) error {
	attrs, err := json.Marshal(v)
	if err != nil {
		return err
	}
	i.Attributes = attrs
	return nil
}

type ProfileNotificationLootItem struct {
	ItemType    string          `json:"itemType"`
	ItemGuid    string          `json:"itemGuid"`
	ItemProfile string          `json:"itemProfile"`
	Quantity    int             `json:"quantity"`
	Attributes  json.RawMessage `json:"attributes,omitempty"`
}

type ProfileNotification struct {
	Type            string          `json:"type"`
	Primary         bool            `json:"primary"`
	ClientRequestID string          `json:"client_request_id,omitempty"`
	Raw             json.RawMessage `json:"-"`
}

func (n *ProfileNotification) UnmarshalJSON(data []byte) error {
	type alias ProfileNotification
	var aux alias
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*n = ProfileNotification(aux)
	n.Raw = append(json.RawMessage(nil), data...)
	return nil
}

func (n ProfileNotification) MarshalJSON() ([]byte, error) {
	if len(n.Raw) > 0 {
		return n.Raw, nil
	}
	type alias ProfileNotification
	return json.Marshal(alias(n))
}

func (n *ProfileNotification) Decode(v any) error {
	return json.Unmarshal(n.Raw, v)
}
