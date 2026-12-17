package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/bundled"
	"github.com/foalk-inc/udone/internal/tsgo/checker"
	"github.com/foalk-inc/udone/internal/tsgo/compiler"
	"github.com/foalk-inc/udone/internal/tsgo/ls"
	"github.com/foalk-inc/udone/internal/tsgo/scanner"
	"github.com/foalk-inc/udone/internal/tsgo/tsoptions"
	"github.com/foalk-inc/udone/internal/tsgo/vfs/osvfs"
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
	program, src, imp, err := docProgram(c, pkg)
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
		c:   ch,
		loc: src.AsNode(),
	}
	d.pkgFile = packageFile(mod, src)
	if tree := filepath.ToSlash(c.PkgDir); tree != "" {
		if rest, ok := strings.CutPrefix(d.pkgFile, filepath.ToSlash(c.AppDir)+"/node_modules/"); ok {
			d.pkgFile = tree + "/" + rest
		}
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
// compiler resolves it as the app's packages and the checker holds its
// types. The app's own source need not exist or type-check for the docs.
func docProgram(c Config, pkg string) (*compiler.Program, *ast.SourceFile, *ast.ImportDeclaration, error) {
	app := filepath.ToSlash(c.AppDir)
	options := compilerOptions(c.JSXImportSource)
	content, err := json.Marshal(map[string]any{
		"compilerOptions": options,
		"include":         []string{docFileName},
	})
	if err != nil {
		return nil, nil, nil, err
	}
	specifier, err := json.Marshal(pkg)
	if err != nil {
		return nil, nil, nil, err
	}
	file := app + "/" + docFileName
	fs := bundled.WrapFS(&overlay{
		FS:   osvfs.FS(),
		app:  app,
		tree: filepath.ToSlash(c.PkgDir),
		files: map[string]string{
			app + "/" + docConfigName: string(content),
			file:                      "import * as _doc from " + string(specifier) + ";\n",
		},
	})
	host := compiler.NewCachedFSCompilerHost(app, fs, bundled.LibPath(), nil, nil, nil)
	config, diags := tsoptions.GetParsedCommandLineOfConfigFile(app+"/"+docConfigName, nil, nil, host, nil)
	if len(diags) > 0 {
		return nil, nil, nil, errors.New(strings.Join(format(app, diags), "\n"))
	}
	program := compiler.NewProgram(compiler.ProgramOptions{Config: config, Host: host})
	src := program.GetSourceFile(file)
	if src == nil || len(src.Statements.Nodes) == 0 {
		return nil, nil, nil, fmt.Errorf("doc: cannot read the types of package %q", pkg)
	}
	imp := src.Statements.Nodes[0].AsImportDeclaration()
	if imp == nil || imp.ModuleSpecifier == nil {
		return nil, nil, nil, fmt.Errorf("doc: cannot read the types of package %q", pkg)
	}
	return program, src, imp, nil
}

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

type docWriter struct {
	c       *checker.Checker
	loc     *ast.Node // enclosing declaration for the printer: the synthetic file
	pkgFile string
	b       strings.Builder
}

func (d *docWriter) header(pkg string) {
	d.line(0, pkg+" ("+d.pkgFile+")")
	d.blank()
}

func (d *docWriter) line(indent int, s string) {
	if s != "" {
		for range indent {
			d.b.WriteString("  ")
		}
		d.b.WriteString(s)
	}
	d.b.WriteString("\n")
}

func (d *docWriter) blank() {
	if d.b.Len() > 0 && !strings.HasSuffix(d.b.String(), "\n\n") {
		d.b.WriteString("\n")
	}
}

func (d *docWriter) trim() string {
	return strings.TrimRight(d.b.String(), "\n") + "\n"
}

func (d *docWriter) resolve(sym *ast.Symbol) *ast.Symbol {
	if sym != nil && sym.Flags&ast.SymbolFlagsAlias != 0 {
		if resolved := d.c.GetAliasedSymbol(sym); resolved != nil {
			return resolved
		}
	}
	return sym
}

func (d *docWriter) firstDecl(sym *ast.Symbol) *ast.Node {
	if sym == nil {
		return nil
	}
	for _, decl := range sym.Declarations {
		if decl != nil {
			return decl
		}
	}
	return sym.ValueDeclaration
}

func (d *docWriter) enclosing(decl *ast.Node) *ast.Node {
	if decl != nil {
		return decl
	}
	return d.loc
}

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

func (d *docWriter) declaredType(sym *ast.Symbol) *checker.Type {
	if sym != nil && sym.Flags&(ast.SymbolFlagsClass|ast.SymbolFlagsInterface|ast.SymbolFlagsTypeAlias|ast.SymbolFlagsEnum|ast.SymbolFlagsConstEnum) != 0 {
		return d.c.GetDeclaredTypeOfSymbol(sym)
	}
	return nil
}

func (d *docWriter) typeString(t *checker.Type, decl *ast.Node, flags checker.TypeFormatFlags) string {
	if t == nil {
		return "unknown"
	}
	return d.c.TypeToStringEx(t, d.enclosing(decl), flags|checker.TypeFormatFlagsNoTruncation, nil)
}

func (d *docWriter) doc(sym, alias *ast.Symbol) (string, []ls.JSDocTagInfo) {
	text := ls.GetSymbolDocumentationComment(d.c, sym)
	tags := ls.GetSymbolJSDocTags(sym)
	if text == "" && tags == nil && alias != nil && alias != sym {
		text = ls.GetSymbolDocumentationComment(d.c, alias)
		tags = ls.GetSymbolJSDocTags(alias)
	}
	return strings.TrimSpace(text), tags
}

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

func (d *docWriter) signatures(sym *ast.Symbol, kind checker.SignatureKind, decl *ast.Node) []*checker.Signature {
	t := d.valueType(sym)
	if t == nil {
		return nil
	}
	return d.c.GetSignaturesOfType(t, kind)
}

func (d *docWriter) symbol(sym *ast.Symbol, displayName string, expand bool, indent int) {
	if sym == nil {
		return
	}
	resolved := d.resolve(sym)
	if resolved == nil {
		resolved = sym
	}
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
			d.writeMembers(d.declaredType(resolved), loc, indent+1, false)
		}
	case resolved.Flags&(ast.SymbolFlagsEnum|ast.SymbolFlagsConstEnum) != 0:
		kind := "enum "
		if ast.IsEnumConst(decl) {
			kind = "const enum "
		}
		d.line(indent, kind+displayName)
		d.writeDoc(text, tags, indent+1)
		if expand {
			d.enumMembers(resolved, decl, loc, indent+1)
		}
	case resolved.Flags&ast.SymbolFlagsTypeAlias != 0:
		rhs := d.typeString(d.declaredType(resolved), decl, checker.TypeFormatFlagsInTypeAlias)
		d.line(indent, "type "+displayName+d.typeParams(decl)+" = "+rhs)
		d.writeDoc(text, tags, indent+1)
	case resolved.Flags&ast.SymbolFlagsFunction != 0:
		sigs := d.signatures(resolved, checker.SignatureKindCall, decl)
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
		d.valueMember(resolved, displayName, decl, loc, indent, false)
	case resolved.Flags&ast.SymbolFlagsEnumMember != 0:
		d.line(indent, d.enumMemberLine(resolved, displayName, loc))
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

func (d *docWriter) classMembers(sym *ast.Symbol, loc *ast.Node, indent int) {
	if decl := d.firstDecl(sym); hasConstructor(decl) {
		if t := d.valueType(sym); t != nil {
			for _, sig := range d.c.GetSignaturesOfType(t, checker.SignatureKindConstruct) {
				d.line(indent, d.constructorString(sig, loc))
				if sigDecl := sig.Declaration(); sigDecl != nil {
					if s := sigDecl.Symbol(); s != nil {
						text, tags := d.doc(s, nil)
						d.writeDoc(text, tags, indent+1)
					}
				}
			}
		}
	}
	if t := d.declaredType(sym); t != nil {
		d.writeMembers(t, loc, indent, false)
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

func (d *docWriter) writeMembers(t *checker.Type, loc *ast.Node, indent int, static bool) {
	if t == nil {
		return
	}
	for _, prop := range d.c.GetPropertiesOfType(t) {
		d.writeMember(prop, loc, indent, static)
	}
}

func (d *docWriter) writeMember(prop *ast.Symbol, loc *ast.Node, indent int, static bool) {
	pdecl := d.firstDecl(prop)
	if d.nonPublic(pdecl) {
		return
	}
	if prop.Flags&ast.SymbolFlagsMethod != 0 || isMethodDecl(pdecl) {
		d.methodMember(prop, prop.Name, pdecl, loc, indent, static)
		return
	}
	d.valueMember(prop, prop.Name, pdecl, loc, indent, static)
}

func (d *docWriter) nonPublic(decl *ast.Node) bool {
	if decl == nil {
		return false
	}
	flags := ast.GetCombinedModifierFlags(decl)
	return flags&ast.ModifierFlagsNonPublicAccessibilityModifier != 0
}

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

func (d *docWriter) methodMember(sym *ast.Symbol, name string, decl *ast.Node, loc *ast.Node, indent int, static bool) {
	prefix := name
	if static || decl != nil && ast.GetCombinedModifierFlags(decl)&ast.ModifierFlagsStatic != 0 {
		prefix = "static " + prefix
	}
	if decl != nil && ast.GetCombinedModifierFlags(decl)&ast.ModifierFlagsAbstract != 0 {
		prefix = "abstract " + prefix
	}
	sigs := d.signatures(sym, checker.SignatureKindCall, decl)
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

func (d *docWriter) valueMember(sym *ast.Symbol, name string, decl *ast.Node, loc *ast.Node, indent int, static bool) {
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

func isVariableDecl(decl *ast.Node) bool {
	return decl != nil && decl.Kind == ast.KindVariableDeclaration
}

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

// constructorString is a constructor's parameters, without the class's type
// parameters or its return type that a construct signature carries.
func (d *docWriter) constructorString(sig *checker.Signature, loc *ast.Node) string {
	text := d.c.SignatureToStringEx(sig, loc, checker.TypeFormatFlagsWriteCallStyleSignature|checker.TypeFormatFlagsNoTruncation, nil)
	if strings.HasPrefix(text, "<") {
		if end := closingAngle(text); end >= 0 {
			text = text[end+1:]
		}
	}
	if i := strings.IndexByte(text, '('); i > 0 {
		text = text[i:]
	}
	if end := closingParen(text); end >= 0 {
		text = text[:end+1]
	}
	return "constructor" + text
}

func closingAngle(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			depth++
		case '>':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func closingParen(s string) int {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '"', '\'', '`':
			quote = ch
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func (d *docWriter) enumMembers(sym *ast.Symbol, decl, loc *ast.Node, indent int) {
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
		d.enumMember(m, loc, indent)
	}
}

func (d *docWriter) enumMember(m *ast.Symbol, loc *ast.Node, indent int) {
	d.line(indent, d.enumMemberLine(m, m.Name, loc))
	text, tags := d.doc(m, nil)
	d.writeDoc(text, tags, indent+1)
}

func (d *docWriter) enumMemberLine(m *ast.Symbol, name string, loc *ast.Node) string {
	line := name
	decl := d.firstDecl(m)
	if decl != nil {
		if v := d.c.GetConstantValue(decl); v != nil {
			line += " = " + fmt.Sprint(v)
		}
	}
	return line
}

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

func (d *docWriter) sigString(sig *checker.Signature, loc *ast.Node) string {
	return d.c.SignatureToStringEx(sig, loc, checker.TypeFormatFlagsNoTruncation, nil)
}

func sortByName(syms []*ast.Symbol) {
	for i := 1; i < len(syms); i++ {
		for j := i; j > 0 && syms[j].Name < syms[j-1].Name; j-- {
			syms[j], syms[j-1] = syms[j-1], syms[j]
		}
	}
}
