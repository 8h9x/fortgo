package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrAttributeNotFound       = errors.New("mcp: attribute not found")
	ErrFieldNotFound           = errors.New("mcp: field not found")
	ErrItemNotFound            = errors.New("mcp: item not found")
	ErrProfileSnapshotNotFound = errors.New("mcp: profile snapshot not found")
	ErrUnsupportedChangeType   = errors.New("mcp: unsupported change type")
)

type ProfileID string

const (
	ProfileIDAthena                    ProfileID = "athena"
	ProfileIDCampaign                  ProfileID = "campaign"
	ProfileIDCommonCore                ProfileID = "common_core"
	ProfileIDCommonPublic              ProfileID = "common_public"
	ProfileIDCreative                  ProfileID = "creative"
	ProfileIDCollections               ProfileID = "collections"
	ProfileIDMetadata                  ProfileID = "metadata"
	ProfileIDOutpost0                  ProfileID = "outpost0"
	ProfileIDTheater0                  ProfileID = "theater0"
	ProfileIDTheater1                  ProfileID = "theater1"
	ProfileIDTheater2                  ProfileID = "theater2"
	ProfileIDCollectionBookPeople0     ProfileID = "collection_book_people0"
	ProfileIDCollectionBookSchematics0 ProfileID = "collection_book_schematics0"
	ProfileIDRecycleBin                ProfileID = "recycle_bin"
	ProfileIDProtoJuno                 ProfileID = "proto_juno"
	ProfileIDProfile0                  ProfileID = "profile0"
)

type ChangeType string

const (
	ChangeTypeFullProfileUpdate   ChangeType = "fullProfileUpdate"
	ChangeTypeItemAdded           ChangeType = "itemAdded"
	ChangeTypeItemRemoved         ChangeType = "itemRemoved"
	ChangeTypeItemQuantityChanged ChangeType = "itemQuantityChanged"
	ChangeTypeItemAttrChanged     ChangeType = "itemAttrChanged"
	ChangeTypeStatModified        ChangeType = "statModified"
)

var timestampLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999-0700",
	"2006-01-02T15:04:05-0700",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
}

// Timestamp wraps time.Time to tolerate empty strings, null, and Epic's non-RFC3339 ISO-8601 variants.
type Timestamp struct {
	time.Time
}

// NewTimestamp constructs a Timestamp from a time.Time value.
func NewTimestamp(t time.Time) Timestamp {
	return Timestamp{Time: t}
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	return t.Time.MarshalJSON()
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	if t == nil {
		return errors.New("mcp.Timestamp: UnmarshalJSON on nil pointer")
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*t = Timestamp{}
		return nil
	}

	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return fmt.Errorf("mcp.Timestamp: %w", err)
	}

	s = strings.TrimSpace(s)
	if s == "" {
		*t = Timestamp{}
		return nil
	}

	for _, layout := range timestampLayouts {
		parsed, err := time.Parse(layout, s)
		if err == nil {
			t.Time = parsed
			return nil
		}
	}

	return fmt.Errorf("mcp.Timestamp: cannot parse %q as timestamp", s)
}
