package build

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/foalk-inc/udone/internal/importmap"
)

// minifiedImports reads what importsOf reads of code, from its text alone:
// code must be as bundle writes the app's script, which esbuild bundled with
// every name minified. It returns false where it cannot tell as exactly as
// importsOf, which parses the code again: for an import * as, an import(), a
// re-export or a string that names a module target names, and for a name of
// an import whose value is only written where it may name something else.
//
// The words of the code tell what is done with each name: esbuild, minifying
// a bundle, gives no binding of an inner scope the name of one of the
// module's, such as an import's, so a word outside strings, regular
// expressions and comments, and not after a dot, that is the name of an
// import is that import. Only a word that names something else, such as a
// property of an object literal ({e:1}), a member of a class, or a label, can
// be written as one.
func minifiedImports(code []byte, target func(specifier string) (string, bool)) (map[string]*uses, bool) {
	type binding struct{ module, name string }
	bound := map[string][]binding{} // by local name
	taken := map[string]*uses{}
	read := map[string]*wordReads{}
	ok := scanMinified(string(code), minifiedScan{
		statement: func(clause, quoted string) bool {
			var specifier string
			if json.Unmarshal([]byte(quoted), &specifier) != nil {
				return false
			}
			module, ok := target(specifier)
			if !ok {
				return true
			}
			if taken[module] == nil {
				taken[module] = &uses{}
			}
			for local, name := range importmap.ClauseBindings(clause) {
				if name == importmap.WholeModule {
					return false
				}
				bound[local] = append(bound[local], binding{module: module, name: name})
			}
			return true
		},
		reexport: func(quoted string) bool {
			var specifier string
			if json.Unmarshal([]byte(quoted), &specifier) != nil {
				return false
			}
			_, ok := target(specifier)
			return !ok
		},
		argument: func(contents string) bool {
			_, ok := target(contents)
			return !ok
		},
		word: func(w word) {
			r := read[w.text]
			if r == nil {
				r = &wordReads{}
				read[w.text] = r
			}
			r.note(w)
		},
	})
	if !ok {
		return nil, false
	}
	// A module loaded by its URL runs whole, as importsOf reads it.
	for _, m := range urlReference.FindAllStringSubmatch(string(code), -1) {
		quoted := m[1]
		if strings.HasPrefix(quoted, "'") {
			quoted = quoteJS(strings.Trim(quoted, "'"))
		}
		var specifier string
		if json.Unmarshal([]byte(quoted), &specifier) != nil {
			return nil, false
		}
		if module, ok := target(specifier); ok {
			if taken[module] == nil {
				taken[module] = &uses{}
			}
			taken[module].whole = true
		}
	}
	for local, bindings := range bound {
		r := read[local]
		if r == nil {
			r = &wordReads{}
		}
		if r.value && !r.sure {
			return nil, false
		}
		for _, b := range bindings {
			taken[b.module].add(b.name, r.members, r.value)
		}
	}
	return taken, true
}

// wordReads is what is done with a word of minified code: the members read
// of it, as string of e.string, and whether anything else is done with it,
// and sure if so where the word can only be a binding's name.
type wordReads struct {
	members     []string
	value, sure bool
}

// note notes what is done with w.
func (r *wordReads) note(w word) {
	if w.property || w.before == "break" || w.before == "continue" || w.before == "as" && w.in == objectBrace {
		return // a property, a label, or the name an export clause gives a binding
	}
	if member, ok := strings.CutPrefix(strings.TrimPrefix(w.after, "?"), "."); ok {
		n := 0
		for n < len(member) && identifierByte(member[n]) && (n > 0 || member[n] < '0' || member[n] > '9') {
			n++
		}
		if n > 0 {
			r.members = append(r.members, member[:n])
			return
		}
	}
	r.value = true
	r.sure = r.sure || !w.other()
}

// word is a word of minified code, with what is around it.
type word struct {
	text string
	// property is whether it follows a dot or #, as a property of something.
	property bool
	// before is the word just before it, if the token before it is one, and
	// last the last character before it, other than a space.
	before string
	last   byte
	// in is the kind of the innermost bracket it is in, as scanMinified
	// notes them, and after the code after it.
	in    byte
	after string
}

// other reports whether w may name something other than a binding: a
// property of an object literal or of a pattern, a member of a class, or a
// label.
func (w word) other() bool {
	next := byte(0)
	if after := strings.TrimLeft(w.after, " \n\t\r"); after != "" {
		next = after[0]
	}
	switch {
	case next == ':':
		// A property, or a label, rather than a value after ? or case.
		return w.in == objectBrace || w.in == blockBrace && w.before != "case" && strings.IndexByte("{;})\x00", w.last) >= 0
	case w.in != objectBrace:
		return false
	case w.before == "get" || w.before == "set" || w.before == "static" || w.before == "async" || w.before == "accessor":
		return true
	}
	// A property, a method, a member or a field, at its start.
	return strings.IndexByte("{,;}*", w.last) >= 0 && next != 0 && strings.IndexByte("(=,};", next) >= 0
}

// minifiedScan is what scanMinified calls with each part of the code it
// scans: an import statement, a re-export from a module, the contents of a
// string that starts the arguments of a call, as of import() or require(),
// and a word. Returning false stops the scan.
type minifiedScan struct {
	statement func(clause, quoted string) bool
	reexport  func(quoted string) bool
	argument  func(contents string) bool
	word      func(w word)
}

var (
	// An import statement, from import on, as esbuild writes it, and a
	// re-export from a module.
	importStatement = regexp.MustCompile(`^import\s*(?:([^"'();]*?)\s*from\s*)?("(?:[^"\\\n]|\\.)*")`)
	reexportFrom    = regexp.MustCompile(`^export\s*(?:\*[^"';]*?|\{[^}]*\})\s*from\s*("(?:[^"\\\n]|\\.)*")`)
)

// regexAfter holds the words after which a / starts a regular expression;
// blockAfter those after which a { starts a block; and control those whose
// parenthesis ends where a statement may start.
var (
	regexAfter = map[string]bool{
		"return": true, "typeof": true, "instanceof": true, "in": true, "new": true, "delete": true,
		"void": true, "throw": true, "case": true, "do": true, "else": true, "yield": true,
		"await": true, "extends": true,
	}
	blockAfter = map[string]bool{"else": true, "try": true, "do": true, "finally": true}
	control    = map[string]bool{"if": true, "for": true, "while": true, "with": true}
)

// The kinds of bracket scanMinified notes: a parenthesis, control's or
// another's, a square bracket, and a brace of a block, of an object literal
// or a class, and of a template literal's ${.
const (
	controlParen  = 'c'
	paren         = 'p'
	squareBracket = 's'
	blockBrace    = 'b'
	objectBrace   = 'o'
	templateBrace = 't'
)

// scanMinified scans code that esbuild minified into its import statements,
// re-exports from modules, strings and words, skipping comments and
// regular expressions, and calls scan with each. It returns false if scan
// does, or if the code is not as esbuild writes it: an escape outside a
// string, eval, a string, comment or regular expression that does not end,
// or brackets that do not match.
func scanMinified(text string, scan minifiedScan) bool {
	var open []byte // the brackets open, by kind
	in := func() byte {
		if len(open) == 0 {
			return blockBrace
		}
		return open[len(open)-1]
	}
	closing := func(kind ...byte) (byte, bool) {
		if len(open) == 0 {
			return 0, false
		}
		k := open[len(open)-1]
		open = open[:len(open)-1]
		for _, want := range kind {
			if k == want {
				return k, true
			}
		}
		return k, false
	}
	// lastByte is the last character before i, other than a space.
	lastByte := func(i int) byte {
		if before := strings.TrimRight(text[:i], " \n\t\r"); before != "" {
			return before[len(before)-1]
		}
		return 0
	}
	regex := true // whether a / here starts a regular expression
	before := ""  // the token before, if a word
	for i := 0; i < len(text); {
		c := text[i]
		w := ""
		switch {
		case c == ' ' || c == '\n' || c == '\t' || c == '\r':
			i++
			continue
		case c == '"' || c == '\'':
			end := stringEnd(text, i)
			if end < 0 || lastByte(i) == '(' && !scan.argument(text[i+1:end-1]) {
				return false
			}
			i, regex = end, false
		case c == '`':
			end, inside := templateEnd(text, i+1)
			if end < 0 {
				return false
			}
			if inside {
				open = append(open, templateBrace)
			}
			i, regex = end, inside
		case c == '/' && strings.HasPrefix(text[i:], "//"):
			end := strings.IndexByte(text[i:], '\n')
			if end < 0 {
				end = len(text) - i
			}
			i += end
			continue
		case c == '/' && strings.HasPrefix(text[i:], "/*"):
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				return false
			}
			i += end + 4
			continue
		case c == '/' && regex:
			end := regexEnd(text, i)
			if end < 0 {
				return false
			}
			i, regex = end, false
		case c == '\\':
			return false
		case '0' <= c && c <= '9' || c == '.' && i+1 < len(text) && '0' <= text[i+1] && text[i+1] <= '9':
			i++
			for i < len(text) && (identifierByte(text[i]) || text[i] == '.') {
				i++
			}
			regex = false
		case identifierByte(c):
			end := i
			for end < len(text) && identifierByte(text[end]) {
				end++
			}
			w = text[i:end]
			property := i > 0 && (text[i-1] == '#' || text[i-1] == '.' && !strings.HasSuffix(text[:i], "..."))
			if !property {
				switch w {
				case "import":
					if m := importStatement.FindStringSubmatchIndex(text[i:]); m != nil {
						clause := ""
						if m[2] >= 0 {
							clause = text[i+m[2] : i+m[3]]
						}
						if !scan.statement(clause, text[i+m[4]:i+m[5]]) {
							return false
						}
						i, regex, before = i+m[1], true, ""
						continue
					}
					if next := strings.TrimLeft(text[end:], " "); !strings.HasPrefix(next, "(") && !strings.HasPrefix(next, ".") {
						return false // an import statement written otherwise
					}
				case "export":
					if m := reexportFrom.FindStringSubmatchIndex(text[i:]); m != nil {
						if !scan.reexport(text[i+m[2] : i+m[3]]) {
							return false
						}
						i, regex, before = i+m[1], true, ""
						continue
					}
				case "eval":
					return false
				}
			}
			scan.word(word{text: w, property: property, before: before, last: lastByte(i), in: in(), after: text[end:]})
			i, regex = end, regexAfter[w] && !property
		case c == '(':
			kind := byte(paren)
			if control[before] {
				kind = controlParen
			}
			open = append(open, kind)
			i, regex = i+1, true
		case c == ')':
			kind, ok := closing(paren, controlParen)
			if !ok {
				return false
			}
			i, regex = i+1, kind == controlParen
		case c == '[':
			open = append(open, squareBracket)
			i, regex = i+1, true
		case c == ']':
			if _, ok := closing(squareBracket); !ok {
				return false
			}
			i, regex = i+1, false
		case c == '{':
			open = append(open, braceKind(before, lastByte(i), in()))
			i, regex = i+1, true
		case c == '}':
			kind, ok := closing(blockBrace, objectBrace, templateBrace)
			switch {
			case !ok:
				return false
			case kind != templateBrace:
				// After a block, a statement may start.
				i, regex = i+1, kind == blockBrace
			default:
				end, inside := templateEnd(text, i+1)
				if end < 0 {
					return false
				}
				if inside {
					open = append(open, templateBrace)
				}
				i, regex = end, inside
			}
		case (c == '+' || c == '-') && strings.HasPrefix(text[i+1:], string(c)):
			i, regex = i+2, false // after an operand: ++ before one is not followed by /
		default:
			i, regex = i+1, true
		}
		before = w
	}
	return len(open) == 0
}

// braceKind is the kind of a { after the word before, if the token before
// it is one, or else after the character last, in a bracket of the kind in.
func braceKind(before string, last, in byte) byte {
	switch {
	case blockAfter[before]:
		return blockBrace
	case before != "" && !regexAfter[before]:
		return objectBrace // a class's, after its name or what it extends
	case before != "":
		return objectBrace // as after return
	case last == ')' || last == '>' || last == ';' || last == '{' && in != templateBrace || last == '}' || last == 0:
		// A function's, a statement's, or after =>.
		return blockBrace
	case last == ':' && in == blockBrace:
		return blockBrace // after a label or a case
	}
	return objectBrace
}

// stringEnd is the index after the string literal that starts at
// text[start], or -1.
func stringEnd(text string, start int) int {
	quote := text[start]
	for i := start + 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '\n':
			return -1
		case quote:
			return i + 1
		}
	}
	return -1
}

// templateEnd is the index after the part of a template literal that starts
// at text[start], and whether a ${ ends it rather than the backquote, or -1.
func templateEnd(text string, start int) (int, bool) {
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '`':
			return i + 1, false
		case '$':
			if i+1 < len(text) && text[i+1] == '{' {
				return i + 2, true
			}
		}
	}
	return -1, false
}

// regexEnd is the index after the regular expression literal, with its
// flags, that starts at text[start], or -1.
func regexEnd(text string, start int) int {
	class := false
	for i := start + 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '\n':
			return -1
		case '[':
			class = true
		case ']':
			class = false
		case '/':
			if !class {
				i++
				for i < len(text) && identifierByte(text[i]) {
					i++
				}
				return i
			}
		}
	}
	return -1
}
