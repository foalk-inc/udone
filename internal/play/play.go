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
	"strconv"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/hot"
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
	// Build numbers the builds that succeed, from 1.
	Build int `json:"build,omitempty"`
	// Hot, if not nil, turns a preview that shows the build before into
	// this one in place, as the dev server's HMR does. Without it the
	// preview loads HTML anew.
	Hot *Hot `json:"hot,omitempty"`
}

// Hot is the updates that turn the preview of build Base into this one.
type Hot struct {
	Base    int      `json:"base"`
	Updates []Update `json:"updates"`
}

// Update is one change to the preview, as the dev server tells its page: a
// module's next version ("update"), which only a module that accepts it
// takes, or a style sheet's text ("css").
type Update struct {
	Type string `json:"type"`
	// ID is the file's path from the root, such as /src/App.tsx.
	ID string `json:"id"`
	// URL is the next version of the module.
	URL string `json:"url,omitempty"`
	// CSS is the style sheet's text.
	CSS string `json:"css,omitempty"`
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
	// shown is the last build that succeeded, which the preview may show.
	shown *page
}

// page is what of a build an update of its preview needs.
type page struct {
	build     int
	framework string
	files     map[string]string
	scripts   map[string]script // by file name
}

// scriptKey is all a script's output depends on: the mappable files decide
// where its relative imports lead.
type scriptKey struct {
	framework, name, src, precompiled, mappable string
}

// script is a compiled script with its imports rewritten and its
// import.meta.hot given, the CSS files it imports as modules and as plain
// imports, and the packages it imports.
type script struct {
	code                    string
	cssModules, cssImported []string
	packages                []string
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

	m, nodeEnv := selectMap(rec)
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
	scripts := make(map[string]script)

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
			s.code = hot.WithContext(clientSpecifier, "/"+name, s.code)
		}
		next[k] = s
		scripts[name] = s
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

	shown := &page{framework: req.Framework, files: files, scripts: scripts}
	if b.shown != nil {
		shown.build = b.shown.build
	}
	shown.build++
	doc := buildHTML(m, nodeEnv, entry, files, execMapJSON, shown.build, req.Framework == "react")
	resp := Response{
		OK:        true,
		HTML:      doc,
		Compiled:  compiled,
		ImportMap: displayMapJSON,
		Build:     shown.build,
		Hot:       updates(b.shown, shown),
	}
	b.shown = shown
	return resp
}

// clientSpecifier is the module of the preview that gives modules their
// import.meta.hot and updates them, internal/hot's.
const clientSpecifier = "@udone/client"

// updates is how a preview of prev becomes next in place, as the dev server
// updates its page: each module edited takes its next version if it accepts
// it, and each style sheet its text. It is nil where the dev server would
// reload the page, or the page itself changes: a module that does not
// accept updates, a file added, removed or renamed, an edit to index.html,
// package.json or a JSON file, of a style sheet imported as a CSS module, or
// of the packages a module imports.
func updates(prev, next *page) *Hot {
	if prev == nil || prev.framework != next.framework || !slices.Equal(slices.Sorted(maps.Keys(prev.files)), slices.Sorted(maps.Keys(next.files))) {
		return nil
	}
	cssModules, cssImported := next.styles()
	if prevModules, prevImported := prev.styles(); !maps.Equal(cssModules, prevModules) || !maps.Equal(cssImported, prevImported) {
		return nil
	}
	linked := linkedStyles(next.files)
	h := &Hot{Base: prev.build, Updates: []Update{}}
	for _, name := range slices.Sorted(maps.Keys(next.files)) {
		src := next.files[name]
		if prev.files[name] == src {
			continue
		}
		id := "/" + name
		switch ext := path.Ext(name); {
		case name == "index.html" || name == "package.json" || ext == ".json":
			return nil
		case ext == ".css":
			if cssModules[name] {
				return nil
			}
			if linked[name] || cssImported[name] {
				h.Updates = append(h.Updates, Update{Type: "css", ID: id, CSS: src})
			}
		default:
			s := next.scripts[name]
			if !strings.Contains(s.code, "import.meta.hot") || !slices.Equal(s.packages, prev.scripts[name].packages) {
				return nil
			}
			// A new URL, so that the module is evaluated again even if its
			// code was that of an earlier version.
			h.Updates = append(h.Updates, Update{Type: "update", ID: id, URL: moduleURL(name, s.code) + "?t=" + strconv.Itoa(next.build)})
		}
	}
	return h
}

// styles are the style sheets that the page's modules import as CSS modules,
// and as plain imports.
func (p *page) styles() (cssModules, cssImported map[string]bool) {
	cssModules, cssImported = make(map[string]bool), make(map[string]bool)
	for _, s := range p.scripts {
		for _, name := range s.cssModules {
			cssModules[name] = true
		}
		for _, name := range s.cssImported {
			cssImported[name] = true
		}
	}
	return cssModules, cssImported
}

// linkedStyles are the style sheets that index.html links, which the page
// has as style elements.
func linkedStyles(files map[string]string) map[string]bool {
	linked := make(map[string]bool)
	for _, tag := range linkTag.FindAllString(files["index.html"], -1) {
		if !stylesheetAttr.MatchString(tag) {
			continue
		}
		if m := hrefAttr.FindStringSubmatch(tag); m != nil {
			if norm, err := normalizePath(m[1]); err == nil && path.Ext(norm) == ".css" {
				linked[norm] = true
			}
		}
	}
	return linked
}

// moduleURL is the URL of the module name, with code: a data: URL, which
// tells the module's path, for HMR, after the #.
func moduleURL(name, code string) string {
	return dataURL(code) + "#/" + name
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

// selectMap is the development map, as the dev server's, whose packages have
// the hot reload of each framework that has one.
func selectMap(rec importmap.Record) (*importmap.Map, string) {
	return &rec.Map, "development"
}

func compileFile(ctx context.Context, framework, name, src string, precompiled map[string]string) (string, error) {
	ext := path.Ext(name)
	switch framework {
	case "react":
		c := jsx.Compiler{ImportSource: framework, Refresh: true}
		return c.Compile(ctx, path.Base(name), []byte(src))
	case "preact":
		c := jsx.Compiler{ImportSource: framework}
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
	packages := make(map[string]bool)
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
					mu.Lock()
					packages[spec] = true
					mu.Unlock()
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
	s := script{
		code:        code,
		cssModules:  slices.Sorted(maps.Keys(cssModules)),
		cssImported: slices.Sorted(maps.Keys(cssImported)),
		packages:    slices.Sorted(maps.Keys(packages)),
	}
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

	imports[clientSpecifier] = dataURL(hot.Module)
	for _, name := range jsFiles {
		imports["@play/"+name] = moduleURL(name, compiled[name])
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

// buildHTML is the page of build number build. With refresh it has React
// Fast Refresh.
func buildHTML(m *importmap.Map, nodeEnv, entry string, files map[string]string, execMapJSON string, build int, refresh bool) string {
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
	headParts.WriteString(strings.Replace(bridgeScript, "BUILD", strconv.Itoa(build), 1))
	if refresh {
		headParts.WriteString("<script>" + hot.Refresh + "</script>\n")
	}

	entryJSON, _ := json.Marshal("@play/" + entry)
	entryScript := `<script type="module">` + "\n" +
		`import(` + string(entryJSON) + `).then(() => parent.postMessage({ source: "udone-play", type: "ready", build: ` + strconv.Itoa(build) + ` }, "*"), (err) => parent.postMessage({ source: "udone-play", type: "error", message: String((err && err.stack) || err) }, "*"));` +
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

// bridgeScript tells the playground what the preview logs and throws, and
// applies the updates it is sent, in order (see Hot), with hot.js's update
// for modules. What it cannot update in place it has the playground load
// anew, as the dev server's page reloads. BUILD is the build's number.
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
  const build = BUILD;
  let reloading = false;
  window.__udoneReload = () => {
    reloading = true;
    post({ type: "reload", build });
  };
  const apply = async (updates) => {
    for (const u of updates) {
      if (reloading) return;
      if (u.type === "css") {
        const sheets = [...document.querySelectorAll("style[data-file], style[data-udone-file]")]
          .filter((s) => "/" + (s.dataset.file || s.dataset.udoneFile) === u.id);
        // Imported by a module not yet run, it would come with its old text.
        if (sheets.length === 0) return window.__udoneReload();
        for (const s of sheets) s.textContent = u.css;
        continue;
      }
      const { update } = await import("@udone/client");
      if (!(await update(u.id, u.url))) return window.__udoneReload();
      console.log("[udone] updated " + u.id);
    }
    if (!reloading) post({ type: "updated" });
  };
  let queue = Promise.resolve();
  window.addEventListener("message", (e) => {
    if (e.source !== parent || !e.data || e.data.source !== "udone-play-host") return;
    queue = queue.then(() => apply(e.data.updates)).catch((err) => {
      post({ type: "error", message: String((err && err.stack) || err) });
    });
  });
})();
</script>
`
