package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ProfileUpdate represents a single profile's revision and change list inside an MCP response or multiUpdate entry.
type ProfileUpdate struct {
	ProfileRevision            int             `json:"profileRevision"`
	ProfileID                  ProfileID       `json:"profileId"`
	ProfileChangesBaseRevision int             `json:"profileChangesBaseRevision"`
	ProfileChanges             []ProfileChange `json:"profileChanges"`
	ProfileCommandRevision     int             `json:"profileCommandRevision"`
	ProfileLockExpiration      Timestamp       `json:"profileLockExpiration,omitzero"`
}

func (u ProfileUpdate) MarshalJSON() ([]byte, error) {
	type alias ProfileUpdate
	a := alias(u)
	if a.ProfileChanges == nil {
		a.ProfileChanges = []ProfileChange{}
	}
	return json.Marshal(a)
}

// FullProfile returns the last fullProfileUpdate snapshot in ProfileChanges, if present.
func (u ProfileUpdate) FullProfile() (*ProfileChangeProfileEntry, bool) {
	for _, change := range slices.Backward(u.ProfileChanges) {
		if change.ChangeType == ChangeTypeFullProfileUpdate && change.Profile != nil {
			return change.Profile, true
		}
	}
	return nil, false
}

// Profile represents the top-level MCP profile operation response envelope.
type Profile struct {
	ProfileUpdate
	CreationTime    Timestamp             `json:"creationTime,omitzero"`
	ServerTime      Timestamp             `json:"serverTime,omitzero"`
	ResponseVersion int                   `json:"responseVersion"`
	MultiUpdate     []ProfileUpdate       `json:"multiUpdate,omitempty"`
	Notifications   []ProfileNotification `json:"notifications,omitempty"`
}

func (p Profile) MarshalJSON() ([]byte, error) {
	type profileUpdateAlias ProfileUpdate
	u := profileUpdateAlias(p.ProfileUpdate)
	if u.ProfileChanges == nil {
		u.ProfileChanges = []ProfileChange{}
	}

	type profileWire struct {
		profileUpdateAlias
		CreationTime    Timestamp             `json:"creationTime,omitzero"`
		ServerTime      Timestamp             `json:"serverTime,omitzero"`
		ResponseVersion int                   `json:"responseVersion"`
		MultiUpdate     []ProfileUpdate       `json:"multiUpdate,omitempty"`
		Notifications   []ProfileNotification `json:"notifications,omitempty"`
	}

	return json.Marshal(profileWire{
		profileUpdateAlias: u,
		CreationTime:       p.CreationTime,
		ServerTime:         p.ServerTime,
		ResponseVersion:    p.ResponseVersion,
		MultiUpdate:        p.MultiUpdate,
		Notifications:      p.Notifications,
	})
}

// FindUpdate searches the primary update and MultiUpdate for the given profileID.
func (p Profile) FindUpdate(profileID ProfileID) (ProfileUpdate, bool) {
	if p.ProfileID == profileID {
		return p.ProfileUpdate, true
	}
	for _, u := range p.MultiUpdate {
		if u.ProfileID == profileID {
			return u, true
		}
	}
	return ProfileUpdate{}, false
}

// AllUpdates returns the primary ProfileUpdate followed by any MultiUpdate entries.
func (p Profile) AllUpdates() []ProfileUpdate {
	out := make([]ProfileUpdate, 0, 1+len(p.MultiUpdate))
	out = append(out, p.ProfileUpdate)
	out = append(out, p.MultiUpdate...)
	return out
}

// ProfileChange represents a single mutation entry in profileChanges.
type ProfileChange struct {
	ChangeType           ChangeType                 `json:"changeType"`
	EnableConstructDelta *bool                      `json:"enableConstructDelta,omitempty"`
	Profile              *ProfileChangeProfileEntry `json:"profile,omitempty"`
	ItemID               string                     `json:"itemId,omitempty"`
	Item                 *ProfileItem               `json:"item,omitempty"`
	AttributeName        string                     `json:"attributeName,omitempty"`
	AttributeValue       json.RawMessage            `json:"attributeValue,omitempty"`
	Quantity             *int                       `json:"quantity,omitempty"`
	Name                 string                     `json:"name,omitempty"`
	Value                json.RawMessage            `json:"value,omitempty"`
	Extra                map[string]json.RawMessage `json:"-"`
}

var profileChangeKnownKeys = []string{
	"changeType",
	"enableConstructDelta",
	"profile",
	"itemId",
	"item",
	"attributeName",
	"attributeValue",
	"quantity",
	"name",
	"value",
}

func (c *ProfileChange) UnmarshalJSON(data []byte) error {
	if c == nil {
		return errors.New("mcp.ProfileChange: UnmarshalJSON on nil pointer")
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*c = ProfileChange{}
		return nil
	}

	type alias ProfileChange
	var aux alias
	if err := json.Unmarshal(trimmed, &aux); err != nil {
		return err
	}

	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &rawMap); err != nil {
		return err
	}
	for _, k := range profileChangeKnownKeys {
		delete(rawMap, k)
	}
	if len(rawMap) > 0 {
		aux.Extra = rawMap
	} else {
		aux.Extra = nil
	}

	*c = ProfileChange(aux)
	return nil
}

func (c ProfileChange) MarshalJSON() ([]byte, error) {
	type alias ProfileChange
	if len(c.Extra) == 0 {
		return json.Marshal(alias(c))
	}

	knownBytes, err := json.Marshal(alias(c))
	if err != nil {
		return nil, err
	}
	var known map[string]json.RawMessage
	if err := json.Unmarshal(knownBytes, &known); err != nil {
		return nil, err
	}

	out := make(map[string]json.RawMessage, len(c.Extra)+len(known))
	for k, v := range c.Extra {
		out[k] = slices.Clone(v)
	}
	for _, k := range profileChangeKnownKeys {
		delete(out, k)
	}
	maps.Copy(out, known)
	return json.Marshal(out)
}

func NewFullProfileUpdateChange(profile *ProfileChangeProfileEntry) ProfileChange {
	return ProfileChange{
		ChangeType: ChangeTypeFullProfileUpdate,
		Profile:    profile,
	}
}

func NewItemAddedChange(itemID string, item *ProfileItem) ProfileChange {
	return ProfileChange{
		ChangeType: ChangeTypeItemAdded,
		ItemID:     itemID,
		Item:       item,
	}
}

func NewItemRemovedChange(itemID string) ProfileChange {
	return ProfileChange{
		ChangeType: ChangeTypeItemRemoved,
		ItemID:     itemID,
	}
}

func NewItemQuantityChangedChange(itemID string, quantity int) ProfileChange {
	return ProfileChange{
		ChangeType: ChangeTypeItemQuantityChanged,
		ItemID:     itemID,
		Quantity:   &quantity,
	}
}

func NewItemAttrChangedChange(itemID, attributeName string, value any) (ProfileChange, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return ProfileChange{}, err
	}
	return ProfileChange{
		ChangeType:     ChangeTypeItemAttrChanged,
		ItemID:         itemID,
		AttributeName:  attributeName,
		AttributeValue: encoded,
	}, nil
}

func NewStatModifiedChange(name string, value any) (ProfileChange, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return ProfileChange{}, err
	}
	return ProfileChange{
		ChangeType: ChangeTypeStatModified,
		Name:       name,
		Value:      encoded,
	}, nil
}

// DecodeAttributeValue unmarshals AttributeValue into v.
func (c ProfileChange) DecodeAttributeValue(v any) error {
	trimmed := bytes.TrimSpace(c.AttributeValue)
	if len(trimmed) == 0 {
		return errors.New("mcp.ProfileChange: missing attributeValue")
	}
	return json.Unmarshal(trimmed, v)
}

// DecodeValue unmarshals Value into v.
func (c ProfileChange) DecodeValue(v any) error {
	trimmed := bytes.TrimSpace(c.Value)
	if len(trimmed) == 0 {
		return errors.New("mcp.ProfileChange: missing value")
	}
	return json.Unmarshal(trimmed, v)
}

// ProfileSnapshot is an alias for ProfileChangeProfileEntry representing full profile state.
type ProfileSnapshot = ProfileChangeProfileEntry

// ProfileChangeProfileEntry holds a full profile state snapshot (stats, items, metadata).
type ProfileChangeProfileEntry struct {
	Created         Timestamp              `json:"created,omitzero"`
	Updated         Timestamp              `json:"updated,omitzero"`
	RVN             int                    `json:"rvn"`
	WipeNumber      int                    `json:"wipeNumber"`
	AccountID       string                 `json:"accountId"`
	ProfileID       ProfileID              `json:"profileId"`
	Version         string                 `json:"version"` // migrations
	Stats           ProfileStats           `json:"stats"`
	CommandRevision int                    `json:"commandRevision"`
	ID              string                 `json:"_id"`
	Items           map[string]ProfileItem `json:"items"`
}

func (p ProfileChangeProfileEntry) MarshalJSON() ([]byte, error) {
	type alias ProfileChangeProfileEntry
	a := alias(p)
	if a.Items == nil {
		a.Items = map[string]ProfileItem{}
	}
	return json.Marshal(a)
}

// Clone returns an independent deep copy of the profile snapshot.
func (p ProfileChangeProfileEntry) Clone() ProfileChangeProfileEntry {
	cloned := p
	cloned.Stats = ProfileStats{
		Attributes: p.Stats.Attributes.Clone(),
	}
	if p.Items != nil {
		cloned.Items = make(map[string]ProfileItem, len(p.Items))
		for id, item := range p.Items {
			cloned.Items[id] = item.Clone()
		}
	}
	return cloned
}

// GetItem returns the item for itemID if present.
func (p ProfileChangeProfileEntry) GetItem(itemID string) (ProfileItem, bool) {
	if p.Items == nil {
		return ProfileItem{}, false
	}
	item, ok := p.Items[itemID]
	return item, ok
}

// SetItem stores item under itemID, initializing Items if needed.
func (p *ProfileChangeProfileEntry) SetItem(itemID string, item ProfileItem) {
	if p.Items == nil {
		p.Items = make(map[string]ProfileItem)
	}
	p.Items[itemID] = item
}

// DeleteItem removes itemID from Items.
func (p *ProfileChangeProfileEntry) DeleteItem(itemID string) {
	delete(p.Items, itemID)
}

// FindItemsByTemplate returns all items whose TemplateID exactly matches templateID.
func (p ProfileChangeProfileEntry) FindItemsByTemplate(templateID string) map[string]ProfileItem {
	matches := make(map[string]ProfileItem)
	for id, item := range p.Items {
		if item.TemplateID == templateID {
			matches[id] = item
		}
	}
	return matches
}

// FindItemsByTemplatePrefix returns all items whose TemplateID starts with prefix.
func (p ProfileChangeProfileEntry) FindItemsByTemplatePrefix(prefix string) map[string]ProfileItem {
	matches := make(map[string]ProfileItem)
	for id, item := range p.Items {
		if strings.HasPrefix(item.TemplateID, prefix) {
			matches[id] = item
		}
	}
	return matches
}

// ApplyChange applies a single ProfileChange delta onto p.
func (p *ProfileChangeProfileEntry) ApplyChange(change ProfileChange) error {
	if p == nil {
		return errors.New("mcp.ProfileChangeProfileEntry: ApplyChange on nil pointer")
	}

	switch change.ChangeType {
	case ChangeTypeFullProfileUpdate:
		if change.Profile == nil {
			return errors.New("mcp.ProfileChangeProfileEntry: fullProfileUpdate missing profile")
		}
		*p = change.Profile.Clone()
		return nil

	case ChangeTypeItemAdded:
		if change.ItemID == "" || change.Item == nil {
			return errors.New("mcp.ProfileChangeProfileEntry: itemAdded requires itemId and item")
		}
		p.SetItem(change.ItemID, change.Item.Clone())
		return nil

	case ChangeTypeItemRemoved:
		if change.ItemID == "" {
			return errors.New("mcp.ProfileChangeProfileEntry: itemRemoved requires itemId")
		}
		p.DeleteItem(change.ItemID)
		return nil

	case ChangeTypeItemQuantityChanged:
		if change.ItemID == "" || change.Quantity == nil {
			return errors.New("mcp.ProfileChangeProfileEntry: itemQuantityChanged requires itemId and quantity")
		}
		item, ok := p.GetItem(change.ItemID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrItemNotFound, change.ItemID)
		}
		item.Quantity = *change.Quantity
		p.SetItem(change.ItemID, item)
		return nil

	case ChangeTypeItemAttrChanged:
		if change.ItemID == "" || change.AttributeName == "" {
			return errors.New("mcp.ProfileChangeProfileEntry: itemAttrChanged requires itemId and attributeName")
		}
		item, ok := p.GetItem(change.ItemID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrItemNotFound, change.ItemID)
		}
		var err error
		if len(bytes.TrimSpace(change.AttributeValue)) > 0 {
			err = item.Attributes.SetRaw(change.AttributeName, change.AttributeValue)
		} else {
			err = item.Attributes.Delete(change.AttributeName)
		}
		if err != nil {
			return err
		}
		p.SetItem(change.ItemID, item)
		return nil

	case ChangeTypeStatModified:
		if change.Name == "" {
			return errors.New("mcp.ProfileChangeProfileEntry: statModified requires name")
		}
		if len(bytes.TrimSpace(change.Value)) > 0 {
			return p.Stats.Attributes.SetRaw(change.Name, change.Value)
		}
		return p.Stats.Attributes.Delete(change.Name)

	default:
		return fmt.Errorf("%w: %s", ErrUnsupportedChangeType, change.ChangeType)
	}
}

// ApplyUpdate applies all changes in update onto p and advances revision metadata.
func (p *ProfileChangeProfileEntry) ApplyUpdate(update ProfileUpdate) error {
	if p == nil {
		return errors.New("mcp.ProfileChangeProfileEntry: ApplyUpdate on nil pointer")
	}

	for _, ch := range update.ProfileChanges {
		if err := p.ApplyChange(ch); err != nil {
			return err
		}
	}
	if update.ProfileRevision != 0 {
		p.RVN = update.ProfileRevision
	}
	if update.ProfileCommandRevision != 0 {
		p.CommandRevision = update.ProfileCommandRevision
	}
	if p.ProfileID == "" && update.ProfileID != "" {
		p.ProfileID = update.ProfileID
	}
	return nil
}

// ApplyResponse locates the matching update in resp (or resp.ProfileUpdate if p.ProfileID is empty)
// and applies it to p.
func (p *ProfileChangeProfileEntry) ApplyResponse(resp Profile) error {
	if p == nil {
		return errors.New("mcp.ProfileChangeProfileEntry: ApplyResponse on nil pointer")
	}

	var update ProfileUpdate
	if p.ProfileID == "" {
		update = resp.ProfileUpdate
	} else {
		var ok bool
		update, ok = resp.FindUpdate(p.ProfileID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrProfileSnapshotNotFound, p.ProfileID)
		}
	}

	if err := p.ApplyUpdate(update); err != nil {
		return err
	}
	if !resp.ServerTime.IsZero() && len(update.ProfileChanges) > 0 {
		p.Updated = resp.ServerTime
	}
	return nil
}

// ProfileStats wraps a profile's stats.attributes JSON object.
type ProfileStats struct {
	Attributes Attributes `json:"attributes"`
}

func (s ProfileStats) ReadAttributes(v any) error {
	return s.Attributes.Read(v)
}

func (s ProfileStats) GetAttribute(key string, v any) error {
	return s.Attributes.Get(key, v)
}

func (s ProfileStats) HasAttribute(key string) bool {
	return s.Attributes.Has(key)
}

func (s *ProfileStats) WriteAttributes(v any) error {
	return s.Attributes.Write(v)
}

func (s *ProfileStats) SetAttribute(key string, value any) error {
	return s.Attributes.Set(key, value)
}

func (s *ProfileStats) DeleteAttribute(key string) error {
	return s.Attributes.Delete(key)
}

func (s *ProfileStats) MergeAttributes(v any) error {
	return s.Attributes.Merge(v)
}

// ProfileItem represents an entry in a profile's items map.
type ProfileItem struct {
	TemplateID string     `json:"templateId"`
	Attributes Attributes `json:"attributes"`
	Quantity   int        `json:"quantity"`
}

func (i ProfileItem) Clone() ProfileItem {
	return ProfileItem{
		TemplateID: i.TemplateID,
		Attributes: i.Attributes.Clone(),
		Quantity:   i.Quantity,
	}
}

func (i ProfileItem) ReadAttributes(v any) error {
	return i.Attributes.Read(v)
}

func (i ProfileItem) GetAttribute(key string, v any) error {
	return i.Attributes.Get(key, v)
}

func (i ProfileItem) HasAttribute(key string) bool {
	return i.Attributes.Has(key)
}

func (i *ProfileItem) WriteAttributes(v any) error {
	return i.Attributes.Write(v)
}

func (i *ProfileItem) SetAttribute(key string, value any) error {
	return i.Attributes.Set(key, value)
}

func (i *ProfileItem) DeleteAttribute(key string) error {
	return i.Attributes.Delete(key)
}

func (i *ProfileItem) MergeAttributes(v any) error {
	return i.Attributes.Merge(v)
}

type ProfileNotificationLootItem struct {
	ItemType    string     `json:"itemType"`
	ItemGUID    string     `json:"itemGuid"`
	ItemProfile ProfileID  `json:"itemProfile"`
	Quantity    int        `json:"quantity"`
	Attributes  Attributes `json:"attributes,omitempty"`
}

type ProfileNotificationLootResult struct {
	Items []ProfileNotificationLootItem `json:"items"`
}

// ProfileNotification represents a notification returned in an MCP response while preserving extra fields.
type ProfileNotification struct {
	Type            string                     `json:"type"`
	Primary         bool                       `json:"primary"`
	ClientRequestID string                     `json:"client_request_id,omitempty"`
	Extra           map[string]json.RawMessage `json:"-"`
}

var profileNotificationKnownKeys = []string{
	"type",
	"primary",
	"client_request_id",
}

func (n *ProfileNotification) UnmarshalJSON(data []byte) error {
	if n == nil {
		return errors.New("mcp.ProfileNotification: UnmarshalJSON on nil pointer")
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*n = ProfileNotification{}
		return nil
	}

	type alias ProfileNotification
	var aux alias
	if err := json.Unmarshal(trimmed, &aux); err != nil {
		return err
	}

	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &rawMap); err != nil {
		return err
	}
	for _, k := range profileNotificationKnownKeys {
		delete(rawMap, k)
	}
	if len(rawMap) > 0 {
		aux.Extra = rawMap
	} else {
		aux.Extra = nil
	}

	*n = ProfileNotification(aux)
	return nil
}

func (n ProfileNotification) MarshalJSON() ([]byte, error) {
	type alias ProfileNotification
	if len(n.Extra) == 0 {
		return json.Marshal(alias(n))
	}

	knownBytes, err := json.Marshal(alias(n))
	if err != nil {
		return nil, err
	}
	var known map[string]json.RawMessage
	if err := json.Unmarshal(knownBytes, &known); err != nil {
		return nil, err
	}

	out := make(map[string]json.RawMessage, len(n.Extra)+len(known))
	for k, v := range n.Extra {
		out[k] = slices.Clone(v)
	}
	for _, k := range profileNotificationKnownKeys {
		delete(out, k)
	}
	maps.Copy(out, known)
	return json.Marshal(out)
}

// Decode unmarshals the full notification payload into v.
func (n ProfileNotification) Decode(v any) error {
	data, err := n.MarshalJSON()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// Encode marshals v and populates n's known and extra fields from it.
func (n *ProfileNotification) Encode(v any) error {
	if n == nil {
		return errors.New("mcp.ProfileNotification: Encode on nil pointer")
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return n.UnmarshalJSON(data)
}

// HasField reports whether key exists on the notification (known or extra).
func (n ProfileNotification) HasField(key string) bool {
	switch key {
	case "type", "primary":
		return true
	case "client_request_id":
		return n.ClientRequestID != ""
	default:
		_, ok := n.Extra[key]
		return ok
	}
}

// GetField unmarshals a known or extra field by JSON key into v.
func (n ProfileNotification) GetField(key string, v any) error {
	switch key {
	case "type":
		encoded, err := json.Marshal(n.Type)
		if err != nil {
			return err
		}
		return json.Unmarshal(encoded, v)
	case "primary":
		encoded, err := json.Marshal(n.Primary)
		if err != nil {
			return err
		}
		return json.Unmarshal(encoded, v)
	case "client_request_id":
		if n.ClientRequestID == "" {
			return fmt.Errorf("%w: %s", ErrFieldNotFound, key)
		}
		encoded, err := json.Marshal(n.ClientRequestID)
		if err != nil {
			return err
		}
		return json.Unmarshal(encoded, v)
	default:
		raw, ok := n.Extra[key]
		if !ok {
			return fmt.Errorf("%w: %s", ErrFieldNotFound, key)
		}
		return json.Unmarshal(raw, v)
	}
}

// SetField sets a known or extra field on the notification by JSON key.
func (n *ProfileNotification) SetField(key string, value any) error {
	if n == nil {
		return errors.New("mcp.ProfileNotification: SetField on nil pointer")
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}

	switch key {
	case "type":
		var s string
		if err := json.Unmarshal(encoded, &s); err != nil {
			return err
		}
		n.Type = s
		return nil
	case "primary":
		var b bool
		if err := json.Unmarshal(encoded, &b); err != nil {
			return err
		}
		n.Primary = b
		return nil
	case "client_request_id":
		var s string
		if err := json.Unmarshal(encoded, &s); err != nil {
			return err
		}
		n.ClientRequestID = s
		return nil
	default:
		if n.Extra == nil {
			n.Extra = make(map[string]json.RawMessage)
		}
		n.Extra[key] = encoded
		return nil
	}
}

// DeleteField removes an extra field or resets a known field to its zero value.
func (n *ProfileNotification) DeleteField(key string) {
	if n == nil {
		return
	}
	switch key {
	case "type":
		n.Type = ""
	case "primary":
		n.Primary = false
	case "client_request_id":
		n.ClientRequestID = ""
	default:
		delete(n.Extra, key)
	}
}

// LootResult decodes the notification's "lootResult" field if present.
func (n ProfileNotification) LootResult() (*ProfileNotificationLootResult, error) {
	var res ProfileNotificationLootResult
	if err := n.GetField("lootResult", &res); err != nil {
		return nil, err
	}
	return &res, nil
}
