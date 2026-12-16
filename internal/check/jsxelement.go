package check

import (
	"strings"

	"github.com/foalk-inc/udone/internal/baseline"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/scanner"
)

// jsxElementUses finds the uses of HTML in n, the opening tag of a JSX
// element, when it is an element of the page, such as <dialog>, as an HTML
// page's are found: the element, its attributes, such as popover, and the
// keywords of their values, such as type="date". An attribute's name counts
// in lower case, so that React's tabIndex is tabindex, and its value counts
// when it is a string. name names file in the uses; text is file's text.
func jsxElementUses(d *baseline.Data, name string, file *ast.SourceFile, text []byte, n *ast.Node) []baseline.Use {
	tagName := n.TagName()
	if !ast.IsIdentifier(tagName) || !scanner.IsIntrinsicJsxName(tagName.Text()) {
		return nil
	}
	tag := tagName.Text()
	var uses []baseline.Use
	use := func(s baseline.Status, pos int) {
		line, character := scanner.GetECMALineAndUTF16CharacterOfPosition(file, pos)
		uses = append(uses, baseline.Use{File: name, Line: line + 1, Col: int(character) + 1, Status: s})
	}
	if s, ok := d.Lookup("html.elements." + tag); ok {
		use(s, scanner.GetTokenPosOfNode(tagName, file, false))
	}
	for _, attr := range n.Attributes().AsJsxAttributes().Properties.Nodes {
		if !ast.IsJsxAttribute(attr) || !ast.IsIdentifier(attr.Name()) {
			continue // a spread, or a namespaced name, such as Solid's on:click
		}
		var value []byte
		start := 0
		if v := attr.Initializer(); v != nil {
			if ast.IsJsxExpression(v) && v.Expression() != nil {
				v = v.Expression()
			}
			if ast.IsStringLiteral(v) || ast.IsNoSubstitutionTemplateLiteral(v) {
				var end int
				start, end = stringContent(file, v)
				value = text[start:end]
			}
		}
		for _, u := range d.AttributeUses(tag, strings.ToLower(attr.Name().Text()), value) {
			pos := scanner.GetTokenPosOfNode(attr.Name(), file, false)
			if u.Offset >= 0 {
				pos = start + u.Offset
			}
			use(u.Status, pos)
		}
	}
	return uses
}
