package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

var (
	// ErrRevisionMismatch is returned when an update is based on another
	// revision of the profile. The full profile has to be queried again.
	ErrRevisionMismatch = errors.New("mcp: update is based on another revision of the profile")
	// ErrItemNotFound is returned when a change refers to an unknown item.
	ErrItemNotFound = errors.New("mcp: item not found")
	// ErrUnknownChange is returned for changes of an unknown type.
	ErrUnknownChange = errors.New("mcp: unknown change type")
)

// Response is the result of a profile operation.
type Response struct {
	Update
	// MultiUpdate lists the changes to other profiles the operation affected.
	MultiUpdate     []Update       `json:"multiUpdate,omitempty"`
	Notifications   []Notification `json:"notifications,omitempty"`
	ServerTime      time.Time      `json:"serverTime"`
	ResponseVersion int            `json:"responseVersion"`
}

// MarshalJSON implements [json.Marshaler].
func (r Response) MarshalJSON() ([]byte, error) {
	type response Response // without this method
	return marshal(response(r))
}

// Updates returns the changes to all affected profiles.
func (r *Response) Updates() []Update {
	return append([]Update{r.Update}, r.MultiUpdate...)
}

// Update describes how an operation changed a single profile.
// It intentionally does not implement json.Marshaler because it is embedded in [Response].
type Update struct {
	ProfileID       ProfileID `json:"profileId"`
	Revision        int       `json:"profileRevision"`
	BaseRevision    int       `json:"profileChangesBaseRevision"`
	CommandRevision int       `json:"profileCommandRevision"`
	Changes         []Change  `json:"profileChanges"`
}

// Profile returns the full profile, if the update contains it. This is the
// case unless the operation was sent with the profile's current revision.
func (u *Update) Profile() (*Profile, bool) {
	_, profile := u.lastFullProfile()
	return profile, profile != nil
}

func (u *Update) lastFullProfile() (int, *Profile) {
	for i, change := range slices.Backward(u.Changes) {
		if change.Type == ChangeFullProfileUpdate && change.Profile != nil {
			return i, change.Profile
		}
	}
	return -1, nil
}

// ChangeType is the kind of a [Change]. It determines which fields are set.
type ChangeType string

const (
	ChangeFullProfileUpdate   ChangeType = "fullProfileUpdate"   // Profile
	ChangeStatModified        ChangeType = "statModified"        // Name and Value
	ChangeItemAdded           ChangeType = "itemAdded"           // ItemID and Item
	ChangeItemRemoved         ChangeType = "itemRemoved"         // ItemID
	ChangeItemQuantityChanged ChangeType = "itemQuantityChanged" // ItemID and Quantity
	ChangeItemAttrChanged     ChangeType = "itemAttrChanged"     // ItemID, AttributeName and AttributeValue
)

// Change is a single change to a profile.
type Change struct {
	Type           ChangeType      `json:"changeType"`
	Profile        *Profile        `json:"profile,omitempty"`
	Name           string          `json:"name,omitempty"`
	Value          json.RawMessage `json:"value,omitempty"`
	ItemID         string          `json:"itemId,omitempty"`
	Item           *Item           `json:"item,omitempty"`
	Quantity       int             `json:"quantity,omitempty"`
	AttributeName  string          `json:"attributeName,omitempty"`
	AttributeValue json.RawMessage `json:"attributeValue,omitempty"`
}

// MarshalJSON implements [json.Marshaler].
func (c Change) MarshalJSON() ([]byte, error) {
	if c.Type == ChangeItemQuantityChanged {
		// The quantity must not be omitted if it is 0.
		return marshal(struct {
			Type     ChangeType `json:"changeType"`
			ItemID   string     `json:"itemId"`
			Quantity int        `json:"quantity"`
		}{c.Type, c.ItemID, c.Quantity})
	}
	type change Change // without this method
	return marshal(change(c))
}

// NewStatModified returns a change that sets an attribute of the profile.
func NewStatModified(name string, value any) (Change, error) {
	data, err := marshal(value)
	if err != nil {
		return Change{}, fmt.Errorf("mcp: encode attribute %q: %w", name, err)
	}
	return Change{Type: ChangeStatModified, Name: name, Value: data}, nil
}

// NewItemAttrChanged returns a change that sets an attribute of an item.
func NewItemAttrChanged(itemID, name string, value any) (Change, error) {
	data, err := marshal(value)
	if err != nil {
		return Change{}, fmt.Errorf("mcp: encode attribute %q: %w", name, err)
	}
	return Change{Type: ChangeItemAttrChanged, ItemID: itemID, AttributeName: name, AttributeValue: data}, nil
}

// Apply brings the profile up to date. Updates of other profiles are ignored,
// so that every one of [Response.Updates] can be passed. If it fails the
// profile is left unchanged.
func (p *Profile) Apply(update Update) error {
	if update.ProfileID != p.ProfileID {
		return nil
	}

	next := p
	changes := update.Changes
	if i, full := update.lastFullProfile(); full != nil {
		// Everything in front of the full profile is already part of it.
		next, changes = full, changes[i+1:]
	} else if update.BaseRevision != p.Revision {
		return fmt.Errorf("%w: have %d, want %d", ErrRevisionMismatch, p.Revision, update.BaseRevision)
	}

	next = next.Clone()
	for _, change := range changes {
		if err := next.applyChange(change); err != nil {
			return err
		}
	}
	next.Revision = update.Revision
	next.CommandRevision = update.CommandRevision
	*p = *next
	return nil
}

func rawValueOrNull(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage("null")
	}
	return bytes.Clone(raw)
}

func (p *Profile) applyChange(change Change) error {
	switch change.Type {
	case ChangeFullProfileUpdate:
		// Profile.Apply slices past the last ChangeFullProfileUpdate with a
		// non-nil Profile, so any remaining one lacks a profile.
		return errors.New("mcp: full profile update without profile")
	case ChangeStatModified:
		if p.Stats.Attributes == nil {
			p.Stats.Attributes = make(Attributes)
		}
		p.Stats.Attributes[change.Name] = rawValueOrNull(change.Value)
		return nil
	case ChangeItemAdded:
		if change.Item == nil {
			return fmt.Errorf("mcp: change adds item %q without its content", change.ItemID)
		}
		if p.Items == nil {
			p.Items = make(map[string]Item)
		}
		item := *change.Item
		if item.Attributes != nil {
			attrs := make(Attributes, len(item.Attributes))
			for k, v := range item.Attributes {
				attrs[k] = rawValueOrNull(v)
			}
			item.Attributes = attrs
		}
		p.Items[change.ItemID] = item
		return nil
	case ChangeItemRemoved:
		delete(p.Items, change.ItemID)
		return nil
	case ChangeItemQuantityChanged, ChangeItemAttrChanged:
		item, ok := p.Items[change.ItemID]
		if !ok {
			return fmt.Errorf("%w: %s", ErrItemNotFound, change.ItemID)
		}
		if change.Type == ChangeItemQuantityChanged {
			item.Quantity = change.Quantity
		} else {
			if item.Attributes == nil {
				item.Attributes = make(Attributes)
			}
			item.Attributes[change.AttributeName] = rawValueOrNull(change.AttributeValue)
		}
		p.Items[change.ItemID] = item
		return nil
	default:
		return fmt.Errorf("%w: %q", ErrUnknownChange, change.Type)
	}
}
