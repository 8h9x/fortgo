package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// Attributes stores a JSON object representing profile stats or item attributes,
// deferring schema decoding while supporting lossless key-level reads and updates.
type Attributes json.RawMessage

type ProfileStatsAttributes = Attributes
type ProfileItemAttributes = Attributes

func isEmptyOrNullJSON(data []byte) ([]byte, bool) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return trimmed, true
	}
	return trimmed, false
}

func (a Attributes) MarshalJSON() ([]byte, error) {
	trimmed, empty := isEmptyOrNullJSON(a)
	if empty {
		return []byte("{}"), nil
	}
	if !json.Valid(trimmed) {
		return nil, errors.New("mcp.Attributes: invalid JSON")
	}
	return slices.Clone(trimmed), nil
}

func (a *Attributes) UnmarshalJSON(data []byte) error {
	if a == nil {
		return errors.New("mcp.Attributes: UnmarshalJSON on nil pointer")
	}

	trimmed, empty := isEmptyOrNullJSON(data)
	if empty {
		*a = nil
		return nil
	}
	if !json.Valid(trimmed) {
		return errors.New("mcp.Attributes: invalid JSON")
	}
	if trimmed[0] != '{' {
		return errors.New("mcp.Attributes: expected JSON object")
	}

	*a = slices.Clone(trimmed)
	return nil
}

// IsEmpty reports whether the attributes are unset, null, or an empty JSON object.
func (a Attributes) IsEmpty() bool {
	trimmed, empty := isEmptyOrNullJSON(a)
	if empty {
		return true
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return false
	}
	return len(m) == 0
}

// Clone returns an independent copy of the underlying attribute bytes.
func (a Attributes) Clone() Attributes {
	if a == nil {
		return nil
	}
	return slices.Clone(a)
}

// Raw returns a copy of the underlying JSON bytes, defaulting to "{}" when empty or null.
func (a Attributes) Raw() json.RawMessage {
	trimmed, empty := isEmptyOrNullJSON(a)
	if empty {
		return json.RawMessage("{}")
	}
	return slices.Clone(trimmed)
}

// Read unmarshals the attributes object into v. Empty or null attributes are treated as "{}".
func (a Attributes) Read(v any) error {
	return json.Unmarshal(a.Raw(), v)
}

// Map decodes the attributes into a fresh map of raw JSON values.
func (a Attributes) Map() (map[string]json.RawMessage, error) {
	trimmed, empty := isEmptyOrNullJSON(a)
	if empty {
		return make(map[string]json.RawMessage), nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = make(map[string]json.RawMessage)
	}
	return m, nil
}

// Has reports whether key is present in the attributes object.
func (a Attributes) Has(key string) bool {
	m, err := a.Map()
	if err != nil {
		return false
	}
	_, ok := m[key]
	return ok
}

// Keys returns the sorted list of attribute keys.
func (a Attributes) Keys() ([]string, error) {
	m, err := a.Map()
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys, nil
}

// GetRaw returns the raw JSON value for key.
func (a Attributes) GetRaw(key string) (json.RawMessage, bool, error) {
	m, err := a.Map()
	if err != nil {
		return nil, false, err
	}
	raw, ok := m[key]
	if !ok {
		return nil, false, nil
	}
	return slices.Clone(raw), true, nil
}

// Get unmarshals the value of key into v, returning ErrAttributeNotFound if missing.
func (a Attributes) Get(key string, v any) error {
	raw, ok, err := a.GetRaw(key)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s", ErrAttributeNotFound, key)
	}
	return json.Unmarshal(raw, v)
}

// Write marshals v and replaces the attributes object.
func (a *Attributes) Write(v any) error {
	if a == nil {
		return errors.New("mcp.Attributes: Write on nil pointer")
	}
	if v == nil {
		*a = Attributes("{}")
		return nil
	}

	encoded, err := json.Marshal(v)
	if err != nil {
		return err
	}
	trimmed, empty := isEmptyOrNullJSON(encoded)
	if empty {
		*a = Attributes("{}")
		return nil
	}
	if trimmed[0] != '{' {
		return errors.New("mcp.Attributes: Write requires a JSON object")
	}

	*a = Attributes(slices.Clone(trimmed))
	return nil
}

// Set marshals value and stores it under key.
func (a *Attributes) Set(key string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return a.SetRaw(key, encoded)
}

// SetRaw stores a raw JSON value under key.
func (a *Attributes) SetRaw(key string, raw json.RawMessage) error {
	if a == nil {
		return errors.New("mcp.Attributes: SetRaw on nil pointer")
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || !json.Valid(trimmed) {
		return errors.New("mcp.Attributes: SetRaw requires valid non-empty JSON")
	}

	m, err := a.Map()
	if err != nil {
		return err
	}
	m[key] = slices.Clone(trimmed)
	return a.Write(m)
}

// Delete removes key from the attributes object.
func (a *Attributes) Delete(key string) error {
	if a == nil {
		return errors.New("mcp.Attributes: Delete on nil pointer")
	}
	if _, empty := isEmptyOrNullJSON(*a); empty {
		return nil
	}
	m, err := a.Map()
	if err != nil {
		return err
	}
	if _, ok := m[key]; !ok {
		return nil
	}
	delete(m, key)
	return a.Write(m)
}

// Merge marshals v as a JSON object and merges its top-level keys into a without removing existing keys.
func (a *Attributes) Merge(v any) error {
	if a == nil {
		return errors.New("mcp.Attributes: Merge on nil pointer")
	}
	if v == nil {
		return nil
	}

	encoded, err := json.Marshal(v)
	if err != nil {
		return err
	}
	trimmed, empty := isEmptyOrNullJSON(encoded)
	if empty {
		return nil
	}
	if trimmed[0] != '{' {
		return errors.New("mcp.Attributes: Merge requires a JSON object")
	}

	var patch map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &patch); err != nil {
		return err
	}
	if len(patch) == 0 {
		return nil
	}

	m, err := a.Map()
	if err != nil {
		return err
	}
	for k, val := range patch {
		m[k] = val
	}
	return a.Write(m)
}

// DecodeAttributes unmarshals a into a value of type T.
func DecodeAttributes[T any](a Attributes) (T, error) {
	var out T
	if err := a.Read(&out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAttribute unmarshals key from a into a value of type T.
func GetAttribute[T any](a Attributes, key string) (T, error) {
	var out T
	if err := a.Get(key, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DecodeNotification unmarshals n into a typed notification struct T.
func DecodeNotification[T any](n ProfileNotification) (T, error) {
	var out T
	if err := n.Decode(&out); err != nil {
		return out, err
	}
	return out, nil
}

// DecodeChangeValue unmarshals c.Value into T.
func DecodeChangeValue[T any](c ProfileChange) (T, error) {
	var out T
	if err := c.DecodeValue(&out); err != nil {
		return out, err
	}
	return out, nil
}

// DecodeChangeAttributeValue unmarshals c.AttributeValue into T.
func DecodeChangeAttributeValue[T any](c ProfileChange) (T, error) {
	var out T
	if err := c.DecodeAttributeValue(&out); err != nil {
		return out, err
	}
	return out, nil
}
