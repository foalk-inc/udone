package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/bundled"
	"github.com/foalk-inc/udone/internal/tsgo/checker"
	"github.com/foalk-inc/udone/internal/tsgo/compiler"
	"github.com/foalk-inc/udone/internal/tsgo/ls"
	"github.com/foalk-inc/udone/internal/tsgo/scanner"
	"github.com/foalk-inc/udone/internal/tsgo/tsoptions"
)

const (
	docConfigName = ".udone-doc.tsconfig.json"
	docFileName   = ".udone-doc.ts"
)

// Doc writes the documentation of a package in the app's packages, as
// TypeScript sees its types: each export's declaration, its JSDoc and the
// members of a class, interface or enum. With a symbol, it documents that
// export alone, in full, and its members can be named after a dot, as
// "Box.get".
func Doc(ctx context.Context, c Config, pkg, symbol string) (string, error) {
	if pkg == "" {
		return "", errors.New("doc: no package named")
	}
	program, o, src, imp, err := docProgram(c, pkg)
	if err != nil {
		return "", err
	}
	ch, done := program.GetTypeChecker(ctx)
	defer done()
	mod := ch.ResolveExternalModuleName(imp.ModuleSpecifier)
	if mod == nil {
		return "", fmt.Errorf("doc: package %q is not in the app's packages", pkg)
	}
	mod = ch.ResolveExternalModuleSymbol(mod)
	exports := ch.GetExportsOfModule(mod)
	d := &docWriter{
		c:       ch,
		loc:     src.AsNode(),
		pkgFile: o.real(packageFile(mod, src)),
	}
	if symbol == "" {
		d.header(pkg)
		sortByName(exports)
		for _, exp := range exports {
			d.symbol(exp, "", false, 0)
			d.blank()
		}
		return d.trim(), nil
	}
	parts := strings.Split(symbol, ".")
	exp, ok := findExport(exports, parts[0])
	if !ok {
		return "", fmt.Errorf("doc: package %q has no export %q", pkg, parts[0])
	}
	qual := parts[0]
	for _, part := range parts[1:] {
		exp, ok = d.findMember(exp, part)
		if !ok {
			return "", fmt.Errorf("doc: %q has no member %q", qual, part)
		}
		qual += "." + part
	}
	d.symbol(exp, parts[len(parts)-1], true, 0)
	return d.trim(), nil
}

// findExport is the export of exports named name.
func findExport(exports []*ast.Symbol, name string) (*ast.Symbol, bool) {
	if name == "" {
		return nil, false
	}
	for _, exp := range exports {
		if exp.Name == name {
			return exp, true
		}
	}
	return nil, false
}

// findMember is the member of sym named name: an export of a namespace or
// an enum, a property or method of a class or interface, or a static of a
// class.
func (d *docWriter) findMember(sym *ast.Symbol, name string) (*ast.Symbol, bool) {
	sym = d.resolve(sym)
	if sym == nil {
		return nil, false
	}
	if sym.Flags&(ast.SymbolFlagsNamespaceModule|ast.SymbolFlagsValueModule|ast.SymbolFlagsEnum|ast.SymbolFlagsConstEnum) != 0 {
		for _, exp := range d.c.GetExportsOfModule(sym) {
			if exp.Name == name {
				return exp, true
			}
		}
	}
	if t := d.declaredType(sym); t != nil {
		if prop := d.c.GetPropertyOfType(t, name); prop != nil {
			return prop, true
		}
	}
	if sym.Flags&ast.SymbolFlagsClass != 0 {
		if t := d.valueType(sym); t != nil {
			if prop := d.c.GetPropertyOfType(t, name); prop != nil && name != "prototype" {
				return prop, true
			}
		}
	}
	return nil, false
}

// docProgram is the program with a file that imports pkg, so that the
// compiler resolves it as the app's packages, as check does, and the checker
// holds its types; and the overlay it sees the app through. The app's own
// source need not exist or type-check for the docs.
func docProgram(c Config, pkg string) (*compiler.Program, *overlay, *ast.SourceFile, *ast.ImportDeclaration, error) {
	app := filepath.ToSlash(c.AppDir)
	o, err := appOverlay(c, app, docConfigName, []string{docFileName})
	if err != nil {
		return nil, nil, nil, nil, err
	}
	specifier, err := json.Marshal(pkg)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	file := app + "/" + docFileName
	o.files[file] = "import * as _doc from " + string(specifier) + ";\n"
	host := compiler.NewCachedFSCompilerHost(app, bundled.WrapFS(o), bundled.LibPath(), nil, nil, nil)
	config, diags := tsoptions.GetParsedCommandLineOfConfigFile(app+"/"+docConfigName, nil, nil, host, nil)
	if len(diags) > 0 {
		return nil, nil, nil, nil, errors.New(strings.Join(format(app, diags), "\n"))
	}
	program := compiler.NewProgram(compiler.ProgramOptions{Config: config, Host: host})
	src := program.GetSourceFile(file)
	if src == nil || len(src.Statements.Nodes) == 0 {
		return nil, nil, nil, nil, fmt.Errorf("doc: cannot read the types of package %q", pkg)
	}
	imp := src.Statements.Nodes[0].AsImportDeclaration()
	if imp == nil || imp.ModuleSpecifier == nil {
		return nil, nil, nil, nil, fmt.Errorf("doc: cannot read the types of package %q", pkg)
	}
	return program, o, src, imp, nil
}

// packageFile is the file that declares mod, the package's module, or src
// when none does.
func packageFile(mod *ast.Symbol, src *ast.SourceFile) string {
	if decl := ast.GetDeclarationOfKind(mod, ast.KindSourceFile); decl != nil {
		if f := decl.AsSourceFile(); f != nil {
			return f.FileName()
		}
	}
	if len(mod.Declarations) > 0 {
		if f := ast.GetSourceFileOfNode(mod.Declarations[0]); f != nil {
			return f.FileName()
		}
	}
	return src.FileName()
}

// docWriter writes the documentation of a package's symbols as the checker
// c sees them.
type docWriter struct {
	c       *checker.Checker
	loc     *ast.Node // enclosing declaration for the printer: the synthetic file
	pkgFile string
	b       strings.Builder
}

// header writes the line that names the package pkg and its file.
func (d *docWriter) header(pkg string) {
	d.line(0, pkg+" ("+d.pkgFile+")")
	d.blank()
}

// line writes s on a line of its own, indented indent times.
func (d *docWriter) line(indent int, s string) {
	if s != "" {
		for range indent {
			d.b.WriteString("  ")
		}
		d.b.WriteString(s)
	}
	d.b.WriteString("\n")
}

// blank writes an empty line, unless there is nothing yet or one already.
func (d *docWriter) blank() {
	if d.b.Len() > 0 && !strings.HasSuffix(d.b.String(), "\n\n") {
		d.b.WriteString("\n")
	}
}

// trim is what d wrote, ending in a single newline.
func (d *docWriter) trim() string {
	return strings.TrimRight(d.b.String(), "\n") + "\n"
}

// resolve is the symbol that sym, if an alias, stands for, or sym itself.
func (d *docWriter) resolve(sym *ast.Symbol) *ast.Symbol {
	if sym != nil && sym.Flags&ast.SymbolFlagsAlias != 0 {
		if resolved := d.c.GetAliasedSymbol(sym); resolved != nil {
			return resolved
		}
	}
	return sym
}

// firstDecl is the first declaration of sym, or nil.
func (d *docWriter) firstDecl(sym *ast.Symbol) *ast.Node {
	if sym == nil {
		return nil
	}
	if len(sym.Declarations) > 0 {
		return sym.Declarations[0]
	}
	return sym.ValueDeclaration
}

// enclosing is the node the printer writes a type as seen from: decl, or
// the synthetic file without one.
func (d *docWriter) enclosing(decl *ast.Node) *ast.Node {
	if decl != nil {
		return decl
	}
	return d.loc
}

// valueType is the type of sym as a value, as of its declaration.
func (d *docWriter) valueType(sym *ast.Symbol) *checker.Type {
	if sym == nil {
		return nil
	}
	loc := sym.ValueDeclaration
	if loc == nil {
		loc = d.firstDecl(sym)
	}
	if loc == nil {
		loc = d.loc
	}
	return d.c.GetTypeOfSymbolAtLocation(sym, loc)
}

// declaredType is the type that sym declares, if it is a class, interface,
// type alias or enum, or nil.
func (d *docWriter) declaredType(sym *ast.Symbol) *checker.Type {
	if sym != nil && sym.Flags&(ast.SymbolFlagsClass|ast.SymbolFlagsInterface|ast.SymbolFlagsTypeAlias|ast.SymbolFlagsEnum|ast.SymbolFlagsConstEnum) != 0 {
		return d.c.GetDeclaredTypeOfSymbol(sym)
	}
	return nil
}

// typeString is t written as seen from decl, in full, or "unknown" for nil.
func (d *docWriter) typeString(t *checker.Type, decl *ast.Node, flags checker.TypeFormatFlags) string {
	if t == nil {
		return "unknown"
	}
	return d.c.TypeToStringEx(t, d.enclosing(decl), flags|checker.TypeFormatFlagsNoTruncation, nil)
}

// doc is the JSDoc text and tags of sym, or of alias, the export that
// names it, when sym has none.
func (d *docWriter) doc(sym, alias *ast.Symbol) (string, []ls.JSDocTagInfo) {
	text := ls.GetSymbolDocumentationComment(d.c, sym)
	tags := ls.GetSymbolJSDocTags(sym)
	if text == "" && tags == nil && alias != nil && alias != sym {
		text = ls.GetSymbolDocumentationComment(d.c, alias)
		tags = ls.GetSymbolJSDocTags(alias)
	}
	return strings.TrimSpace(text), tags
}

// writeDoc writes JSDoc text and tags, a line each, indented indent times.
func (d *docWriter) writeDoc(text string, tags []ls.JSDocTagInfo, indent int) {
	if text != "" {
		for _, line := range strings.Split(text, "\n") {
			d.line(indent, strings.TrimRight(line, " \t"))
		}
	}
	for _, tag := range tags {
		if tag.Name == "" {
			continue
		}
		line := "@" + tag.Name
		if tag.Text != "" {
			line += " " + strings.TrimSpace(tag.Text)
		}
		d.line(indent, line)
	}
}

// signatures are the call or construct signatures of the type of sym as a
// value.
func (d *docWriter) signatures(sym *ast.Symbol, kind checker.SignatureKind) []*checker.Signature {
	t := d.valueType(sym)
	if t == nil {
		return nil
	}
	return d.c.GetSignaturesOfType(t, kind)
}

// symbol writes the declaration of sym, named displayName if not empty, and
// its JSDoc; with expand, also the members of a class, interface, enum or
// namespace.
func (d *docWriter) symbol(sym *ast.Symbol, displayName string, expand bool, indent int) {
	if sym == nil {
		return
	}
	resolved := d.resolve(sym)
	if displayName == "" {
		displayName = sym.Name
	}
	decl := d.firstDecl(resolved)
	if displayName == "default" {
		if n := declName(decl); n != "" {
			displayName = n
		} else if resolved.Name != "" && resolved.Name != "default" {
			displayName = resolved.Name
		}
	}
	loc := d.enclosing(decl)
	text, tags := d.doc(resolved, sym)

	switch {
	case resolved.Flags&ast.SymbolFlagsClass != 0:
		d.line(indent, "class "+displayName+d.typeParams(decl)+d.heritage(decl))
		d.writeDoc(text, tags, indent+1)
		if expand {
			d.classMembers(resolved, loc, indent+1)
		}
	case resolved.Flags&ast.SymbolFlagsInterface != 0:
		d.line(indent, "interface "+displayName+d.typeParams(decl)+d.heritage(decl))
		d.writeDoc(text, tags, indent+1)
		if expand {
			d.writeMembers(d.declaredType(resolved), loc, indent+1)
		}
	case resolved.Flags&(ast.SymbolFlagsEnum|ast.SymbolFlagsConstEnum) != 0:
		kind := "enum "
		if ast.IsEnumConst(decl) {
			kind = "const enum "
		}
		d.line(indent, kind+displayName)
		d.writeDoc(text, tags, indent+1)
		if expand {
			d.enumMembers(resolved, decl, indent+1)
		}
	case resolved.Flags&ast.SymbolFlagsTypeAlias != 0:
		rhs := d.typeString(d.declaredType(resolved), decl, checker.TypeFormatFlagsInTypeAlias)
		d.line(indent, "type "+displayName+d.typeParams(decl)+" = "+rhs)
		d.writeDoc(text, tags, indent+1)
	case resolved.Flags&ast.SymbolFlagsFunction != 0:
		sigs := d.signatures(resolved, checker.SignatureKindCall)
		if len(sigs) == 0 {
			d.line(indent, "function "+displayName+d.typeParams(decl))
		}
		for _, sig := range sigs {
			d.line(indent, "function "+displayName+d.sigString(sig, loc))
		}
		d.writeDoc(text, tags, indent+1)
	case resolved.Flags&ast.SymbolFlagsMethod != 0 || isMethodDecl(decl):
		d.methodMember(resolved, displayName, decl, loc, indent, false)
	case resolved.Flags&(ast.SymbolFlagsBlockScopedVariable|ast.SymbolFlagsFunctionScopedVariable|ast.SymbolFlagsProperty) != 0:
		d.valueMember(resolved, displayName, decl, indent, false)
	case resolved.Flags&ast.SymbolFlagsEnumMember != 0:
		d.line(indent, d.enumMemberLine(resolved, displayName))
		d.writeDoc(text, tags, indent+1)
	case resolved.Flags&(ast.SymbolFlagsNamespaceModule|ast.SymbolFlagsValueModule) != 0:
		d.line(indent, "namespace "+displayName)
		d.writeDoc(text, tags, indent+1)
		if expand {
			exports := d.c.GetExportsOfModule(resolved)
			sortByName(exports)
			for _, exp := range exports {
				d.symbol(exp, "", false, indent+1)
			}
		}
	default:
		t := d.valueType(resolved)
		if t != nil {
			d.line(indent, "const "+displayName+": "+d.typeString(t, decl, 0))
			d.writeDoc(text, tags, indent+1)
		} else if s := d.c.SymbolToStringEx(resolved, loc, ast.SymbolFlagsAll, 0); s != "" {
			d.line(indent, s)
			d.writeDoc(text, tags, indent+1)
		}
	}
}

// classMembers writes the constructors of the class sym, when it declares
// any, its instance members and its statics.
func (d *docWriter) classMembers(sym *ast.Symbol, loc *ast.Node, indent int) {
	if decl := d.firstDecl(sym); hasConstructor(decl) {
		if t := d.valueType(sym); t != nil {
			for _, sig := range d.c.GetSignaturesOfType(t, checker.SignatureKindConstruct) {
				sigDecl := sig.Declaration()
				d.line(indent, constructorString(sigDecl))
				if sigDecl != nil {
					if s := sigDecl.Symbol(); s != nil {
						text, tags := d.doc(s, nil)
						d.writeDoc(text, tags, indent+1)
					}
				}
			}
		}
	}
	if t := d.declaredType(sym); t != nil {
		d.writeMembers(t, loc, indent)
	}
	if t := d.valueType(sym); t != nil {
		for _, prop := range d.c.GetPropertiesOfType(t) {
			if prop.Name == "prototype" {
				continue
			}
			d.writeMember(prop, loc, indent, true)
		}
	}
}

// writeMembers writes the public properties and methods of t.
func (d *docWriter) writeMembers(t *checker.Type, loc *ast.Node, indent int) {
	if t == nil {
		return
	}
	for _, prop := range d.c.GetPropertiesOfType(t) {
		d.writeMember(prop, loc, indent, false)
	}
}

// writeMember writes the property or method prop, unless it is private or
// protected; as static with static.
func (d *docWriter) writeMember(prop *ast.Symbol, loc *ast.Node, indent int, static bool) {
	pdecl := d.firstDecl(prop)
	if d.nonPublic(pdecl) {
		return
	}
	if prop.Flags&ast.SymbolFlagsMethod != 0 || isMethodDecl(pdecl) {
		d.methodMember(prop, prop.Name, pdecl, loc, indent, static)
		return
	}
	d.valueMember(prop, prop.Name, pdecl, indent, static)
}

// nonPublic reports whether decl is private or protected.
func (d *docWriter) nonPublic(decl *ast.Node) bool {
	if decl == nil {
		return false
	}
	flags := ast.GetCombinedModifierFlags(decl)
	return flags&ast.ModifierFlagsNonPublicAccessibilityModifier != 0
}

// isMethodDecl reports whether decl declares a method or a signature.
func isMethodDecl(decl *ast.Node) bool {
	if decl == nil {
		return false
	}
	switch decl.Kind {
	case ast.KindMethodDeclaration, ast.KindMethodSignature, ast.KindCallSignature, ast.KindConstructSignature:
		return true
	}
	return false
}

// methodMember writes the signatures of the method sym, named name, and its
// JSDoc.
func (d *docWriter) methodMember(sym *ast.Symbol, name string, decl *ast.Node, loc *ast.Node, indent int, static bool) {
	prefix := name
	if static || decl != nil && ast.GetCombinedModifierFlags(decl)&ast.ModifierFlagsStatic != 0 {
		prefix = "static " + prefix
	}
	if decl != nil && ast.GetCombinedModifierFlags(decl)&ast.ModifierFlagsAbstract != 0 {
		prefix = "abstract " + prefix
	}
	sigs := d.signatures(sym, checker.SignatureKindCall)
	if len(sigs) == 0 {
		d.line(indent, prefix)
	} else {
		for _, sig := range sigs {
			d.line(indent, prefix+d.sigString(sig, loc))
		}
	}
	text, tags := d.doc(sym, nil)
	d.writeDoc(text, tags, indent+1)
}

// valueMember writes the variable or property sym, named name, with its
// modifiers, type and JSDoc.
func (d *docWriter) valueMember(sym *ast.Symbol, name string, decl *ast.Node, indent int, static bool) {
	var parts []string
	if isVariableDecl(decl) {
		switch {
		case decl.Parent != nil && decl.Parent.Flags&ast.NodeFlagsConst != 0:
			parts = append(parts, "const")
		case decl.Parent != nil && decl.Parent.Flags&ast.NodeFlagsLet != 0:
			parts = append(parts, "let")
		default:
			parts = append(parts, "var")
		}
	}
	flags := ast.GetCombinedModifierFlags(decl)
	if static || flags&ast.ModifierFlagsStatic != 0 {
		parts = append(parts, "static")
	}
	if !isVariableDecl(decl) && flags&ast.ModifierFlagsAbstract != 0 {
		parts = append(parts, "abstract")
	}
	if !isVariableDecl(decl) && flags&ast.ModifierFlagsReadonly != 0 {
		parts = append(parts, "readonly")
	}
	nameText := name
	optional := sym.Flags&ast.SymbolFlagsOptional != 0 && !isVariableDecl(decl)
	if optional {
		nameText += "?"
	}
	parts = append(parts, nameText)
	t := d.valueType(sym)
	typ := d.typeString(t, decl, 0)
	if optional {
		typ = strings.TrimSuffix(typ, " | undefined")
	}
	d.line(indent, strings.Join(parts, " ")+": "+typ)
	text, tags := d.doc(sym, nil)
	d.writeDoc(text, tags, indent+1)
}

// isVariableDecl reports whether decl declares a variable.
func isVariableDecl(decl *ast.Node) bool {
	return decl != nil && decl.Kind == ast.KindVariableDeclaration
}

// declName is the name decl declares, or empty.
func declName(decl *ast.Node) string {
	if decl == nil {
		return ""
	}
	name := decl.Name()
	if name == nil {
		return ""
	}
	return name.Text()
}

// hasConstructor reports whether decl is a class that declares a
// constructor.
func hasConstructor(decl *ast.Node) bool {
	if decl == nil || decl.Kind != ast.KindClassDeclaration {
		return false
	}
	for _, member := range decl.Members() {
		if member.Kind == ast.KindConstructor {
			return true
		}
	}
	return false
}

// constructorString is the line of a constructor, with its parameters as
// they are declared. The construct signature has the class's type
// parameters and its type besides, which the class's line already shows.
func constructorString(decl *ast.Node) string {
	var params []string
	if decl != nil {
		for _, p := range decl.Parameters() {
			params = append(params, scanner.GetTextOfNode(p))
		}
	}
	return "constructor(" + strings.Join(params, ", ") + ")"
}

// enumMembers writes the members of the enum sym, in the order decl declares
// them, or by name without it.
func (d *docWriter) enumMembers(sym *ast.Symbol, decl *ast.Node, indent int) {
	var members []*ast.Symbol
	if decl != nil && decl.Kind == ast.KindEnumDeclaration {
		byName := map[string]*ast.Symbol{}
		for _, exp := range d.c.GetExportsOfModule(sym) {
			byName[exp.Name] = exp
		}
		for _, m := range decl.Members() {
			name := m.Name()
			if name != nil {
				if exp := byName[name.Text()]; exp != nil {
					members = append(members, exp)
				}
			}
		}
	}
	if len(members) == 0 {
		members = d.c.GetExportsOfModule(sym)
		sortByName(members)
	}
	for _, m := range members {
		d.enumMember(m, indent)
	}
}

// enumMember writes the enum member m, its value and its JSDoc.
func (d *docWriter) enumMember(m *ast.Symbol, indent int) {
	d.line(indent, d.enumMemberLine(m, m.Name))
	text, tags := d.doc(m, nil)
	d.writeDoc(text, tags, indent+1)
}

// enumMemberLine is the line of the enum member m, named name, with its
// value when it is constant.
func (d *docWriter) enumMemberLine(m *ast.Symbol, name string) string {
	line := name
	decl := d.firstDecl(m)
	if decl != nil {
		if v := d.c.GetConstantValue(decl); v != nil {
			line += " = " + fmt.Sprint(v)
		}
	}
	return line
}

// typeParams are the type parameters of decl as they are declared, in angle
// brackets, or empty.
func (d *docWriter) typeParams(decl *ast.Node) string {
	if decl == nil {
		return ""
	}
	var tps []*ast.Node
	switch decl.Kind {
	case ast.KindClassDeclaration, ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration, ast.KindFunctionDeclaration:
		tps = decl.TypeParameters()
	default:
		return ""
	}
	if len(tps) == 0 {
		return ""
	}
	parts := make([]string, 0, len(tps))
	for _, tp := range tps {
		parts = append(parts, scanner.GetTextOfNode(tp))
	}
	return "<" + strings.Join(parts, ", ") + ">"
}

// heritage is what the class or interface decl extends and implements, as
// declared, or empty.
func (d *docWriter) heritage(decl *ast.Node) string {
	if decl == nil {
		return ""
	}
	var clauses *ast.NodeList
	switch decl.Kind {
	case ast.KindClassDeclaration:
		clauses = decl.AsClassDeclaration().HeritageClauses
	case ast.KindInterfaceDeclaration:
		clauses = decl.AsInterfaceDeclaration().HeritageClauses
	default:
		return ""
	}
	if clauses == nil {
		return ""
	}
	var b strings.Builder
	for _, clause := range clauses.Nodes {
		c := clause.AsHeritageClause()
		if c == nil || c.Types == nil {
			continue
		}
		word := "extends"
		if c.Token == ast.KindImplementsKeyword {
			word = "implements"
		}
		var types []string
		for _, t := range c.Types.Nodes {
			types = append(types, scanner.GetTextOfNode(t))
		}
		if len(types) == 0 {
			continue
		}
		b.WriteString(" " + word + " " + strings.Join(types, ", "))
	}
	return b.String()
}

// sigString is sig written as seen from loc, in full.
func (d *docWriter) sigString(sig *checker.Signature, loc *ast.Node) string {
	return d.c.SignatureToStringEx(sig, loc, checker.TypeFormatFlagsNoTruncation, nil)
}

// sortByName sorts syms by name.
func sortByName(syms []*ast.Symbol) {
	slices.SortFunc(syms, func(a, b *ast.Symbol) int { return strings.Compare(a.Name, b.Name) })
}
