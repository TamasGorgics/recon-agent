package retention

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// RedactedMarker is the only replacement value used by retention redaction.
// It is idempotent: strings already equal to the marker are left unchanged.
const RedactedMarker = "[REDACTED]"

// redactJSON recursively replaces every JSON string value with
// RedactedMarker. Object keys, array lengths and order, numbers (decoded with
// UseNumber so numeric literals round-trip), booleans, and nulls are
// preserved. It returns the original slice unchanged when no string value
// changed, and rejects invalid JSON or trailing data.
func redactJSON(raw []byte) ([]byte, bool, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, false, fmt.Errorf("decode json: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, false, errors.New("decode json: trailing data")
		}
		return nil, false, fmt.Errorf("decode json: %w", err)
	}

	redacted, changed := redactJSONValue(value)
	if !changed {
		return raw, false, nil
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(redacted); err != nil {
		return nil, false, fmt.Errorf("encode redacted json: %w", err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), true, nil
}

func redactJSONValue(value any) (any, bool) {
	switch v := value.(type) {
	case string:
		if v == RedactedMarker {
			return v, false
		}
		return RedactedMarker, true
	case map[string]any:
		changed := false
		for key, child := range v {
			replacement, childChanged := redactJSONValue(child)
			if childChanged {
				v[key] = replacement
				changed = true
			}
		}
		return v, changed
	case []any:
		changed := false
		for i, child := range v {
			replacement, childChanged := redactJSONValue(child)
			if childChanged {
				v[i] = replacement
				changed = true
			}
		}
		return v, changed
	default:
		// json.Number, bool, nil; other values cannot occur from decoding JSON.
		return value, false
	}
}

// redactNullableText returns RedactedMarker for a non-nil string that is not
// already the marker. A nil (SQL NULL) value and the marker itself are left
// unchanged.
func redactNullableText(value *string) (string, bool) {
	if value == nil || *value == RedactedMarker {
		return "", false
	}
	return RedactedMarker, true
}
