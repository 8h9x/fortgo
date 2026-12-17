// Package mcp models the profiles of Epic's MCP (Master Control Program)
// backend, which stores the progress and inventory of players in Fortnite,
// Battle Breakers and other games.
//
// Nothing in this package is specific to a game. Attributes are kept as raw
// JSON, and can be decoded into shapes that are known to the consumer after
// looking at the template ID of an item:
//
//	for id, item := range profile.ItemsOfType("Quest") {
//		quest, err := item.Attributes.As[fortnite.QuestAttributes]()
//		...
//	}
//
// Everything can be encoded as well, for example to implement a backend. See
// [NewItem], [NewAttributes] and [NewNotification].
package mcp

import (
	"bytes"
	"iter"
	"maps"
	"strings"
	"time"
)

// ProfileID names one of the profiles of an account. Games define their own.
type ProfileID string

// Profile is the state of a profile.
type Profile struct {
	ID              string          `json:"_id"`
	AccountID       string          `json:"accountId"`
	ProfileID       ProfileID       `json:"profileId"`
	Revision        int             `json:"rvn"`
	CommandRevision int             `json:"commandRevision"`
	WipeNumber      int             `json:"wipeNumber"`
	Version         string          `json:"version"`
	Created         time.Time       `json:"created"`
	Updated         time.Time       `json:"updated"`
	Stats           Stats           `json:"stats"`
	Items           map[string]Item `json:"items"`
}

// MarshalJSON implements [json.Marshaler].
func (p Profile) MarshalJSON() ([]byte, error) {
	type profile Profile // without this method
	return marshal(profile(p))
}

// Stats holds the attributes of the profile itself.
type Stats struct {
	Attributes Attributes `json:"attributes"`
}

// MarshalJSON implements [json.Marshaler].
func (s Stats) MarshalJSON() ([]byte, error) {
	type stats Stats // without this method
	return marshal(stats(s))
}

// Item is an entry of a profile's inventory. Items are identified by their key
// in [Profile.Items].
type Item struct {
	// TemplateID is the item's type and name, such as "Quest:daily_kills". It
	// determines the shape of Attributes.
	TemplateID string     `json:"templateId"`
	Attributes Attributes `json:"attributes"`
	Quantity   int        `json:"quantity"`
}

// MarshalJSON implements [json.Marshaler].
func (i Item) MarshalJSON() ([]byte, error) {
	type item Item // without this method
	return marshal(item(i))
}

// NewItem returns an item whose attributes are encoded by [NewAttributes].
func NewItem(templateID string, quantity int, attributes any) (Item, error) {
	encoded, err := NewAttributes(attributes)
	if err != nil {
		return Item{}, err
	}
	return Item{TemplateID: templateID, Attributes: encoded, Quantity: quantity}, nil
}

// Type returns the part of the template ID in front of the colon.
func (i Item) Type() string {
	itemType, _ := SplitTemplateID(i.TemplateID)
	return itemType
}

// Name returns the part of the template ID behind the colon.
func (i Item) Name() string {
	_, name := SplitTemplateID(i.TemplateID)
	return name
}

// SplitTemplateID splits a template ID such as "Quest:daily_kills" into its
// type and name. Either is empty if the ID has no colon or nothing on one side.
func SplitTemplateID(templateID string) (itemType, name string) {
	itemType, name, ok := strings.Cut(templateID, ":")
	if !ok {
		return "", templateID
	}
	return itemType, name
}

// ItemsOfType iterates over the items of the given type, ignoring case.
func (p *Profile) ItemsOfType(itemType string) iter.Seq2[string, Item] {
	return func(yield func(string, Item) bool) {
		for id, item := range p.Items {
			if strings.EqualFold(item.Type(), itemType) && !yield(id, item) {
				return
			}
		}
	}
}

func cloneAttributes(attrs Attributes) Attributes {
	if attrs == nil {
		return nil
	}
	cloned := make(Attributes, len(attrs))
	for k, v := range attrs {
		cloned[k] = bytes.Clone(v)
	}
	return cloned
}

// Clone returns a copy of the profile that is not affected by changes applied
// to p.
func (p *Profile) Clone() *Profile {
	if p == nil {
		return nil
	}
	c := *p
	c.Stats.Attributes = cloneAttributes(p.Stats.Attributes)
	c.Items = maps.Clone(p.Items)
	for id, item := range c.Items {
		item.Attributes = cloneAttributes(item.Attributes)
		c.Items[id] = item
	}
	return &c
}
