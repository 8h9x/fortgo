package mcp

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"time"
)

// timeFormat is how the backend encodes timestamps, which are always in UTC.
const timeFormat = "2006-01-02T15:04:05.000Z"

// decodeOptions behave like [json.Unmarshal], except that a timestamp that was
// never set, which the backend may represent as "min" or an empty string,
// results in a nil *time.Time instead of an error.
var decodeOptions = jsonv2.JoinOptions(
	json.DefaultOptionsV1(),
	jsonv2.WithUnmarshalers(jsonv2.UnmarshalFunc(func(data []byte, t **time.Time) error {
		switch string(data) {
		case `""`, `"min"`:
			*t = nil
			return nil
		default:
			return json.Unmarshal(data, t)
		}
	})),
)

// encodeOptions behave like [json.Marshal], except that the output looks like
// that of the backend: slices and maps that are nil are encoded as empty ones
// instead of null, and timestamps have a precision of milliseconds.
var encodeOptions = jsonv2.JoinOptions(
	json.DefaultOptionsV1(),
	jsonv2.FormatNilSliceAsNull(false),
	jsonv2.FormatNilMapAsNull(false),
	jsonv2.WithMarshalers(jsonv2.MarshalFunc(func(t time.Time) ([]byte, error) {
		return []byte(t.UTC().Format(`"` + timeFormat + `"`)), nil
	})),
)

func marshal(v any) ([]byte, error) {
	return jsonv2.Marshal(v, encodeOptions)
}

func unmarshal(data []byte, v any) error {
	return jsonv2.Unmarshal(data, v, decodeOptions)
}
