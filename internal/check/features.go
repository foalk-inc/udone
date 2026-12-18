package check

import (
	"context"
	"strings"

	"github.com/foalk-inc/udone/internal/baseline"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/astnav"
	"github.com/foalk-inc/udone/internal/tsgo/checker"
	"github.com/foalk-inc/udone/internal/tsgo/compiler"
	"github.com/foalk-inc/udone/internal/tsgo/core"
	"github.com/foalk-inc/udone/internal/tsgo/scanner"
)

// features finds where the app's own source uses a feature of the web
// platform that d knows, such as a method of the DOM or of a JavaScript
// built-in. Only what TypeScript's own declarations (lib.dom.d.ts and the
// like) declare is a feature: what a package declares is not.
func features(ctx context.Context, program *compiler.Program, app string, d *baseline.Data) []baseline.Use {
	c, done := program.GetTypeChecker(ctx)
	defer done()
	f := finder{program: program, checker: c, data: d}
	var uses []baseline.Use
	for _, file := range program.GetSourceFiles() {
		name := relAppPath(app, file.FileName())
		// A package's own .ts is not an external library: its path says
		// it is a package's, as format finds.
		if program.IsSourceFileDefaultLibrary(file.Path()) || program.IsSourceFileFromExternalLibrary(file) ||
			name == envTypesName || name == "node_modules" || strings.HasPrefix(name, "node_modules/") {
			continue
		}
		text := []byte(file.Text())
		var visit ast.Visitor
		visit = func(n *ast.Node) bool {
			if ast.IsJsxOpeningLikeElement(n) {
				uses = append(uses, jsxElementUses(d, name, file, text, n)...)
			}
			if ast.IsJsxAttribute(n) {
				uses = append(uses, jsxStyleUses(d, name, file, text, n)...)
			}
			if ast.IsImportAttribute(n) {
				if s, ok := d.Lookup(importAttributeKey(n)); ok {
					line, character := scanner.GetECMALineAndUTF16CharacterOfPosition(file, scanner.GetTokenPosOfNode(n.AsImportAttribute().Value, file, false))
					uses = append(uses, baseline.Use{File: name, Line: line + 1, Col: int(character) + 1, Status: s})
				}
			}
			if ast.IsIdentifier(n) {
				if s, ok := f.status(n); ok {
					line, character := scanner.GetECMALineAndUTF16CharacterOfPosition(file, scanner.GetTokenPosOfNode(n, file, false))
					uses = append(uses, baseline.Use{File: name, Line: line + 1, Col: int(character) + 1, Guarded: f.guarded(n, s.Key), Status: s})
				}
			}
			n.ForEachChild(visit)
			return false
		}
		file.AsNode().ForEachChild(visit)
	}
	baseline.Sort(uses)
	return uses
}

// FeatureAt returns the status of the feature of the web platform that the
// identifier at pos in file uses, or that the JSX at pos names, such as the
// element <dialog> or the CSS of a style attribute, or an import's
// attribute at pos, such as with { type: "json" }, if any, for an editor to
// show on hover.
// program is the app's, as Check or a language server builds it; pos is a
// byte offset into file's text.
func FeatureAt(ctx context.Context, program *compiler.Program, file *ast.SourceFile, pos int, d *baseline.Data) (baseline.Status, bool) {
	if s, ok := jsxAt(file, pos, d); ok {
		return s, true
	}
	if token := astnav.GetTokenAtPosition(file, pos); token != nil && token.Parent != nil && ast.IsImportAttribute(token.Parent) {
		return d.Lookup(importAttributeKey(token.Parent))
	}
	id := astnav.GetTouchingPropertyName(file, pos)
	if id == nil || !ast.IsIdentifier(id) {
		return baseline.Status{}, false
	}
	c, done := program.GetTypeCheckerForFile(ctx, file)
	defer done()
	return finder{program: program, checker: c, data: d}.status(id)
}

// jsxAt returns the status of the feature at pos in the opening tag of a JSX
// element of file: the use of jsxElementUses or of jsxStyleUses whose name
// pos touches, its start or just after its end, as for an identifier, such
// as dialog in <dialog>, or containerType or "inline-size" in
// style={{containerType: "inline-size"}}.
func jsxAt(file *ast.SourceFile, pos int, d *baseline.Data) (baseline.Status, bool) {
	tag := astnav.GetTokenAtPosition(file, pos)
	for tag != nil && !ast.IsJsxOpeningLikeElement(tag) {
		if ast.IsSourceFile(tag) {
			return baseline.Status{}, false
		}
		tag = tag.Parent
	}
	if tag == nil {
		return baseline.Status{}, false
	}
	text := file.Text()
	uses := jsxElementUses(d, "", file, []byte(text), tag)
	for _, attr := range tag.Attributes().AsJsxAttributes().Properties.Nodes {
		if ast.IsJsxAttribute(attr) {
			uses = append(uses, jsxStyleUses(d, "", file, []byte(text), attr)...)
		}
	}
	for _, u := range uses {
		start := scanner.GetECMAPositionOfLineAndUTF16Character(file, u.Line-1, core.UTF16Offset(u.Col-1))
		if start < len(text) && (text[start] == '"' || text[start] == '\'' || text[start] == '`') {
			start++ // a property named by a string: "container-type"
		}
		end := start
		for end < len(text) && isNameByte(text[end]) {
			end++
		}
		if start <= pos && pos <= end {
			return u.Status, true
		}
	}
	return baseline.Status{}, false
}

// importAttributeKey is the key in web-features of what attr, an attribute
// of a static import or export, asks of the browser, such as JSON modules
// for with { type: "json" }, or "" for any other attribute.
func importAttributeKey(attr *ast.Node) string {
	value := attr.AsImportAttribute().Value
	if attr.Name() == nil || attr.Name().Text() != "type" || value == nil || !ast.IsStringLiteral(value) {
		return ""
	}
	return "javascript.statements.import.import_attributes.type_" + value.Text()
}

// isNameByte reports whether c may be part of a name of CSS, such as
// "inline-size", or of a property of a style object, such as containerType.
func isNameByte(c byte) bool {
	return c == '-' || c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

type finder struct {
	program *compiler.Program
	checker *checker.Checker
	data    *baseline.Data
}

// status is that of the feature identifier id uses, if any.
func (f finder) status(id *ast.Node) (baseline.Status, bool) {
	if ast.IsPartOfTypeNode(id) || ast.IsPartOfTypeQuery(id) {
		return baseline.Status{}, false
	}
	parent := id.Parent
	shorthand := ast.IsShorthandPropertyAssignment(parent)
	binding := ast.IsBindingElement(parent) && parent.PropertyName() == nil && ast.IsObjectBindingPattern(parent.Parent)
	if ast.IsDeclarationName(id) && !shorthand && !binding {
		return baseline.Status{}, false
	}
	if shorthand {
		// In `{ fetch }`, the shorthand value reference is the global/outer symbol.
		if vs := f.checker.GetShorthandAssignmentValueSymbol(parent); vs != nil && vs.Flags&ast.SymbolFlagsAlias == 0 && f.inLib(vs) {
			for _, key := range f.keys(id, vs) {
				if s, ok := f.data.Lookup(key); ok {
					return s, true
				}
			}
		}
		return baseline.Status{}, false
	}
	if binding {
		for _, owner := range f.typeNames(f.checker.GetTypeAtLocation(parent.Parent)) {
			owner = ownerName(owner)
			for _, k := range []string{"api." + owner + "." + id.Text(), "javascript.builtins." + owner + "." + id.Text()} {
				if s, ok := f.data.Lookup(k); ok {
					return s, true
				}
			}
		}
		return baseline.Status{}, false
	}
	symbol := f.checker.GetSymbolAtLocation(id)
	if symbol == nil || symbol.Flags&ast.SymbolFlagsAlias != 0 || !f.inLib(symbol) {
		return baseline.Status{}, false
	}
	for _, key := range f.keys(id, symbol) {
		if s, ok := f.data.Lookup(key); ok {
			return s, true
		}
	}
	return baseline.Status{}, false
}

// guarded reports whether id, which uses the feature key, is behind a test
// that the browser has it: in the test itself, or in what runs only when
// the test passes, as in if (document.startViewTransition) { … },
// typeof ResizeObserver !== "undefined" && new ResizeObserver(…) or
// cond ? use : fallback; or called through ?., as
// document.startViewTransition?.(). A test of an interface, such as
// window.ResizeObserver, covers its constructor and members.
func (f finder) guarded(id *ast.Node, key string) bool {
	callee := id
	if ast.IsPropertyAccessExpression(id.Parent) && id.Parent.Name() == id {
		callee = id.Parent
	}
	if ast.IsCallExpression(callee.Parent) && callee.Parent.Expression() == callee && callee.Parent.AsCallExpression().QuestionDotToken != nil {
		return true
	}
	for child, n := id, id.Parent; n != nil; child, n = n, n.Parent {
		var test *ast.Node
		switch {
		case ast.IsIfStatement(n):
			if s := n.AsIfStatement(); child == s.Expression || child == s.ThenStatement {
				test = s.Expression
			}
		case ast.IsConditionalExpression(n):
			if c := n.AsConditionalExpression(); child == c.Condition || child == c.WhenTrue {
				test = c.Condition
			}
		case ast.IsBinaryExpression(n) && n.AsBinaryExpression().OperatorToken.Kind == ast.KindAmpersandAmpersandToken:
			test = n.AsBinaryExpression().Left
		}
		for _, tested := range f.tested(test) {
			if key == tested || strings.HasPrefix(key, tested+".") {
				return true
			}
		}
	}
	return false
}

// tested are the keys of the features that test, an expression, checks the
// browser has: document.startViewTransition, typeof ResizeObserver !==
// "undefined", "startViewTransition" in document, or each of a chain of &&.
func (f finder) tested(test *ast.Node) []string {
	if test == nil {
		return nil
	}
	test = ast.SkipParentheses(test)
	var id *ast.Node
	switch {
	case ast.IsIdentifier(test):
		id = test
	case ast.IsPropertyAccessExpression(test):
		id = test.Name()
	case ast.IsBinaryExpression(test):
		b := test.AsBinaryExpression()
		switch b.OperatorToken.Kind {
		case ast.KindAmpersandAmpersandToken:
			return append(f.tested(b.Left), f.tested(b.Right)...)
		case ast.KindInKeyword:
			if ast.IsStringLiteral(b.Left) {
				return f.memberKey(b.Right, b.Left.Text())
			}
		case ast.KindExclamationEqualsEqualsToken, ast.KindExclamationEqualsToken:
			if operand := typeofUndefined(b); operand != nil {
				return f.tested(operand)
			}
		}
	}
	if id == nil {
		return nil
	}
	if s, ok := f.status(id); ok {
		return []string{s.Key}
	}
	return nil
}

// memberKey is the key of name, a member of object, as "name" in object
// tests it, if one of TypeScript's own declarations declares it.
func (f finder) memberKey(object *ast.Node, name string) []string {
	symbol := f.checker.GetPropertyOfType(f.checker.GetTypeAtLocation(object), name)
	if symbol == nil || !f.inLib(symbol) {
		return nil
	}
	for _, key := range f.memberKeys(object, name, symbol) {
		if s, ok := f.data.Lookup(key); ok {
			return []string{s.Key}
		}
	}
	return nil
}

// typeofUndefined is the operand of typeof in b, a comparison such as
// typeof X !== "undefined", or nil when b is not one.
func typeofUndefined(b *ast.BinaryExpression) *ast.Node {
	for _, pair := range [][2]*ast.Node{{b.Left, b.Right}, {b.Right, b.Left}} {
		typeOf, literal := ast.SkipParentheses(pair[0]), pair[1]
		if ast.IsTypeOfExpression(typeOf) && ast.IsStringLiteral(literal) && literal.Text() == "undefined" {
			return typeOf.AsTypeOfExpression().Expression
		}
	}
	return nil
}

// keys are those that may name what id refers to, most specific first.
//
// The keys of browser-compat-data name a member by the interface the web
// platform puts it on, which is not always where lib.dom.d.ts declares it:
// Element.append is declared by the mixin ParentNode, and console.log by an
// interface Console. So a member is looked up by its object, then by each
// type the object's type extends, then by where it is declared. A member of
// the global object, such as window.fetch, is also looked up as a global.
func (f finder) keys(id *ast.Node, symbol *ast.Symbol) []string {
	parent := id.Parent
	switch {
	case ast.IsPropertyAccessExpression(parent) && parent.Name() == id:
		return f.memberKeys(parent.Expression(), id.Text(), symbol)
	case symbol.Parent == nil: // a global, such as fetch or ResizeObserver
		return globalKeys(id.Text(), ast.IsNewExpression(parent) && parent.Expression() == id)
	}
	return nil
}

// memberKeys are those that may name name, a member of object whose symbol
// is symbol, most specific first, as keys says.
func (f finder) memberKeys(object *ast.Node, name string, symbol *ast.Symbol) []string {
	var keys []string
	add := func(owner string) {
		owner = ownerName(owner)
		keys = append(keys, "api."+owner+"."+name, "javascript.builtins."+owner+"."+name)
		if typedArrays[owner] {
			keys = append(keys, "javascript.builtins.TypedArray."+name)
		}
	}
	if ast.IsIdentifier(object) {
		if s := f.checker.GetSymbolAtLocation(object); s != nil && s.Parent == nil && f.inLib(s) {
			add(object.Text()) // a global, such as console or CSS
		}
	} else if ast.IsPropertyAccessExpression(object) && ast.IsIdentifier(object.Expression()) {
		if s := f.checker.GetSymbolAtLocation(object.Expression()); s != nil && s.Parent == nil && f.inLib(s) {
			add(object.Expression().Text() + "." + object.Name().Text())
		}
	}
	for _, owner := range f.typeNames(f.checker.GetTypeAtLocation(object)) {
		add(owner)
	}
	if symbol.Parent != nil {
		if symbol.Parent.Parent != nil && symbol.Parent.Parent.Name != "" {
			add(symbol.Parent.Parent.Name + "." + symbol.Parent.Name)
		}
		add(symbol.Parent.Name)
	}
	// Declared by the global object itself, or by a mixin of it, such as
	// WindowOrWorkerGlobalScope.
	if symbol.Parent == nil || strings.HasSuffix(symbol.Parent.Name, "GlobalScope") {
		keys = append(keys, "api."+name, "javascript.builtins."+name)
	}
	return keys
}

// ownerName is the interface that browser-compat-data puts the members of
// name, an interface of TypeScript's declarations, on: ArrayConstructor holds
// Array's statics, and ReadonlyArray, ReadonlySet and ReadonlyMap the methods
// of Array, Set and Map, as on a readonly string[] or an array "as const".
func ownerName(name string) string {
	name = strings.TrimSuffix(name, "Constructor")
	switch name {
	case "ReadonlyArray", "ReadonlySet", "ReadonlyMap":
		return strings.TrimPrefix(name, "Readonly")
	}
	return name
}

// globalKeys are those that may name the global name, its constructor first
// when constructed. browser-compat-data names a global of window alone, such
// as requestIdleCallback, by Window, and one of workers too, such as fetch,
// by itself.
func globalKeys(name string, constructed bool) []string {
	var keys []string
	if constructed {
		keys = append(keys, "api."+name+"."+name, "javascript.builtins."+name+"."+name)
	}
	return append(keys, "api."+name, "javascript.builtins."+name, "api.Window."+name)
}

// typeNames are the names of t's interfaces from TypeScript's own
// declarations and of those they extend, nearest first. An interface or class
// of the app's, such as a custom element's class, is passed through to those
// it extends; an intersection, such as window's type, to its members.
func (f finder) typeNames(t *checker.Type) []string {
	var names []string
	seen := map[*ast.Symbol]bool{}
	queue := []*checker.Type{t}
	for len(queue) > 0 {
		t, queue = queue[0], queue[1:]
		t = f.checker.GetApparentType(t)
		if t.Flags()&checker.TypeFlagsUnionOrIntersection != 0 {
			queue = append(queue, t.Types()...)
			continue
		}
		s := t.Symbol()
		if s == nil || seen[s] || s.Flags&(ast.SymbolFlagsInterface|ast.SymbolFlagsClass) == 0 {
			continue
		}
		seen[s] = true
		if f.inLib(s) {
			names = append(names, s.Name)
		}
		queue = append(queue, f.checker.GetBaseTypes(f.checker.GetDeclaredTypeOfSymbol(s))...)
	}
	return names
}

// inLib reports whether one of TypeScript's own declarations declares s.
func (f finder) inLib(s *ast.Symbol) bool {
	for _, d := range s.Declarations {
		if file := ast.GetSourceFileOfNode(d); file != nil && f.program.IsSourceFileDefaultLibrary(file.Path()) {
			return true
		}
	}
	return false
}

// typedArrays share their methods, which browser-compat-data puts on
// TypedArray.
var typedArrays = map[string]bool{
	"Int8Array": true, "Uint8Array": true, "Uint8ClampedArray": true, "Int16Array": true, "Uint16Array": true,
	"Int32Array": true, "Uint32Array": true, "Float16Array": true, "Float32Array": true, "Float64Array": true,
	"BigInt64Array": true, "BigUint64Array": true,
}
