package check

import (
	"context"
	"strings"

	"github.com/foalk-inc/udone/internal/baseline"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/astnav"
	"github.com/foalk-inc/udone/internal/tsgo/compiler"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// FeatureCompletions notes how available each web feature among items is,
// the completions TypeScript offers at pos in file, in its label's
// description, as Status.Brief words it: "Baseline 2025" or "Limited
// availability". A feature widely available, what is no web feature, and an
// item that has a description already, such as the module of an import, are
// left as they are. program is the app's; pos is a byte offset into file.
func FeatureCompletions(ctx context.Context, program *compiler.Program, file *ast.SourceFile, pos int, items []*lsproto.CompletionItem, d *baseline.Data) {
	c, done := program.GetTypeCheckerForFile(ctx, file)
	defer done()
	f := finder{program: program, checker: c, data: d}
	object := memberObject(file, pos)
	location := astnav.FindPrecedingToken(file, pos)
	if location == nil {
		location = file.AsNode()
	}
	for _, item := range items {
		if item.LabelDetails != nil && item.LabelDetails.Description != nil {
			continue
		}
		name := strings.TrimSuffix(item.Label, "?") // an optional member
		var keys []string
		if object != nil {
			t := c.GetApparentType(c.GetTypeAtLocation(object))
			s := c.GetPropertyOfType(t, name)
			if s == nil || !f.inLib(s) {
				continue
			}
			keys = f.memberKeys(object, name, s)
		} else {
			s := c.ResolveName(name, location, ast.SymbolFlagsValue, false)
			if s == nil || s.Parent != nil || !f.inLib(s) {
				continue // the app's own, or no value
			}
			keys = globalKeys(name, false)
		}
		for _, key := range keys {
			if s, ok := d.Lookup(key); ok {
				if brief := s.Brief(); brief != "" {
					details := lsproto.CompletionItemLabelDetails{Description: &brief}
					if item.LabelDetails != nil {
						details.Detail = item.LabelDetails.Detail
					}
					item.LabelDetails = &details
				}
				break
			}
		}
	}
}

// memberObject is the object whose members are completed at pos, as
// document in "document.st", or nil where names in scope are.
func memberObject(file *ast.SourceFile, pos int) *ast.Node {
	token := astnav.FindPrecedingToken(file, pos)
	if token == nil {
		return nil
	}
	if ast.IsIdentifier(token) && pos <= token.End() { // a name begun: what is it a member of?
		if parent := token.Parent; ast.IsPropertyAccessExpression(parent) && parent.Name() == token {
			return parent.Expression()
		}
		return nil
	}
	if token.Kind == ast.KindDotToken || token.Kind == ast.KindQuestionDotToken {
		if parent := token.Parent; ast.IsPropertyAccessExpression(parent) {
			return parent.Expression()
		}
	}
	return nil
}
