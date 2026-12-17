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
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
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

// Builder compiles playground files into srcdoc HTML. It keeps what it made of
// each script in its last build, so the next build, after an edit to one file,
// compiles again only that file. The zero value is ready to use; it builds one
// thing at a time.
type Builder struct {
	last map[scriptKey]script
}

// scriptKey is all a script's output depends on: the mappable files decide
// where its relative imports lead.
type scriptKey struct {
	framework, name, src, precompiled, mappable string
}

// script is a compiled script with its imports rewritten, and the CSS files
// it imports as modules and as plain imports.
type script struct {
	code                    string
	cssModules, cssImported []string
}

// Build compiles the playground files and assembles a self-contained srcdoc HTML
// document using the embedded import map for the chosen framework.
func (b *Builder) Build(ctx context.Context, req Request) Response {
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
	mappable := make(map[string]bool, len(names))
	for _, name := range names {
		if ext := path.Ext(name); name != "index.html" && name != "package.json" && (ext == ".css" || ext == ".json" || ext == ".js" || ext == ".mjs" || importmap.Compiled(ext)) {
			mappable[name] = true
		}
	}
	mappableKey := strings.Join(slices.Sorted(maps.Keys(mappable)), "\n")
	key := func(name string) scriptKey {
		return scriptKey{req.Framework, name, files[name], precompiled[name], mappableKey}
	}
	next := make(map[scriptKey]script)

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
			if _, ok := b.last[key(name)]; ok {
				jsFiles = append(jsFiles, name)
				continue
			}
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

	cssModules := make(map[string]bool)
	cssImported := make(map[string]bool)
	for _, name := range jsFiles {
		k := key(name)
		s, ok := b.last[k]
		if !ok {
			var err error
			s, err = rewriteRelativeImports(name, compiled[name], mappable)
			if err != nil {
				return fail(err.Error())
			}
		}
		next[k] = s
		compiled[name] = s.code
		for _, css := range s.cssModules {
			cssModules[css] = true
		}
		for _, css := range s.cssImported {
			cssImported[css] = true
		}
	}
	b.last = next

	execMapJSON, err := buildExecutableImportMap(m, nodeEnv, compiled, files, jsFiles, cssFiles, cssModules, cssImported, jsonFiles)
	if err != nil {
		return fail(err.Error())
	}
	displayMapJSON, err := buildDisplayImportMap(m)
	if err != nil {
		return fail(err.Error())
	}

	doc := buildHTML(m, nodeEnv, entry, files, execMapJSON)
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

func rewriteRelativeImports(name, code string, mappable map[string]bool) (script, error) {
	dir := path.Dir(name)
	var mu sync.Mutex
	changed := false
	cssModules := make(map[string]bool)
	cssImported := make(map[string]bool)
	resolveDir := os.TempDir()
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: code, ResolveDir: resolveDir, Sourcefile: name, Loader: api.LoaderJS},
		AbsWorkingDir: resolveDir,
		Bundle:        true, Write: false, TreeShaking: api.TreeShakingFalse,
		Platform: api.PlatformNeutral, Format: api.FormatESModule, Charset: api.CharsetUTF8,
		TsconfigRaw: "{}",
		LogLevel:    api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "play", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Kind == api.ResolveEntryPoint {
					return api.OnResolveResult{}, nil
				}
				spec := args.Path
				if spec != "." && spec != ".." && !strings.HasPrefix(spec, "./") && !strings.HasPrefix(spec, "../") {
					return api.OnResolveResult{Path: spec, External: true}, nil
				}
				target := path.Clean(path.Join(dir, spec))
				if target == ".." || strings.HasPrefix(target, "../") {
					return api.OnResolveResult{}, fmt.Errorf("%s: cannot import %q outside playground", name, spec)
				}
				resolved, found := resolveFile(target, mappable)
				if !found {
					return api.OnResolveResult{}, fmt.Errorf("%s: cannot find %q", name, spec)
				}
				ext := path.Ext(resolved)
				withType := args.With["type"]
				if ext == ".json" && withType != "json" {
					return api.OnResolveResult{}, fmt.Errorf(`%s imports %q, which a browser takes only as: with { type: "json" }`, name, spec)
				}
				mu.Lock()
				changed = true
				outSpec := "@play/" + resolved
				if ext == ".css" {
					if withType == "css" {
						outSpec = "@play-css/" + resolved
						cssModules[resolved] = true
					} else {
						cssImported[resolved] = true
					}
				}
				mu.Unlock()
				return api.OnResolveResult{Path: outSpec, External: true}, nil
			})
		}}},
	})
	for _, e := range result.Errors {
		if e.PluginName == "play" {
			return script{}, fmt.Errorf("%s", e.Text)
		}
	}
	if len(result.Errors) > 0 {
		return script{}, fmt.Errorf("%s: %s", name, result.Errors[0].Text)
	}
	s := script{code: code, cssModules: slices.Sorted(maps.Keys(cssModules)), cssImported: slices.Sorted(maps.Keys(cssImported))}
	if changed {
		s.code = string(result.OutputFiles[0].Contents)
	}
	return s, nil
}

func resolveFile(target string, mappable map[string]bool) (string, bool) {
	if mappable[target] {
		return target, true
	}
	ext := path.Ext(target)
	switch ext {
	case ".js":
		stem := strings.TrimSuffix(target, ext)
		for _, tryExt := range []string{".tsx", ".ts", ".jsx"} {
			if mappable[stem+tryExt] {
				return stem + tryExt, true
			}
		}
	case ".jsx":
		stem := strings.TrimSuffix(target, ext)
		if mappable[stem+".tsx"] {
			return stem + ".tsx", true
		}
	case ".mjs":
		stem := strings.TrimSuffix(target, ext)
		if mappable[stem+".ts"] {
			return stem + ".ts", true
		}
	case ".ts", ".tsx", ".css", ".json":
	default:
		for _, tryExt := range []string{".tsx", ".ts", ".jsx", ".js", ".mjs"} {
			if mappable[target+tryExt] {
				return target + tryExt, true
			}
		}
		for _, tryExt := range []string{".tsx", ".ts", ".jsx", ".js", ".mjs"} {
			if idx := path.Join(target, "index"+tryExt); mappable[idx] {
				return idx, true
			}
		}
	}
	return "", false
}

func buildExecutableImportMap(m *importmap.Map, nodeEnv string, compiled, files map[string]string, jsFiles, cssFiles []string, cssModules, cssImported map[string]bool, jsonFiles []string) (string, error) {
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
		loaderCode, err := m.Loader(defaultCDN, nodeEnv, nil)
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
	for _, spec := range m.Styles {
		file, integrity, _ := m.Style(spec) // one of Styles
		imports[spec] = dataURL(compat.StyleModule(defaultCDN+file, integrity))
	}

	for _, name := range jsFiles {
		imports["@play/"+name] = dataURL(compiled[name])
	}
	for _, name := range cssFiles {
		if cssImported[name] {
			imports["@play/"+name] = dataURL(cssStyleModule(name, files[name]))
		}
		if cssModules[name] {
			imports["@play-css/"+name] = dataURLWithMIME("text/css", files[name])
		}
	}
	for _, name := range jsonFiles {
		imports["@play/"+name] = dataURLWithMIME("application/json", files[name])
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

func buildHTML(m *importmap.Map, nodeEnv, entry string, files map[string]string, execMapJSON string) string {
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
		headInject := headParts.String()
		if strings.Contains(page, "<!-- importmap -->") {
			page = strings.Replace(page, "<!-- importmap -->", headInject, 1)
		} else if loc := findHeadModuleScript(page); loc >= 0 {
			page = page[:loc] + headInject + page[loc:]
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
			return styleTag(norm, css)
		})
		return page
	}

	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString(headParts.String())
	b.WriteString("</head>\n<body>\n<div id=\"root\"></div>\n")
	b.WriteString(entryScript)
	b.WriteString("\n</body>\n</html>\n")
	return b.String()
}

func findHeadModuleScript(page string) int {
	headEnd := len(page)
	if loc := closeHeadTag.FindStringIndex(page); loc != nil {
		headEnd = loc[0]
	}
	for _, loc := range scriptTag.FindAllStringIndex(page[:headEnd], -1) {
		if moduleAttr.MatchString(page[loc[0]:loc[1]]) {
			return loc[0]
		}
	}
	return -1
}

func cssStyleModule(name, css string) string {
	key, _ := json.Marshal(name)
	body, _ := json.Marshal(css)
	return "if (!document.querySelector('style[data-udone-file=' + JSON.stringify(" + string(key) + ") + ']')) {\n" +
		`  const s = document.createElement("style");` + "\n" +
		"  s.dataset.udoneFile = " + string(key) + ";\n" +
		"  s.textContent = " + string(body) + ";\n" +
		"  document.head.append(s);\n" +
		"}\n"
}

func styleTag(name, css string) string {
	return `<style data-file="` + html.EscapeString(name) + `">` +
		endStyleTag.ReplaceAllString(css, `<\/style`) +
		`</style>`
}

func dataURL(js string) string {
	return dataURLWithMIME("text/javascript", js)
}

func dataURLWithMIME(mime, content string) string {
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString([]byte(content))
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
