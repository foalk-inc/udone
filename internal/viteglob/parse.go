package viteglob

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/js"
)

// found is one import.meta.glob call in compiled code: where the expression
// starts, and its parentheses.
type found struct{ start, open, end int }

// calls finds the import.meta.glob calls in code with a JavaScript lexer, so
// that strings, template literals, regular expressions and comments that
// spell it are not taken for one.
func calls(code string) []found {
	var out []found
	l := js.NewLexer(parse.NewInputString(code))
	var toks []tok // significant tokens so far, with their offsets
	offset := 0
	for {
		tt, data := l.Next()
		if tt == js.ErrorToken {
			return out
		}
		if tt == js.DivToken || tt == js.DivEqToken {
			if len(toks) == 0 || !endsValue(toks[len(toks)-1].tt) {
				tt, data = l.RegExp()
			}
		}
		start := offset
		offset += len(data)
		switch tt {
		case js.WhitespaceToken, js.LineTerminatorToken, js.CommentToken, js.CommentLineTerminatorToken:
			continue
		}
		toks = append(toks, tok{tt, string(data), start})
		n := len(toks)
		// import . meta . glob (
		if tt == js.OpenParenToken && n >= 6 && toks[n-6].tt == js.ImportToken && toks[n-5].tt == js.DotToken &&
			toks[n-4].text == "meta" && toks[n-3].tt == js.DotToken && toks[n-2].text == "glob" &&
			(n == 6 || toks[n-7].tt != js.DotToken) {
			if end := closing(l, &offset); end >= 0 {
				out = append(out, found{start: toks[n-6].offset, open: start, end: end})
				toks = toks[:0]
			}
		}
	}
}

type tok struct {
	tt     js.TokenType
	text   string
	offset int
}

// endsValue reports whether a / after tt divides rather than starts a
// regular expression: after a name, a number, a string, a template's end,
// or a closing parenthesis or bracket.
func endsValue(tt js.TokenType) bool {
	switch tt {
	case js.NumericToken, js.StringToken, js.TemplateToken, js.TemplateEndToken,
		js.CloseParenToken, js.CloseBracketToken, js.PrivateIdentifierToken:
		return true
	}
	return js.IsIdentifierName(tt) && !js.IsReservedWord(tt) || tt == js.ThisToken || tt == js.SuperToken
}

// closing reads on from just after an opening parenthesis to the one that
// closes it, and returns that one's offset in the code, or -1.
func closing(l *js.Lexer, offset *int) int {
	depth := 1
	var last js.TokenType
	for {
		tt, data := l.Next()
		if tt == js.ErrorToken {
			return -1
		}
		if (tt == js.DivToken || tt == js.DivEqToken) && !endsValue(last) {
			tt, data = l.RegExp()
		}
		at := *offset
		*offset += len(data)
		switch tt {
		case js.WhitespaceToken, js.LineTerminatorToken, js.CommentToken, js.CommentLineTerminatorToken:
			continue
		case js.OpenParenToken, js.OpenBracketToken, js.OpenBraceToken:
			depth++
		case js.CloseParenToken, js.CloseBracketToken, js.CloseBraceToken:
			depth--
			if depth == 0 {
				return at
			}
		}
		last = tt
	}
}

func identPart(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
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
