package ghpkg

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// object is a JSON object that keeps its keys' order, which is meaningful in
// package.json: the conditions of "exports" are tried in order.
type object struct {
	keys   []string
	values map[string]any // string, *object, or json.RawMessage for the rest
}

func (o *object) get(key string) (any, bool) {
	v, ok := o.values[key]
	return v, ok
}

func (o *object) set(key string, value any) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

// setFirst sets key as the first one.
func (o *object) setFirst(key string, value any) {
	if _, ok := o.values[key]; ok {
		o.set(key, value)
		return
	}
	o.keys = append([]string{key}, o.keys...)
	o.values[key] = value
}

// parseOrdered reads JSON text into strings, *object and, for anything
// else, json.RawMessage.
func parseOrdered(text []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(text))
	v, err := readValue(d)
	if err != nil {
		return nil, err
	}
	if d.More() {
		return nil, fmt.Errorf("text after the JSON value")
	}
	return v, nil
}

func readValue(d *json.Decoder) (any, error) {
	var raw json.RawMessage
	if err := d.Decode(&raw); err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	switch {
	case len(trimmed) > 0 && trimmed[0] == '"':
		var s string
		err := json.Unmarshal(trimmed, &s)
		return s, err
	case len(trimmed) > 0 && trimmed[0] == '{':
		inner := json.NewDecoder(bytes.NewReader(trimmed))
		if _, err := inner.Token(); err != nil {
			return nil, err
		}
		o := &object{values: map[string]any{}}
		for inner.More() {
			token, err := inner.Token()
			if err != nil {
				return nil, err
			}
			key, _ := token.(string)
			value, err := readValue(inner)
			if err != nil {
				return nil, err
			}
			o.set(key, value)
		}
		return o, nil
	}
	return raw, nil
}

// encodeOrdered writes v indented by two spaces, as package.json is.
func encodeOrdered(v any) ([]byte, error) {
	var compact bytes.Buffer
	if err := writeValue(&compact, v); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

func writeValue(b *bytes.Buffer, v any) error {
	switch v := v.(type) {
	case *object:
		b.WriteByte('{')
		for i, key := range v.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeString(b, key); err != nil {
				return err
			}
			b.WriteByte(':')
			if err := writeValue(b, v.values[key]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case string:
		return writeString(b, v)
	case json.RawMessage:
		b.Write(v)
	default:
		return fmt.Errorf("unexpected %T", v)
	}
	return nil
}

func writeString(b *bytes.Buffer, s string) error {
	e := json.NewEncoder(b)
	e.SetEscapeHTML(false)
	if err := e.Encode(s); err != nil {
		return err
	}
	b.Truncate(b.Len() - 1) // the newline Encode adds
	return nil
}
