package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// deterministic names the numbers that describe what was measured rather
// than how long it took: sizes, counts and settings. They should be the same
// in every replica; when they are not, the combined report still takes their
// median and range, and a warning says so.
var deterministic = map[string]bool{
	"bytes": true, "files": true, "toolBytes": true, "installBytes": true, "installFiles": true,
	"packages": true, "cacheBytes": true, "runs": true, "modules": true, "worktrees": true,
	"edits": true, "rttMs": true, "mbps": true,
}

// latest names the strings that may differ when the replicas end on either
// side of midnight: the combined report keeps the latest.
var latest = map[string]bool{"date": true, "timestamp": true}

// versions names what may differ when runner images roll out to some runners
// before others: the combined report keeps replica 1's, and a warning says so,
// rather than lose the run.
var versions = map[string]bool{"browser": true, "versions": true}

// combiner merges the same report from several replicas of a run.
type combiner struct {
	warnings []string
}

// rangeKey is the key of the range of a number that differs across replicas.
func rangeKey(key string) string { return key + "Range" }

// combine merges vs, one value per replica, found at path under key.
func (c *combiner) combine(path, key string, vs []*node) (*node, error) {
	first := vs[0]
	for i, v := range vs[1:] {
		if kind(v) != kind(first) {
			return nil, fmt.Errorf("%s: %s in replica 1 but %s in replica %d", path, kind(first), kind(v), i+2)
		}
	}
	if versions[key] {
		return c.version(path, vs), nil
	}
	switch {
	case first.isObject():
		if key == "stalled" {
			return sum(path, vs)
		}
		return c.object(path, vs)
	case first.array:
		if key == "samples" {
			return concat(vs), nil
		}
		return c.array(path, vs)
	}
	if _, ok := first.number(); ok {
		return c.numbers(path, key, vs), nil
	}
	for i, v := range vs[1:] {
		if v.scalar == first.scalar {
			continue
		}
		if s, ok := first.scalar.(string); ok && latest[key] {
			if v.scalar.(string) > s { // the same kind as first
				first = v
			}
			continue
		}
		return nil, fmt.Errorf("%s: %v in replica 1 but %v in replica %d", path, first.scalar, v.scalar, i+2)
	}
	return first, nil
}

// object merges objects key by key, in the first one's order. A key one
// replica leaves out takes the zero value of its kind, as Go's omitempty
// leaves it out; a number that differs gets its range beside it.
func (c *combiner) object(path string, vs []*node) (*node, error) {
	var keys []string
	for _, v := range vs {
		for _, k := range v.keys {
			if !slices.Contains(keys, k) {
				keys = append(keys, k)
			}
		}
	}
	out := object()
	for _, k := range keys {
		children := make([]*node, len(vs))
		var present *node
		for i, v := range vs {
			children[i] = v.fields[k]
			if present == nil {
				present = children[i]
			}
		}
		for i, child := range children {
			if child != nil {
				continue
			}
			zero, err := zeroOf(present)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: missing in replica %d: %w", path, k, i+1, err)
			}
			children[i] = zero
		}
		v, err := c.combine(path+"."+k, k, children)
		if err != nil {
			return nil, err
		}
		out.set(k, v)
		if r := spread(children); r != nil {
			out.set(rangeKey(k), r)
		}
	}
	return out, nil
}

// array merges arrays. Rows, objects with strings or booleans that name them,
// are matched by those; samples, numbers or objects with no names, are put
// together; any other array must be the same in every replica.
func (c *combiner) array(path string, vs []*node) (*node, error) {
	var sample *node
	for _, v := range vs {
		if len(v.items) > 0 {
			sample = v.items[0]
			break
		}
	}
	if sample == nil {
		return vs[0], nil
	}
	if _, ok := sample.number(); ok || (sample.isObject() && identity(sample) == "") {
		return concat(vs), nil
	}
	if sample.isObject() {
		return c.rows(path, vs)
	}
	for i, v := range vs[1:] {
		if !slices.EqualFunc(v.items, vs[0].items, func(a, b *node) bool { return a.scalar == b.scalar }) {
			return nil, fmt.Errorf("%s: differs between replica 1 and replica %d", path, i+2)
		}
	}
	return vs[0], nil
}

// rows matches the rows of each replica by their names, and among rows of
// the same names by their order, and merges each match.
func (c *combiner) rows(path string, vs []*node) (*node, error) {
	type row struct {
		name string
		nth  int
	}
	index := make([]map[row]*node, len(vs))
	var order []row
	for i, v := range vs {
		index[i] = map[row]*node{}
		seen := map[string]int{}
		for _, item := range v.items {
			if !item.isObject() {
				return nil, fmt.Errorf("%s: an array of objects and other values", path)
			}
			name := identity(item)
			r := row{name, seen[name]}
			seen[name]++
			index[i][r] = item
			if i == 0 {
				order = append(order, r)
			}
		}
		if len(index[i]) != len(index[0]) {
			return nil, fmt.Errorf("%s: %d rows in replica 1 but %d in replica %d", path, len(index[0]), len(index[i]), i+1)
		}
	}
	out := &node{array: true}
	for _, r := range order {
		matched := make([]*node, len(vs))
		for i := range vs {
			matched[i] = index[i][r]
			if matched[i] == nil {
				return nil, fmt.Errorf("%s: row %s (#%d) missing in replica %d", path, r.name, r.nth+1, i+1)
			}
		}
		v, err := c.combine(fmt.Sprintf("%s[%s]", path, r.name), "", matched)
		if err != nil {
			return nil, err
		}
		out.items = append(out.items, v)
	}
	return out, nil
}

// version is replica 1's value, with a warning when another differs.
func (c *combiner) version(path string, vs []*node) *node {
	want, err := vs[0].encode()
	for i, v := range vs[1:] {
		got, err2 := v.encode()
		if err == nil && err2 == nil && string(got) == string(want) {
			continue
		}
		c.warnings = append(c.warnings, fmt.Sprintf("%s differs between replicas: replica 1 has %s, replica %d %s; keeping replica 1's",
			path, strings.TrimSpace(string(want)), i+2, strings.TrimSpace(string(got))))
	}
	return vs[0]
}

// numbers is the median of vs. A setting or size that differs is warned of.
func (c *combiner) numbers(path, key string, vs []*node) *node {
	if spread(vs) == nil {
		return vs[0]
	}
	if deterministic[key] {
		values := make([]string, len(vs))
		for i, v := range vs {
			values[i] = string(v.scalar.(json.Number))
		}
		c.warnings = append(c.warnings, fmt.Sprintf("%s differs between replicas: %s", path, strings.Join(values, ", ")))
	}
	return median(vs)
}

// median of numbers: the middle one as written, or the mean of the middle two.
func median(vs []*node) *node {
	sorted := slices.SortedFunc(slices.Values(vs), byNumber)
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	a, _ := sorted[mid-1].number()
	b, _ := sorted[mid].number()
	return &node{scalar: json.Number(strconv.FormatFloat((a+b)/2, 'g', -1, 64))}
}

// spread is [min, max] of numbers that are not all the same, and nil for
// anything else.
func spread(vs []*node) *node {
	for _, v := range vs {
		if _, ok := v.number(); !ok {
			return nil
		}
	}
	lo := slices.MinFunc(vs, byNumber)
	hi := slices.MaxFunc(vs, byNumber)
	if byNumber(lo, hi) == 0 {
		return nil
	}
	return &node{array: true, items: []*node{lo, hi}}
}

func byNumber(a, b *node) int {
	x, _ := a.number()
	y, _ := b.number()
	return cmp.Compare(x, y)
}

// sum adds up counts by name, such as the loads each replica left out.
func sum(path string, vs []*node) (*node, error) {
	out := object()
	totals := map[string]float64{}
	for _, v := range vs {
		for _, k := range v.keys {
			n, ok := v.fields[k].number()
			if !ok {
				return nil, fmt.Errorf("%s.%s: not a count", path, k)
			}
			totals[k] += n
			out.set(k, nil)
		}
	}
	for _, k := range out.keys {
		out.fields[k] = &node{scalar: json.Number(strconv.FormatFloat(totals[k], 'g', -1, 64))}
	}
	return out, nil
}

// concat puts the items of every replica together, in replica order.
func concat(vs []*node) *node {
	out := &node{array: true, items: []*node{}}
	for _, v := range vs {
		out.items = append(out.items, v.items...)
	}
	return out
}

// identity names a row by its strings and booleans, which say what was
// measured (a tool, an edit, a protocol, an encoding), in key order. Dates
// and versions are left out: they may differ between replicas.
func identity(n *node) string {
	var parts []string
	for _, k := range n.keys {
		v := n.fields[k]
		switch s := v.scalar.(type) {
		case string:
			if !latest[k] && !versions[k] {
				parts = append(parts, k+"="+s)
			}
		case bool:
			parts = append(parts, k+"="+strconv.FormatBool(s))
		}
	}
	return strings.Join(parts, ",")
}

func kind(n *node) string {
	switch {
	case n.isObject():
		return "an object"
	case n.array:
		return "an array"
	}
	switch n.scalar.(type) {
	case string:
		return "a string"
	case bool:
		return "a boolean"
	case json.Number:
		return "a number"
	}
	return "null"
}

// zeroOf is what Go's omitempty leaves out for a value of n's kind.
func zeroOf(n *node) (*node, error) {
	switch n.scalar.(type) {
	case string:
		return &node{scalar: ""}, nil
	case bool:
		return &node{scalar: false}, nil
	case json.Number:
		return &node{scalar: json.Number("0")}, nil
	}
	if n.array {
		return &node{array: true, items: []*node{}}, nil
	}
	return nil, fmt.Errorf("%s has no zero value", kind(n))
}
