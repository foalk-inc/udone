package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// node is a JSON value that keeps the order of an object's keys and the text
// of its numbers, so that a combined report reads as the reports it came
// from, and a number taken from one of them is written as it was.
type node struct {
	keys   []string         // an object's keys, in order
	fields map[string]*node // an object's values; nil for any other kind
	items  []*node          // an array's values
	array  bool
	scalar any // string, bool, json.Number or nil
}

func object() *node { return &node{fields: map[string]*node{}} }

func (n *node) isObject() bool { return n.fields != nil }

func (n *node) set(key string, v *node) {
	if _, ok := n.fields[key]; !ok {
		n.keys = append(n.keys, key)
	}
	n.fields[key] = v
}

func (n *node) number() (float64, bool) {
	num, ok := n.scalar.(json.Number)
	if !ok {
		return 0, false
	}
	f, err := num.Float64()
	return f, err == nil
}

// parse reads one JSON value.
func parse(data []byte) (*node, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	n, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("more than one JSON value")
	}
	return n, nil
}

func parseValue(dec *json.Decoder) (*node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		n := object()
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := parseValue(dec)
			if err != nil {
				return nil, err
			}
			n.set(k.(string), v) // an object's keys are strings
		}
		_, err := dec.Token() // the closing brace
		return n, err
	case json.Delim('['):
		n := &node{array: true, items: []*node{}}
		for dec.More() {
			v, err := parseValue(dec)
			if err != nil {
				return nil, err
			}
			n.items = append(n.items, v)
		}
		_, err := dec.Token() // the closing bracket
		return n, err
	}
	return &node{scalar: tok}, nil
}

// encode writes n indented with tabs, as the benchmarks write their reports.
func (n *node) encode() ([]byte, error) {
	var b bytes.Buffer
	if err := n.write(&b, 0); err != nil {
		return nil, err
	}
	b.WriteByte('\n')
	return b.Bytes(), nil
}

func (n *node) write(b *bytes.Buffer, depth int) error {
	indent := func(d int) { b.WriteString("\n" + strings.Repeat("\t", d)) }
	switch {
	case n.isObject():
		if len(n.keys) == 0 {
			b.WriteString("{}")
			return nil
		}
		b.WriteByte('{')
		for i, k := range n.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			indent(depth + 1)
			b.WriteString(strconv.Quote(k) + ": ")
			if err := n.fields[k].write(b, depth+1); err != nil {
				return err
			}
		}
		indent(depth)
		b.WriteByte('}')
	case n.array:
		if len(n.items) == 0 {
			b.WriteString("[]")
			return nil
		}
		b.WriteByte('[')
		for i, v := range n.items {
			if i > 0 {
				b.WriteByte(',')
			}
			indent(depth + 1)
			if err := v.write(b, depth+1); err != nil {
				return err
			}
		}
		indent(depth)
		b.WriteByte(']')
	default:
		data, err := json.Marshal(n.scalar)
		if err != nil {
			return fmt.Errorf("encode %v: %w", n.scalar, err)
		}
		b.Write(data)
	}
	return nil
}
