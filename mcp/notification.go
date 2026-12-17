package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
)

// Notification informs about the outcome of an operation, such as the rewards
// that were granted.
type Notification struct {
	Type            string `json:"type"`
	Primary         bool   `json:"primary"`
	ClientRequestID string `json:"client_request_id,omitempty"`

	// Fields contains everything else, which depends on Type. They are next to
	// the fields above when encoded.
	Fields Attributes `json:"-"`
}

// commonNotification is a Notification without its methods.
type commonNotification Notification

// NewNotification returns a notification with the fields of v, usually a struct
// that is specific to the type. It is the counterpart of [Notification.Decode].
func NewNotification(notificationType string, v any) (Notification, error) {
	fields, err := NewAttributes(v)
	if err != nil {
		return Notification{}, err
	}
	deleteCommonFields(fields)
	return Notification{Type: notificationType, Fields: fields}, nil
}

func deleteCommonFields(fields Attributes) {
	maps.DeleteFunc(fields, func(key string, _ json.RawMessage) bool {
		return strings.EqualFold(key, "type") ||
			strings.EqualFold(key, "primary") ||
			strings.EqualFold(key, "client_request_id")
	})
}

// UnmarshalJSON implements [json.Unmarshaler].
func (n *Notification) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var decoded Notification
	if err := json.Unmarshal(data, (*commonNotification)(&decoded)); err != nil {
		return err
	}
	if err := json.Unmarshal(data, &decoded.Fields); err != nil {
		return err
	}
	deleteCommonFields(decoded.Fields)
	*n = decoded
	return nil
}

// MarshalJSON implements [json.Marshaler].
func (n Notification) MarshalJSON() ([]byte, error) {
	common, err := NewAttributes(commonNotification(n))
	if err != nil {
		return nil, err
	}
	all := maps.Clone(n.Fields)
	if all == nil {
		all = Attributes{}
	}
	deleteCommonFields(all)
	maps.Copy(all, common)
	return marshal(all)
}

// Decode decodes the whole notification into v, usually a pointer to a struct
// with the fields that are specific to its type.
func (n Notification) Decode(v any) error {
	data, err := n.MarshalJSON()
	if err != nil {
		return err
	}
	if err := unmarshal(data, v); err != nil {
		return fmt.Errorf("mcp: decode %q notification: %w", n.Type, err)
	}
	return nil
}

// As decodes the whole notification into a T.
func (n Notification) As[T any]() (T, error) {
	var v T
	err := n.Decode(&v)
	return v, err
}
