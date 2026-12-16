package baseline

import (
	"bytes"
	"strings"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/html"
)

// HTMLUses finds where a page, such as index.html, uses a feature that d
// knows, in order: its elements, such as <dialog>, their attributes, such as
// loading on <img> or the global popover, and the values of those, such as
// <input type="date"> or sandbox="allow-scripts", but for hints such as
// <meta name="theme-color">; and the CSS of its <style>
// elements, as CSSUses reads a style sheet, and of its style attributes.
// file names the page in the uses.
func (d *Data) HTMLUses(file string, page []byte) []Use {
	lines := lineStarts(page)
	var uses []Use
	use := func(s Status, offset int) {
		line, col := position(page, lines, offset)
		uses = append(uses, Use{File: file, Line: line, Col: col, Status: s})
	}
	// A copy: the lexer writes into what it reads, as when it lowers the
	// case of an attribute's name.
	in := parse.NewInputBytes(bytes.Clone(page))
	l := html.NewLexer(in)
	tag := "" // the element whose start tag is being read
	inStyle := false
	for {
		tt, data := l.Next()
		end := in.Offset() // where the token just read ends in page
		switch tt {
		case html.ErrorToken:
			return uses // the end, or what cannot be read
		case html.StartTagToken:
			tag = string(l.Text())
			inStyle = tag == "style"
			if s, ok := d.Lookup("html.elements." + tag); ok {
				use(s, end-len(data)+1) // after <
			}
		case html.EndTagToken:
			inStyle = false
		case html.TextToken:
			if inStyle {
				uses = append(uses, d.cssUses(file, page, lines, end-len(data), end, false, false)...)
			}
		case html.AttributeToken:
			attr := string(l.AttrKey())
			keyStart := end - len(bytes.TrimLeft(data, " \t\n\r\f"))
			value, start := l.AttrVal(), end-len(l.AttrVal())
			if n := len(value); n >= 2 && (value[0] == '"' || value[0] == '\'') && value[n-1] == value[0] {
				value, start, end = value[1:n-1], start+1, end-1
			}
			if attr == "style" {
				uses = append(uses, d.cssUses(file, page, lines, start, end, true, false)...)
			}
			for _, u := range d.AttributeUses(tag, attr, value) {
				offset := keyStart
				if u.Offset >= 0 {
					offset = start + u.Offset
				}
				use(u.Status, offset)
			}
		}
	}
}

// AttributeUse is a feature that an attribute uses: at Offset in its value,
// or at its name when Offset is -1.
type AttributeUse struct {
	Offset int
	Status
}

// AttributeUses finds the features that attr, an attribute of the element
// tag, both in lower case, uses with value, written without quotes: the
// attribute, such as loading on <img> or the global popover, and the
// keywords of its value, such as <input type="date"> or each word of
// sandbox="allow-scripts", but not those of hints such as
// <meta name="theme-color">.
func (d *Data) AttributeUses(tag, attr string, value []byte) []AttributeUse {
	var uses []AttributeUse
	use := func(key string, offset int) bool {
		s, ok := d.Lookup(key)
		if ok {
			uses = append(uses, AttributeUse{Offset: offset, Status: s})
		}
		return ok
	}
	if tag == "input" && attr == "type" {
		use("html.elements.input.type_"+strings.ToLower(string(value)), 0)
		return uses
	}
	// The element's own attribute, or else the global one.
	elemBase := "html.elements." + tag + "." + attr
	globalBase := "html.global_attributes." + attr
	if !use(elemBase, -1) {
		use(globalBase, -1)
	}
	if hint(tag, attr) {
		return uses
	}
	// A value of a keyword, or of a list of them, as sandbox takes.
	for _, word := range words(value) {
		w := strings.ToLower(string(value[word[0]:word[1]]))
		if !use(elemBase+"."+w, word[0]) {
			use(globalBase+"."+w, word[0])
		}
	}
	return uses
}

// hint reports whether the values of attr on tag are hints, which a browser
// that does not know one ignores, as it does <meta name="theme-color"> or
// <link rel="modulepreload">: the app runs without them, so they do not
// count.
func hint(tag, attr string) bool {
	switch tag {
	case "meta":
		return attr == "name" || attr == "http-equiv"
	case "link":
		return attr == "rel"
	}
	return false
}

// words is where the words of an attribute's value start and end, between
// spaces, commas and semicolons, as in sandbox="allow-forms allow-scripts" or
// allow="camera; fullscreen".
func words(value []byte) [][2]int {
	var spans [][2]int
	start := -1
	for i := 0; i <= len(value); i++ {
		sep := i == len(value) || strings.IndexByte(" \t\n\r\f,;", value[i]) >= 0
		switch {
		case sep && start >= 0:
			spans = append(spans, [2]int{start, i})
			start = -1
		case !sep && start < 0:
			start = i
		}
	}
	return spans
}
