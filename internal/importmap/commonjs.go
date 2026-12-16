package importmap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The commonjs plugin runs CommonJS package files in the browser as they are
// published: a loader fetches them with their integrity and runs them with
// module, exports, require and process. Each CommonJS specifier gets a small
// ES module, its wrapper, that waits for the loader and re-exports the result.

//go:embed loader.js
var loaderJS string

// LoaderPath is where the loader is, below udone's own files.
const LoaderPath = "cjs.js"

// WrapperPath is where the wrapper of specifier is, below udone's own files.
func WrapperPath(specifier string) string {
	return "cjs/" + specifier + ".js"
}

// Loader is the loader for the map, fetching package files below prefix. The
// packages it runs see nodeEnv as process.env.NODE_ENV. modules gives the
// URL of each CommonJS file that runs as an ES module of its own, as Module
// makes it, which the loader imports instead.
func (r *Map) Loader(prefix, nodeEnv string, modules map[string]string) (string, error) {
	integrity := map[string]string{}
	for file, deps := range r.Requires {
		integrity[file] = r.Integrity[file]
		for _, target := range deps {
			if strings.HasSuffix(target, ".json") {
				if sum, ok := r.Integrity[target]; ok {
					integrity[target] = sum
				}
			}
		}
	}
	if modules == nil {
		modules = map[string]string{}
	}
	config, err := json.Marshal(map[string]any{"prefix": prefix, "nodeEnv": nodeEnv, "requires": r.Requires, "integrity": integrity, "modules": modules})
	if err != nil {
		return "", err
	}
	return "const config = " + string(config) + ";\n" + loaderJS, nil
}

// Wrapper is the ES module for a CommonJS specifier of the record, or for a
// file of Relative, which imports the loader from LoaderPath, its path below
// udone's own files. Its default export is module.exports, or its default
// when the file was compiled from an ES module, as bundlers do; each name in
// Exports is a named export.
func (r *Map) Wrapper(specifier string) (string, bool) {
	file := r.Imports[specifier]
	if !slices.Contains(r.CommonJS, specifier) {
		if !slices.Contains(r.Relative, specifier) {
			return "", false
		}
		file = specifier
	}
	var b strings.Builder
	fmt.Fprintf(&b, "import { load } from %q;\n", strings.Repeat("../", strings.Count(WrapperPath(specifier), "/"))+LoaderPath)
	fmt.Fprintf(&b, "const m = await load(%q);\n", file)
	r.ReExport(&b, file)
	return b.String(), true
}

// ReExport writes the end of an ES module whose m is the module.exports of
// the CommonJS file: the exports of a wrapper of that file.
func (r *Map) ReExport(b *strings.Builder, file string) {
	b.WriteString("export default m != null && typeof m === \"object\" && m.__esModule && \"default\" in m ? m.default : m;\n")
	// Through a local, since a name may be a reserved word, which only
	// export { x as name } allows.
	var names []string
	for i, name := range r.Exports[file] {
		fmt.Fprintf(b, "const _%d = m.%s;\n", i, name)
		names = append(names, fmt.Sprintf("_%d as %s", i, name))
	}
	if len(names) > 0 {
		b.WriteString("export { " + strings.Join(names, ", ") + " };\n")
	}
}

var (
	// exports.name = and module.exports.name =
	assigned = regexp.MustCompile(`(?:^|[^.\w$])(?:module\.)?exports\.([A-Za-z_$][\w$]*)\s*=`)
	// Object.defineProperty(exports, "name"
	defined = regexp.MustCompile(`Object\.defineProperty\(\s*(?:module\.)?exports\s*,\s*["']([A-Za-z_$][\w$]*)["']`)
	// module.exports = { ... }
	literalStart = regexp.MustCompile(`module\.exports\s*=\s*\{`)
	// module.exports = require("./x")
	reexport = regexp.MustCompile(`module\.exports\s*=\s*require\(\s*["']([^"']+)["']\s*\)`)
	key      = regexp.MustCompile(`^\s*([A-Za-z_$][\w$]*)\s*(?::|$)`)
)

// exportNames finds, without running anything, the names the CommonJS file
// sets on its exports, the way Node's cjs-module-lexer does, sorted. A file
// that replaces its exports with another file's gives that file's names, so
// both builds of a package that picks one by NODE_ENV count.
func exportNames(pkgDir string, requires map[string]map[string]string, file string, seen map[string]bool) ([]string, error) {
	if seen[file] {
		return nil, nil
	}
	seen[file] = true
	if _, ok := requires[file]; !ok {
		return nil, nil // an ES module; its names are its own business
	}
	treePath, err := TreePath(file)
	if err != nil {
		return nil, err
	}
	source, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(treePath)))
	if err != nil {
		return nil, err
	}
	text := string(source)
	found := map[string]bool{}
	for _, idx := range assigned.FindAllStringSubmatchIndex(text, -1) {
		if idx[1] < len(text) && text[idx[1]] == '=' {
			continue // comparison (== or ===), not assignment
		}
		found[text[idx[2]:idx[3]]] = true
	}
	for _, m := range defined.FindAllStringSubmatch(text, -1) {
		found[m[1]] = true
	}
	for _, idx := range literalStart.FindAllStringIndex(text, -1) {
		for _, field := range splitTopLevelObjectFields(text[idx[1]:]) {
			if k := key.FindStringSubmatch(field); k != nil {
				found[k[1]] = true
			}
		}
	}
	for _, m := range reexport.FindAllStringSubmatch(text, -1) {
		target, ok := requires[file][m[1]]
		if !ok {
			continue
		}
		names, err := exportNames(pkgDir, requires, target, seen)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			found[name] = true
		}
	}
	delete(found, "default")
	delete(found, "__esModule")
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

// splitTopLevelObjectFields extracts comma-separated top-level entries from an
// object literal body starting just after '{', handling nested braces/brackets/parens
// and skipping line/block comments.
func splitTopLevelObjectFields(s string) []string {
	var fields []string
	var cur strings.Builder
	depth := 1
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			cur.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				i++
				cur.WriteByte(s[i])
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '/' && i+1 < len(s) {
			if s[i+1] == '/' {
				i += 2
				for i < len(s) && s[i] != '\n' {
					i++
				}
				continue
			}
			if s[i+1] == '*' {
				i += 2
				for i+1 < len(s) && (s[i] != '*' || s[i+1] != '/') {
					i++
				}
				i++
				continue
			}
		}
		switch c {
		case '"', '\'', '`':
			quote = c
			cur.WriteByte(c)
		case '{', '[', '(':
			depth++
			cur.WriteByte(c)
		case '}', ']', ')':
			depth--
			if depth == 0 {
				fields = append(fields, cur.String())
				return fields
			}
			cur.WriteByte(c)
		case ',':
			if depth == 1 {
				fields = append(fields, cur.String())
				cur.Reset()
				continue
			}
			cur.WriteByte(c)
		default:
			cur.WriteByte(c)
		}
	}
	return fields
}

// TreePath is the path in the unpacked tree of a file written as
// "name@version/path".
func TreePath(file string) (string, error) {
	if len(file) < 2 {
		return "", fmt.Errorf("invalid package path %q", file)
	}
	at := strings.Index(file[1:], "@")
	if at < 0 {
		return "", fmt.Errorf("invalid package path %q", file)
	}
	at++
	slash := strings.Index(file[at:], "/")
	if slash < 0 {
		return "", fmt.Errorf("invalid package path %q", file)
	}
	slash += at
	tree := file[:at] + file[slash:]
	if !filepath.IsLocal(filepath.FromSlash(tree)) {
		return "", fmt.Errorf("invalid package path %q", file)
	}
	return tree, nil
}
