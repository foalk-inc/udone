package baseline

import (
	"bytes"
	"sort"
	"strings"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// CSSUses finds where a style sheet uses a feature of CSS that d knows, in
// order:
//
//   - a property, such as "css.properties.container-type", and a keyword of
//     its value, such as "css.properties.display.grid";
//   - an at-rule, such as "css.at-rules.container", and what its prelude
//     names, such as the media feature "css.at-rules.media.prefers-color-scheme",
//     or a descriptor in its block, such as "css.at-rules.font-face.font-display";
//   - a pseudo-class or pseudo-element, such as "css.selectors.has", and
//     nesting's "&", "css.selectors.nesting";
//   - a function, such as "css.types.color.color-mix".
//
// file names the sheet in the uses. A custom property is no use, though a
// function in its value is. With tailwind, the sheet is one Tailwind
// compiles: its at-rules, such as @apply and @theme, are Tailwind's, not
// CSS's, and are no use either, though what their blocks declare is.
func (d *Data) CSSUses(file string, sheet []byte, tailwind bool) []Use {
	return d.cssUses(file, sheet, lineStarts(sheet), 0, len(sheet), false, tailwind)
}

// DeclarationUses finds the uses of CSS in the declarations doc[start:end],
// as a style attribute holds them, at their positions in doc, such as JSX's
// style="display: grid" in a module.
func (d *Data) DeclarationUses(file string, doc []byte, start, end int) []Use {
	return d.cssUses(file, doc, lineStarts(doc), start, end, true, false)
}

// ValueUses finds the uses of CSS in doc[start:end], the value of property
// alone, at their positions in doc, such as "grid" in JSX's
// style={{display: "grid"}}: the keywords of the value, and its functions.
func (d *Data) ValueUses(file string, doc []byte, start, end int, property string) []Use {
	toks := tokenize(bytes.Clone(doc[start:end]))
	for i := range toks {
		toks[i].pos += start
	}
	p := cssParser{data: d, file: file, src: doc, lines: lineStarts(doc), toks: toks, guarded: map[string]int{}}
	p.value(property, "")
	return p.uses
}

// cssUses finds the uses of CSS in doc[start:end], at their positions in doc,
// which starts a line at each of lines: a style sheet, or with declarations,
// what a style attribute holds.
func (d *Data) cssUses(file string, doc []byte, lines []int, start, end int, declarations, tailwind bool) []Use {
	// A copy: tdewolff/parse's lexers may write into what they read.
	toks := tokenize(bytes.Clone(doc[start:end]))
	for i := range toks {
		toks[i].pos += start
	}
	p := cssParser{data: d, file: file, src: doc, lines: lines, toks: toks, tailwind: tailwind, guarded: map[string]int{}}
	p.block(!declarations, "")
	return p.uses
}

type tokenKind int

const (
	tokIdent    tokenKind = iota
	tokFunction           // name(
	tokAtKeyword
	tokHash
	tokString
	tokURL
	tokNumber // a number, percentage or dimension
	tokDelim
	tokSpace
	tokColon
	tokSemicolon
	tokComma
	tokOpen  // ( or [
	tokClose // ) or ]
	tokLeftBrace
	tokRightBrace
)

type token struct {
	kind  tokenKind
	value string // an ident's, a function's or an at-keyword's name, or a dimension's unit, in lower case; a delim's text
	pos   int    // byte offset of the token's start
}

// tokenize splits css into tokens with tdewolff/parse's lexer, which follows
// CSS Syntax Level 3, keeping what CSSUses reads: names, with their offsets.
func tokenize(sheet []byte) []token {
	var toks []token
	l := css.NewLexer(parse.NewInputBytes(sheet))
	for pos := 0; ; {
		tt, data := l.Next()
		if tt == css.ErrorToken {
			return toks // the end, or what cannot be read
		}
		t := token{kind: tokDelim, pos: pos}
		pos += len(data)
		switch tt {
		case css.CommentToken:
			continue
		case css.IdentToken, css.CustomPropertyNameToken:
			t.kind, t.value = tokIdent, strings.ToLower(string(data))
		case css.FunctionToken:
			t.kind, t.value = tokFunction, strings.ToLower(strings.TrimSuffix(string(data), "("))
		case css.AtKeywordToken:
			t.kind, t.value = tokAtKeyword, strings.ToLower(strings.TrimPrefix(string(data), "@"))
		case css.HashToken:
			t.kind = tokHash
		case css.StringToken, css.BadStringToken:
			t.kind = tokString
		case css.URLToken, css.BadURLToken:
			t.kind = tokURL
		case css.DimensionToken:
			t.kind, t.value = tokNumber, strings.ToLower(unit(data))
		case css.NumberToken, css.PercentageToken, css.UnicodeRangeToken:
			t.kind = tokNumber
		case css.WhitespaceToken, css.CDOToken, css.CDCToken:
			t.kind = tokSpace
		case css.ColonToken:
			t.kind = tokColon
		case css.SemicolonToken:
			t.kind = tokSemicolon
		case css.CommaToken:
			t.kind = tokComma
		case css.LeftParenthesisToken, css.LeftBracketToken:
			t.kind = tokOpen
		case css.RightParenthesisToken, css.RightBracketToken:
			t.kind = tokClose
		case css.LeftBraceToken:
			t.kind = tokLeftBrace
		case css.RightBraceToken:
			t.kind = tokRightBrace
		default: // a delim, or a match such as ~=
			t.value = string(data)
		}
		toks = append(toks, t)
	}
}

type cssParser struct {
	data  *Data
	file  string
	src   []byte
	lines []int
	toks  []token
	i     int
	uses  []Use
	// tailwind is whether the sheet is Tailwind's to compile.
	tailwind bool
	// inStyle is whether what is read is in a style rule's block, where a
	// rule is nested, & or not.
	inStyle bool
	// guarded counts, by key, the @supports around what is read that test
	// it: a use of a key with a count is guarded.
	guarded map[string]int
}

// tailwindAtRules are Tailwind 4's own. CSS has an @apply of its own too, a
// proposal that no browser ships.
var tailwindAtRules = map[string]bool{
	"apply": true, "theme": true, "utility": true, "variant": true, "custom-variant": true,
	"source": true, "plugin": true, "config": true, "reference": true, "tailwind": true,
}

// conditional at-rules hold rules, as the sheet does; the block of another,
// such as @font-face, holds its own descriptors.
var conditional = map[string]bool{
	"media": true, "supports": true, "container": true, "layer": true, "scope": true,
	"starting-style": true, "document": true,
}

// block reads rules and declarations up to the end of the block, or of the
// sheet when top. In the block of a descriptor at-rule, such as @font-face,
// a declaration is a descriptor of at.
func (p *cssParser) block(top bool, at string) {
	for p.i < len(p.toks) {
		t := p.toks[p.i]
		switch t.kind {
		case tokSpace, tokSemicolon:
			p.i++
		case tokRightBrace:
			p.i++
			if !top {
				return
			}
		case tokAtKeyword:
			p.atRule()
		default:
			if top || p.ruleAhead() {
				p.rule()
			} else {
				p.declaration(at)
			}
		}
	}
}

// ruleAhead reports whether what starts here is a rule: a "{" comes before
// a ";" or "}", outside parentheses.
func (p *cssParser) ruleAhead() bool {
	depth := 0
	for _, t := range p.toks[p.i:] {
		switch {
		case t.kind == tokOpen || t.kind == tokFunction:
			depth++
		case t.kind == tokClose && depth > 0:
			depth--
		case depth > 0:
		case t.kind == tokLeftBrace:
			return true
		case t.kind == tokSemicolon || t.kind == tokRightBrace:
			return false
		}
	}
	return false
}

func (p *cssParser) atRule() {
	t := p.toks[p.i]
	name := t.value
	if p.tailwind && tailwindAtRules[name] {
		p.skipPrelude()
		return
	}
	p.use(t, "css.at-rules."+name)
	if p.inStyle && conditional[name] {
		// In a style rule, as .a { @media (…) { … } }, it is nested: a
		// browser without nesting drops it.
		p.use(t, "css.selectors.nesting")
	}
	if name == "supports" {
		tested := p.supported()
		for key := range tested {
			p.guarded[key]++
		}
		p.skipPrelude()
		for key := range tested {
			p.guarded[key]--
		}
		return
	}
	p.i++
	ranged := false
	// In (color-gamut: p3), the feature whose value follows the colon.
	var last, feature string
	for p.i < len(p.toks) {
		t := p.toks[p.i]
		switch t.kind {
		case tokSemicolon:
			p.i++
			return
		case tokRightBrace:
			return
		case tokNumber:
			p.unit(t)
		case tokColon:
			feature = last
		case tokOpen, tokClose:
			last, feature = "", ""
		case tokDelim:
			// (width >= 600px): one use for the query, at its first comparison
			if name == "media" && !ranged && (t.value == "<" || t.value == ">" || t.value == "=") {
				p.use(t, "css.at-rules.media.range_syntax")
				ranged = true
			}
		case tokLeftBrace:
			p.i++
			if conditional[name] {
				p.block(false, "")
				return
			}
			// What @keyframes or @font-face holds is not nested in a rule.
			inStyle := p.inStyle
			p.inStyle = false
			blockAt := name
			if name == "position-try" {
				blockAt = ""
			}
			p.block(false, blockAt)
			p.inStyle = inStyle
			return
		case tokIdent, tokFunction:
			switch {
			case t.kind == tokIdent && feature != "":
				p.use(t, "css.at-rules."+name+"."+feature+"."+t.value) // a value of a media feature, such as p3
				feature = ""
			case name != "container" || t.kind == tokFunction:
				p.use(t, "css.at-rules."+name+"."+t.value) // a media feature, layer, style() and so on
			}
			last = t.value
			if t.kind == tokFunction {
				p.function(t)
			}
		}
		p.i++
	}
}

// supported are the keys that the condition of the @supports at p.i tests,
// such as css.properties.display and css.properties.display.grid for
// (display: grid), or css.selectors.has for selector(:has(a)), but for
// those it tests under not.
func (p *cssParser) supported() map[string]bool {
	end := p.i + 1
	for end < len(p.toks) && p.toks[end].kind != tokLeftBrace && p.toks[end].kind != tokSemicolon {
		end++
	}
	cond := p.toks[p.i+1 : end]
	q := cssParser{data: p.data, file: p.file, src: p.src, lines: p.lines}
	keys := map[string]bool{}
	for i := 0; i < len(cond); i++ {
		t := cond[i]
		switch {
		case t.kind == tokIdent && t.value == "not" && i+1 < len(cond):
			i = closing(cond, i+1)
			continue
		case t.kind == tokFunction && t.value == "selector":
			close := closing(cond, i)
			q.toks, q.i = cond[i+1:close], 0
			q.rule()
			i = close
		case t.kind == tokOpen && i+2 < len(cond) && cond[i+1].kind == tokIdent && cond[i+2].kind == tokColon:
			close := closing(cond, i)
			q.toks, q.i = cond[i+1:close], 0
			q.declaration("")
			i = close
		}
	}
	for _, u := range q.uses {
		keys[u.Key] = true
	}
	return keys
}

// closing is the index in toks of what closes the group or function that
// opens at toks[open], or the last index when nothing does.
func closing(toks []token, open int) int {
	depth := 0
	for i := open; i < len(toks); i++ {
		switch toks[i].kind {
		case tokOpen, tokFunction:
			depth++
		case tokClose:
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(toks) - 1
}

// skipPrelude passes over an at-rule's prelude, then reads its block, if any,
// as the sheet is read.
func (p *cssParser) skipPrelude() {
	for p.i++; p.i < len(p.toks); p.i++ {
		switch p.toks[p.i].kind {
		case tokSemicolon:
			p.i++
			return
		case tokRightBrace:
			return
		case tokLeftBrace:
			p.i++
			p.block(false, "")
			return
		}
	}
}

func (p *cssParser) rule() {
	nested := p.inStyle
	if nested {
		p.use(p.toks[p.i], "css.selectors.nesting")
	}
	for p.i < len(p.toks) {
		t := p.toks[p.i]
		switch t.kind {
		case tokLeftBrace:
			p.i++
			inStyle := p.inStyle
			p.inStyle = true
			p.block(false, "")
			p.inStyle = inStyle
			return
		case tokRightBrace:
			return
		case tokDelim:
			if t.value == "&" && !nested { // a nested rule is counted once, above
				p.use(t, "css.selectors.nesting")
			}
		case tokColon:
			next := p.i + 1
			if next < len(p.toks) && p.toks[next].kind == tokColon {
				next++
			}
			if next < len(p.toks) && (p.toks[next].kind == tokIdent || p.toks[next].kind == tokFunction) {
				p.use(t, "css.selectors."+p.toks[next].value)
				p.i = next
			}
		}
		p.i++
	}
}

func (p *cssParser) declaration(at string) {
	t := p.toks[p.i]
	if t.kind != tokIdent {
		p.skipDeclaration()
		return
	}
	if strings.HasPrefix(t.value, "--") {
		p.customProperty()
		return
	}
	property := t.value
	if at != "" {
		p.use(t, "css.at-rules."+at+"."+property)
	} else {
		p.use(t, "css.properties."+property)
	}
	p.i++
	p.value(property, at)
}

// value reads the value of property, up to the end of its declaration: each
// keyword of it is a use, but in a descriptor of the at-rule at.
func (p *cssParser) value(property, at string) {
	for p.i < len(p.toks) {
		v := p.toks[p.i]
		switch v.kind {
		case tokSemicolon:
			p.i++
			return
		case tokRightBrace:
			return
		case tokIdent:
			if at == "" && v.value != "important" {
				p.use(v, "css.properties."+property+"."+v.value)
			}
		case tokFunction:
			p.function(v)
		case tokNumber:
			p.unit(v)
		}
		p.i++
	}
}

// customProperty reads a custom property's declaration, whose value is any
// tokens: only its functions are uses.
func (p *cssParser) customProperty() {
	start := p.i
	p.skipDeclaration()
	for _, t := range p.toks[start:p.i] {
		switch t.kind {
		case tokFunction:
			p.function(t)
		case tokNumber:
			p.unit(t)
		}
	}
}

func (p *cssParser) skipDeclaration() {
	depth := 0
	for ; p.i < len(p.toks); p.i++ {
		switch t := p.toks[p.i]; {
		case t.kind == tokOpen || t.kind == tokFunction || t.kind == tokLeftBrace && depth > 0:
			depth++
		case (t.kind == tokClose || t.kind == tokRightBrace) && depth > 0:
			depth--
		case depth > 0:
		case t.kind == tokSemicolon:
			p.i++
			return
		case t.kind == tokRightBrace:
			return
		}
	}
}

// function records a function of CSS, such as color-mix(), by the key that
// browser-compat-data puts it under among the types.
func (p *cssParser) function(t token) {
	if key, ok := p.data.cssFunctions[t.value]; ok {
		p.use(t, key)
	}
}

// unit records the unit of t, a dimension such as 100dvh, by the key that
// browser-compat-data puts it under among the types. A unit it keys with
// others, such as dvh among the dynamic viewport units, is under theirs.
func (p *cssParser) unit(t token) {
	if key, ok := units[t.value]; ok {
		p.use(t, key)
	}
}

// units are the keys of the units of CSS, by unit in lower case, that
// browser-compat-data keys apart from their type: px and s are not among
// them, as they are as old as their types.
var units = func() map[string]string {
	m := map[string]string{
		"q": "css.types.length.Q", "fr": "css.types.flex",
	}
	for _, u := range []string{"cap", "ch", "em", "ex", "ic", "lh", "rcap", "rch", "rem", "rex", "ric", "rlh", "vb", "vh", "vi", "vmax", "vmin", "vw"} {
		m[u] = "css.types.length." + u
	}
	for prefix, key := range map[string]string{
		"dv": "viewport_percentage_units_dynamic", "lv": "viewport_percentage_units_large",
		"sv": "viewport_percentage_units_small", "cq": "container_query_length_units",
	} {
		for _, u := range []string{"w", "h", "i", "b", "min", "max"} {
			m[prefix+u] = "css.types.length." + key
		}
	}
	for _, u := range []string{"deg", "grad", "rad", "turn"} {
		m[u] = "css.types.angle." + u
	}
	for _, u := range []string{"dpcm", "dpi", "dppx", "x"} {
		m[u] = "css.types.resolution." + u
	}
	return m
}()

// unit is the unit of a dimension token, such as "dvh" of "100dvh": what
// follows its number, as CSS Syntax reads one.
func unit(dimension []byte) string {
	i := 0
	digits := func() {
		for i < len(dimension) && '0' <= dimension[i] && dimension[i] <= '9' {
			i++
		}
	}
	if i < len(dimension) && (dimension[i] == '+' || dimension[i] == '-') {
		i++
	}
	digits()
	if i+1 < len(dimension) && dimension[i] == '.' && '0' <= dimension[i+1] && dimension[i+1] <= '9' {
		i++
		digits()
	}
	if i < len(dimension) && (dimension[i] == 'e' || dimension[i] == 'E') {
		j := i + 1
		if j < len(dimension) && (dimension[j] == '+' || dimension[j] == '-') {
			j++
		}
		if j < len(dimension) && '0' <= dimension[j] && dimension[j] <= '9' {
			i = j
			digits()
		}
	}
	return string(dimension[i:])
}

// use records a use of key at t, if d knows key.
func (p *cssParser) use(t token, key string) {
	s, ok := p.data.Lookup(key)
	if !ok {
		return
	}
	line, col := position(p.src, p.lines, t.pos)
	p.uses = append(p.uses, Use{File: p.file, Line: line, Col: col, Guarded: p.guarded[key] > 0, Status: s})
}

// position is the line and column of offset in src, whose lines start at
// lines, from 1, the column in UTF-16 units as editors count.
func position(src []byte, lines []int, offset int) (int, int) {
	line := sort.SearchInts(lines, offset+1) - 1 // the last start at or before offset
	col := 1
	for _, r := range string(src[lines[line]:offset]) {
		col++
		if r >= 0x10000 {
			col++
		}
	}
	return line + 1, col
}

func lineStarts(src []byte) []int {
	starts := []int{0}
	for i, c := range src {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}
