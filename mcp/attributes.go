package mcp

import (
	"encoding/json"
	"fmt"
)

// Attributes holds the attributes of an item or profile by name. Values are
// kept encoded, because only the consumer knows their shape.
type Attributes map[string]json.RawMessage

// NewAttributes encodes v, usually a struct with a field for each attribute. It
// is the counterpart of [Attributes.Decode]. Slices and maps that are nil are
// encoded as empty ones.
func NewAttributes(v any) (Attributes, error) {
	data, err := marshal(v)
	if err != nil {
		return nil, fmt.Errorf("mcp: encode attributes: %w", err)
	}
	a := Attributes{}
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("mcp: %T does not consist of attributes: %w", v, err)
	}
	if a == nil { // v is nil
		a = Attributes{}
	}
	return a, nil
}

// Set encodes a single attribute. Like any map, a must not be nil.
func (a Attributes) Set(name string, value any) error {
	data, err := marshal(value)
	if err != nil {
		return fmt.Errorf("mcp: encode attribute %q: %w", name, err)
	}
	a[name] = data
	return nil
}

// Decode decodes all attributes into v, usually a pointer to a struct with a
// field for each attribute of interest. The others are ignored. Use *time.Time
// for timestamps, which is nil for those that were never set.
func (a Attributes) Decode(v any) error {
	data, err := marshal(a)
	if err != nil {
		return fmt.Errorf("mcp: encode attributes: %w", err)
	}
	if err := unmarshal(data, v); err != nil {
		return fmt.Errorf("mcp: decode attributes: %w", err)
	}
	return nil
}

// As decodes all attributes into a T.
func (a Attributes) As[T any]() (T, error) {
	var v T
	err := a.Decode(&v)
	return v, err
}

// MarshalJSON implements [json.Marshaler].
func (a Attributes) MarshalJSON() ([]byte, error) {
	type attributes Attributes // without this method
	return marshal(attributes(a))
}

// Get decodes a single attribute into a T. It is the zero value if the
// attribute does not exist.
func (a Attributes) Get[T any](name string) (T, error) {
	var v T
	raw, ok := a[name]
	if !ok || len(raw) == 0 {
		return v, nil
	}
	if err := unmarshal(raw, &v); err != nil {
		return v, fmt.Errorf("mcp: decode attribute %q: %w", name, err)
	}
	return v, nil
}
