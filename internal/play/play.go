// Package play builds browser-ready srcdoc HTML and inspector metadata for
// the udone playground without touching the filesystem.
package play

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/jsx"
)

const defaultCDN = "https://cdn.jsdelivr.net/npm/"

//go:embed importmaps/*.json
var embeddedImportMaps embed.FS

// Request describes a playground build.
type Request struct {
	Framework   string            `json:"framework"`
	Files       map[string]string `json:"files"`
	Precompiled map[string]string `json:"precompiled,omitempty"`
}

// Response is the result of Build.
type Response struct {
	OK        bool              `json:"ok"`
	HTML      string            `json:"html,omitempty"`
	Compiled  map[string]string `json:"compiled,omitempty"`
	ImportMap string            `json:"importMap,omitempty"`
	Error     string            `json:"error,omitempty"`
}

var (
	wrapperCJSPath = regexp.MustCompile(`from "(?:\.\./)+cjs\.js"`)
	endStyleTag    = regexp.MustCompile(`(?i)</style`)
	scriptTag      = regexp.MustCompile(`(?is)<script\b[^>]*>\s*</script>|<script\b[^>]*/>`)
	moduleAttr     = regexp.MustCompile(`(?i)\btype\s*=\s*["']module["']`)
	srcAttr        = regexp.MustCompile(`(?i)\bsrc\s*=\s*["']([^"']+)["']`)
	linkTag        = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	stylesheetAttr = regexp.MustCompile(`(?i)\brel\s*=\s*["']stylesheet["']`)
	hrefAttr       = regexp.MustCompile(`(?i)\bhref\s*=\s*["']([^"']+)["']`)
	closeHeadTag   = regexp.MustCompile(`(?i)</head>`)
	closeBodyTag   = regexp.MustCompile(`(?i)</body>`)
)

// Build compiles the playground files and assembles a self-contained srcdoc HTML
// document using the embedded import map for the chosen framework.
func Build(ctx context.Context, req Request) Response {
	if err := ctx.Err(); err != nil {
		return fail(err.Error())
	}
	rec, err := loadRecord(req.Framework)
	if err != nil {
		return fail(err.Error())
	}
	files, err := normalizeFiles(req.Files)
	if err != nil {
		return fail(err.Error())
	}
	entry := detectEntry(files)
	if _, ok := files[entry]; !ok {
		return fail(fmt.Sprintf("entry file %q not found", entry))
	}
	if ext := path.Ext(entry); ext == ".css" || ext == ".html" || ext == ".json" {
		return fail(fmt.Sprintf("entry file %q must be a JavaScript or TypeScript module", entry))
	}

	precompiled, err := normalizePrecompiled(req.Precompiled)
	if err != nil {
		return fail(err.Error())
	}

	m, nodeEnv := selectMap(rec, req.Framework)
	names := slices.Sorted(maps.Keys(files))

	compiled := make(map[string]string)
	var cssFiles []string
	var jsFiles []string
	var jsonFiles []string

	for _, name := range names {
		src := files[name]
		ext := path.Ext(name)
		switch {
		case name == "index.html" || name == "package.json":
			// Non-compiled project files edited in the explorer.
		case ext == ".css":
			cssFiles = append(cssFiles, name)
		case ext == ".json":
			if !json.Valid([]byte(src)) {
				return fail(fmt.Sprintf("%s: invalid JSON", name))
			}
			jsonFiles = append(jsonFiles, name)
		case ext == ".js" || ext == ".mjs":
			compiled[name] = src
			jsFiles = append(jsFiles, name)
		case importmap.Compiled(ext):
			out, err := compileFile(ctx, req.Framework, name, src, precompiled)
			if err != nil {
				return fail(fmt.Sprintf("%s: %v", name, err))
			}
			compiled[name] = out
			jsFiles = append(jsFiles, name)
		default:
			return fail(fmt.Sprintf("%s: unsupported file extension %q", name, ext))
		}
	}

	mappable := make(map[string]bool, len(jsFiles)+len(cssFiles)+len(jsonFiles))
	for _, name := range jsFiles {
		mappable[name] = true
	}
	for _, name := range cssFiles {
		mappable[name] = true
	}
	for _, name := range jsonFiles {
		mappable[name] = true
	}

	for _, name := range jsFiles {
		rewritten, err := rewriteRelativeImports(name, compiled[name], mappable)
		if err != nil {
			return fail(err.Error())
		}
		compiled[name] = rewritten
	}

	execMapJSON, err := buildExecutableImportMap(m, nodeEnv, compiled, files, jsFiles, cssFiles, jsonFiles)
	if err != nil {
		return fail(err.Error())
	}
	displayMapJSON, err := buildDisplayImportMap(m)
	if err != nil {
		return fail(err.Error())
	}

	doc := buildHTML(m, nodeEnv, entry, files, cssFiles, execMapJSON)
	return Response{
		OK:        true,
		HTML:      doc,
		Compiled:  compiled,
		ImportMap: displayMapJSON,
	}
}

func fail(msg string) Response {
	return Response{OK: false, Error: msg}
}

func detectEntry(files map[string]string) string {
	if page, ok := files["index.html"]; ok {
		for _, tag := range scriptTag.FindAllString(page, -1) {
			if !moduleAttr.MatchString(tag) {
				continue
			}
			if m := srcAttr.FindStringSubmatch(tag); m != nil {
				if norm, err := normalizePath(m[1]); err == nil {
					if _, exists := files[norm]; exists {
						return norm
					}
				}
			}
		}
	}
	if _, ok := files["src/main.tsx"]; ok {
		return "src/main.tsx"
	}
	return "main.tsx"
}

func loadRecord(framework string) (importmap.Record, error) {
	switch framework {
	case "react", "preact", "solid":
	default:
		return importmap.Record{}, fmt.Errorf("unknown framework %q (expected react, preact, or solid)", framework)
	}
	data, err := embeddedImportMaps.ReadFile("importmaps/" + framework + ".json")
	if err != nil {
		return importmap.Record{}, fmt.Errorf("load importmap for %s: %w", framework, err)
	}
	var rec importmap.Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return importmap.Record{}, fmt.Errorf("parse importmap for %s: %w", framework, err)
	}
	return rec, nil
}

func selectMap(rec importmap.Record, framework string) (*importmap.Map, string) {
	if framework == "solid" {
		return &rec.Production, "production"
	}
	return &rec.Map, "development"
}

func compileFile(ctx context.Context, framework, name, src string, precompiled map[string]string) (string, error) {
	ext := path.Ext(name)
	switch framework {
	case "react", "preact":
		c := jsx.Compiler{ImportSource: framework, Production: false}
		return c.Compile(ctx, path.Base(name), []byte(src))
	case "solid":
		if ext == ".ts" {
			c := jsx.Compiler{Production: false}
			return c.Compile(ctx, path.Base(name), []byte(src))
		}
		pre, ok := precompiled[name]
		if !ok {
			return "", fmt.Errorf("missing precompiled Solid output for %s", name)
		}
		tsName := strings.TrimSuffix(path.Base(name), ext) + ".ts"
		c := jsx.Compiler{Production: false}
		return c.Compile(ctx, tsName, []byte(pre))
	default:
		return "", fmt.Errorf("unknown framework %q", framework)
	}
}

func normalizeFiles(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("no files provided")
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		norm, err := normalizePath(k)
		if err != nil {
			return nil, fmt.Errorf("invalid file path %q: %w", k, err)
		}
		if _, exists := out[norm]; exists {
			return nil, fmt.Errorf("duplicate file path %q", norm)
		}
		out[norm] = v
	}
	return out, nil
}

func normalizePrecompiled(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		norm, err := normalizePath(k)
		if err != nil {
			return nil, fmt.Errorf("invalid precompiled path %q: %w", k, err)
		}
		out[norm] = v
	}
	return out, nil
}

func normalizePath(p string) (string, error) {
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.TrimLeft(p, "/")
	cleaned := path.Clean(p)
	if cleaned == "." || cleaned == "" || strings.HasPrefix(cleaned, "../") || cleaned == ".." {
		return "", fmt.Errorf("path must stay inside the playground")
	}
	return cleaned, nil
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' || b == '$'
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}

func skipSpace(s string, i int) int {
	for i < len(s) {
		switch s[i] {
		case ' ', '\t', '\r', '\n':
			i++
		default:
			return i
		}
	}
	return i
}

func readQuoted(s string, i int) (val string, end int, ok bool) {
	if i >= len(s) || (s[i] != '\'' && s[i] != '"') {
		return "", i, false
	}
	quote := s[i]
	j := i + 1
	for j < len(s) {
		if s[j] == '\\' {
			j += 2
			continue
		}
		if s[j] == quote {
			return s[i+1 : j], j + 1, true
		}
		if s[j] == '\n' || s[j] == '\r' {
			return "", i, false
		}
		j++
	}
	return "", i, false
}

func rewriteRelativeImports(name, code string, mappable map[string]bool) (string, error) {
	dir := path.Dir(name)
	var out strings.Builder
	last := 0
	var templateBraceDepth []int
	braceDepth := 0

	for i := 0; i < len(code); {
		ch := code[i]

		// Line comment.
		if ch == '/' && i+1 < len(code) && code[i+1] == '/' {
			i += 2
			for i < len(code) && code[i] != '\n' {
				i++
			}
			continue
		}
		// Block comment.
		if ch == '/' && i+1 < len(code) && code[i+1] == '*' {
			i += 2
			for i+1 < len(code) && (code[i] != '*' || code[i+1] != '/') {
				i++
			}
			if i+1 < len(code) {
				i += 2
			} else {
				i = len(code)
			}
			continue
		}
		// String literal.
		if ch == '\'' || ch == '"' {
			if _, end, ok := readQuoted(code, i); ok {
				i = end
			} else {
				i++
			}
			continue
		}
		// Template literal start or continuation after '}'.
		if ch == '`' || (ch == '}' && len(templateBraceDepth) > 0 && braceDepth == templateBraceDepth[len(templateBraceDepth)-1]) {
			if ch == '}' {
				templateBraceDepth = templateBraceDepth[:len(templateBraceDepth)-1]
			}
			i++
			for i < len(code) {
				if code[i] == '\\' {
					i += 2
					continue
				}
				if code[i] == '`' {
					i++
					break
				}
				if code[i] == '$' && i+1 < len(code) && code[i+1] == '{' {
					i += 2
					braceDepth++
					templateBraceDepth = append(templateBraceDepth, braceDepth)
					break
				}
				i++
			}
			continue
		}
		if ch == '{' {
			braceDepth++
			i++
			continue
		}
		if ch == '}' {
			if braceDepth > 0 {
				braceDepth--
			}
			i++
			continue
		}

		if isIdentStart(ch) {
			prev := byte(0)
			if i > 0 {
				prev = code[i-1]
			}
			j := i + 1
			for j < len(code) && isIdentPart(code[j]) {
				j++
			}
			ident := code[i:j]
			if prev != '.' && (ident == "from" || ident == "import") {
				k := skipSpace(code, j)
				if ident == "import" && k < len(code) && code[k] == '(' {
					k = skipSpace(code, k+1)
				}
				if spec, end, ok := readQuoted(code, k); ok {
					if strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../") {
						target := path.Clean(path.Join(dir, spec))
						if target == ".." || strings.HasPrefix(target, "../") {
							return "", fmt.Errorf("%s: cannot import %q outside playground", name, spec)
						}
						resolved, found := resolveFile(target, mappable)
						if !found {
							return "", fmt.Errorf("%s: cannot find %q", name, spec)
						}
						out.WriteString(code[last:k])
						out.WriteString(`"@play/` + resolved + `"`)
						last = end
					}
					i = end
					continue
				}
			}
			i = j
			continue
		}
		i++
	}

	if last == 0 {
		return code, nil
	}
	out.WriteString(code[last:])
	return out.String(), nil
}

func resolveFile(target string, mappable map[string]bool) (string, bool) {
	if mappable[target] {
		return target, true
	}
	ext := path.Ext(target)
	if ext == "" {
		for _, tryExt := range []string{".tsx", ".ts", ".jsx", ".js"} {
			if mappable[target+tryExt] {
				return target + tryExt, true
			}
		}
	}
	if ext == ".js" {
		stem := strings.TrimSuffix(target, ext)
		for _, tryExt := range []string{".tsx", ".ts", ".jsx"} {
			if mappable[stem+tryExt] {
				return stem + tryExt, true
			}
		}
	}
	return "", false
}

func buildExecutableImportMap(m *importmap.Map, nodeEnv string, compiled, files map[string]string, jsFiles, cssFiles, jsonFiles []string) (string, error) {
	imports := make(map[string]string)
	integrity := make(map[string]string)

	for spec, file := range m.Imports {
		imports[spec] = defaultCDN + file
	}
	for written, file := range m.Redirects {
		imports[defaultCDN+written] = defaultCDN + file
	}
	for file, hash := range m.Integrity {
		integrity[defaultCDN+file] = hash
	}

	if len(m.CommonJS) > 0 {
		loaderCode, err := m.Loader(defaultCDN, nodeEnv)
		if err != nil {
			return "", err
		}
		imports["@udone/cjs.js"] = dataURL(loaderCode)
		for _, spec := range m.CommonJS {
			wrapperCode, ok := m.Wrapper(spec)
			if !ok {
				continue
			}
			wrapperCode = wrapperCJSPath.ReplaceAllString(wrapperCode, `from "@udone/cjs.js"`)
			imports[spec] = dataURL(wrapperCode)
		}
		for _, file := range m.Relative {
			wrapperCode, _ := m.Wrapper(file) // a file of Relative has one
			wrapperCode = wrapperCJSPath.ReplaceAllString(wrapperCode, `from "@udone/cjs.js"`)
			imports[defaultCDN+file] = dataURL(wrapperCode)
		}
	}

	for spec, barrel := range m.Barrels {
		imports[spec] = dataURL(barrel.Module)
	}

	for _, name := range jsFiles {
		imports["@play/"+name] = dataURL(compiled[name])
	}
	for _, name := range cssFiles {
		imports["@play/"+name] = dataURL("")
	}
	for _, name := range jsonFiles {
		imports["@play/"+name] = dataURL("export default " + files[name] + ";\n")
	}

	b, err := json.Marshal(map[string]any{
		"imports":   imports,
		"integrity": integrity,
	})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func buildDisplayImportMap(m *importmap.Map) (string, error) {
	imports := make(map[string]string)
	integrity := make(map[string]string)

	for spec, file := range m.Imports {
		imports[spec] = defaultCDN + file
	}
	for _, spec := range m.CommonJS {
		imports[spec] = "/@udone/" + importmap.WrapperPath(spec)
	}
	for spec := range m.Barrels {
		imports[spec] = "/@udone/" + importmap.BarrelPath(spec)
	}
	for written, file := range m.Redirects {
		imports[defaultCDN+written] = defaultCDN + file
	}
	for file, hash := range m.Integrity {
		integrity[defaultCDN+file] = hash
	}

	payload := map[string]any{
		"imports":   imports,
		"integrity": integrity,
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func buildHTML(m *importmap.Map, nodeEnv, entry string, files map[string]string, cssFiles []string, execMapJSON string) string {
	var headParts strings.Builder
	if m.Process {
		headParts.WriteString(`<script>globalThis.process = { env: { NODE_ENV: "` + html.EscapeString(nodeEnv) + `" } };</script>` + "\n")
	}
	headParts.WriteString(`<script type="importmap">`)
	headParts.WriteString(execMapJSON)
	headParts.WriteString("</script>\n")
	for _, file := range m.Preload {
		headParts.WriteString(`<link rel="modulepreload" href="` + html.EscapeString(defaultCDN+file) + `"`)
		if hash := m.Integrity[file]; hash != "" {
			headParts.WriteString(` integrity="` + html.EscapeString(hash) + `"`)
		}
		headParts.WriteString(">\n")
	}
	headParts.WriteString(bridgeScript)

	entryJSON, _ := json.Marshal("@play/" + entry)
	entryScript := `<script type="module">` + "\n" +
		`import(` + string(entryJSON) + `).catch((err) => parent.postMessage({ source: "udone-play", type: "error", message: String((err && err.stack) || err) }, "*"));` +
		"\n</script>"

	if page, ok := files["index.html"]; ok {
		injectedCSS := map[string]bool{}
		page = linkTag.ReplaceAllStringFunc(page, func(tag string) string {
			if !stylesheetAttr.MatchString(tag) {
				return tag
			}
			m := hrefAttr.FindStringSubmatch(tag)
			if m == nil {
				return tag
			}
			norm, err := normalizePath(m[1])
			if err != nil || path.Ext(norm) != ".css" {
				return tag
			}
			css, exists := files[norm]
			if !exists {
				return tag
			}
			injectedCSS[norm] = true
			return styleTag(norm, css)
		})

		var extraCSS strings.Builder
		for _, name := range cssFiles {
			if !injectedCSS[name] {
				extraCSS.WriteString(styleTag(name, files[name]))
				extraCSS.WriteByte('\n')
			}
		}

		headInject := headParts.String() + extraCSS.String()
		if strings.Contains(page, "<!-- importmap -->") {
			page = strings.Replace(page, "<!-- importmap -->", headInject, 1)
		} else if loc := closeHeadTag.FindStringIndex(page); loc != nil {
			page = page[:loc[0]] + headInject + page[loc[0]:]
		} else {
			page = headInject + page
		}

		replacedEntry := false
		page = scriptTag.ReplaceAllStringFunc(page, func(tag string) string {
			if replacedEntry || !moduleAttr.MatchString(tag) {
				return tag
			}
			m := srcAttr.FindStringSubmatch(tag)
			if m == nil {
				return tag
			}
			norm, err := normalizePath(m[1])
			if err != nil || norm != entry {
				return tag
			}
			replacedEntry = true
			return entryScript
		})
		if !replacedEntry {
			if loc := closeBodyTag.FindStringIndex(page); loc != nil {
				page = page[:loc[0]] + entryScript + "\n" + page[loc[0]:]
			} else {
				page += "\n" + entryScript + "\n"
			}
		}
		return page
	}

	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	for _, name := range cssFiles {
		b.WriteString(styleTag(name, files[name]))
		b.WriteByte('\n')
	}
	b.WriteString(headParts.String())
	b.WriteString("</head>\n<body>\n<div id=\"root\"></div>\n")
	b.WriteString(entryScript)
	b.WriteString("\n</body>\n</html>\n")
	return b.String()
}

func styleTag(name, css string) string {
	return `<style data-file="` + html.EscapeString(name) + `">` +
		endStyleTag.ReplaceAllString(css, `<\/style`) +
		`</style>`
}

func dataURL(js string) string {
	return "data:text/javascript;base64," + base64.StdEncoding.EncodeToString([]byte(js))
}

const bridgeScript = `<script>
(() => {
  const post = (payload) => {
    try { parent.postMessage({ source: "udone-play", ...payload }, "*"); } catch {}
  };
  const format = (v) => {
    if (typeof v === "string") return v;
    if (v instanceof Error) return v.stack || v.message || String(v);
    try { const s = JSON.stringify(v); return s === undefined ? String(v) : s; } catch { return String(v); }
  };
  for (const level of ["log", "info", "warn", "error"]) {
    const orig = console[level].bind(console);
    console[level] = (...args) => {
      post({ type: "console", level, args: args.map(format) });
      return orig(...args);
    };
  }
  window.addEventListener("error", (e) => {
    post({ type: "error", message: String((e.error && e.error.stack) || e.message || e) });
  });
  window.addEventListener("unhandledrejection", (e) => {
    post({ type: "error", message: String((e.reason && e.reason.stack) || e.reason || "Unhandled rejection") });
  });
})();
</script>
`
