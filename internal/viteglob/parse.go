package viteglob

import (
	"fmt"
	"strconv"
	"strings"
)

// found is one import.meta.glob call in compiled code: where the expression
// starts, and its parentheses.
type found struct{ start, open, end int }

// calls finds the import.meta.glob calls in code, outside strings, template
// literals and comments.
func calls(code string) []found {
	var out []found
	for i := 0; i < len(code); i++ {
		switch c := code[i]; {
		case c == '"' || c == '\'' || c == '`':
			i = skipString(code, i)
		case c == '/' && i+1 < len(code) && code[i+1] == '/':
			for i < len(code) && code[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(code) && code[i+1] == '*':
			end := strings.Index(code[i+2:], "*/")
			if end < 0 {
				return out
			}
			i += end + 3
		case strings.HasPrefix(code[i:], call) && (i == 0 || !identPart(code[i-1])):
			j := i + len(call)
			for j < len(code) && (code[j] == ' ' || code[j] == '\t' || code[j] == '\n' || code[j] == '\r') {
				j++
			}
			if j >= len(code) || code[j] != '(' {
				continue
			}
			end := closing(code, j)
			if end < 0 {
				return out
			}
			out = append(out, found{start: i, open: j, end: end})
			i = end
		}
	}
	return out
}

func identPart(c byte) bool {
	return c == '_' || c == '$' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// skipString is the index of the quote that closes the string opening at i.
func skipString(code string, i int) int {
	q := code[i]
	for j := i + 1; j < len(code); j++ {
		switch code[j] {
		case '\\':
			j++
		case q:
			return j
		}
	}
	return len(code)
}

// closing is the index of the parenthesis that closes the one at open.
func closing(code string, open int) int {
	depth := 0
	for i := open; i < len(code); i++ {
		switch code[i] {
		case '"', '\'', '`':
			i = skipString(code, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// parsed are a call's arguments: its patterns and its options.
type parsed struct {
	patterns []string
	options  map[string]any
}

// parseArgs reads a call's arguments, which must be literals: a string or an
// array of strings, then optionally an object of strings and booleans.
func parseArgs(s string) (parsed, error) {
	p := &lit{s: s}
	var out parsed
	first, err := p.value()
	if err != nil {
		return out, err
	}
	switch v := first.(type) {
	case string:
		out.patterns = []string{v}
	case []any:
		for _, e := range v {
			str, ok := e.(string)
			if !ok {
				return out, fmt.Errorf("the patterns are string literals")
			}
			out.patterns = append(out.patterns, str)
		}
	default:
		return out, fmt.Errorf("the first argument is a string literal, or an array of them")
	}
	if len(out.patterns) == 0 {
		return out, fmt.Errorf("no pattern")
	}
	p.space()
	if p.eat(',') {
		p.space()
		if p.i < len(p.s) {
			o, err := p.value()
			if err != nil {
				return out, err
			}
			m, ok := o.(map[string]any)
			if !ok {
				return out, fmt.Errorf("the second argument is an object literal")
			}
			out.options = m
			p.space()
			p.eat(',')
		}
	}
	p.space()
	if p.i != len(p.s) {
		return out, fmt.Errorf("udone takes literal arguments only")
	}
	return out, nil
}

// lit reads JavaScript literals: strings, booleans, arrays and objects.
type lit struct {
	s string
	i int
}

func (p *lit) space() {
	for p.i < len(p.s) && strings.ContainsRune(" \t\r\n", rune(p.s[p.i])) {
		p.i++
	}
}

func (p *lit) eat(c byte) bool {
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *lit) value() (any, error) {
	p.space()
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("an argument is missing")
	}
	switch c := p.s[p.i]; {
	case c == '"' || c == '\'' || c == '`':
		return p.str()
	case c == '[':
		p.i++
		var arr []any
		for {
			p.space()
			if p.eat(']') {
				return arr, nil
			}
			v, err := p.value()
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
			p.space()
			if !p.eat(',') {
				p.space()
				if !p.eat(']') {
					return nil, fmt.Errorf("udone takes literal arguments only")
				}
				return arr, nil
			}
		}
	case c == '{':
		p.i++
		obj := map[string]any{}
		for {
			p.space()
			if p.eat('}') {
				return obj, nil
			}
			key, err := p.key()
			if err != nil {
				return nil, err
			}
			p.space()
			if !p.eat(':') {
				return nil, fmt.Errorf("udone takes literal arguments only")
			}
			v, err := p.value()
			if err != nil {
				return nil, err
			}
			obj[key] = v
			p.space()
			if !p.eat(',') {
				p.space()
				if !p.eat('}') {
					return nil, fmt.Errorf("udone takes literal arguments only")
				}
				return obj, nil
			}
		}
	case strings.HasPrefix(p.s[p.i:], "true"):
		p.i += 4
		return true, nil
	case strings.HasPrefix(p.s[p.i:], "false"):
		p.i += 5
		return false, nil
	case strings.HasPrefix(p.s[p.i:], "!0"): // as a minifier writes true
		p.i += 2
		return true, nil
	case strings.HasPrefix(p.s[p.i:], "!1"):
		p.i += 2
		return false, nil
	}
	return nil, fmt.Errorf("udone takes literal arguments only")
}

func (p *lit) key() (string, error) {
	if p.i < len(p.s) && (p.s[p.i] == '"' || p.s[p.i] == '\'') {
		return p.str()
	}
	start := p.i
	for p.i < len(p.s) && identPart(p.s[p.i]) && p.s[p.i] != '.' {
		p.i++
	}
	if p.i == start {
		return "", fmt.Errorf("udone takes literal arguments only")
	}
	return p.s[start:p.i], nil
}

func (p *lit) str() (string, error) {
	q := p.s[p.i]
	end := skipString(p.s, p.i)
	if end >= len(p.s) {
		return "", fmt.Errorf("a string is not closed")
	}
	raw := p.s[p.i+1 : end]
	p.i = end + 1
	if q == '`' {
		if strings.Contains(raw, "${") {
			return "", fmt.Errorf("udone takes literal patterns only, not ${...}")
		}
		return raw, nil
	}
	s, err := strconv.Unquote(`"` + strings.ReplaceAll(strings.ReplaceAll(raw, `"`, `\"`), `\'`, `'`) + `"`)
	if err != nil {
		return raw, nil
	}
	return s, nil
}
