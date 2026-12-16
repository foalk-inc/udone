package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/viteenv"
)

// appEntry is the output, relative to the output directory and without .js,
// that joins the entries when the page has more than one.
const appEntry = udone + "/app"

// pathMark starts a string that bundle replaces, in the written files, with
// the URL of an app file relative to the file it is written into: where a
// module asks for its own URL or imports a file that is not a module.
const pathMark = "udone-path:"

// joinNamespace is where the module that joins several entries lives.
const joinNamespace = "udone-join"

// assetNamespace is where an import of an asset becomes the asset's URL.
const assetNamespace = "udone-asset"

// styleNamespace holds empty modules for imported style sheets.
const styleNamespace = "udone-style"

// cssModuleNamespace holds the class names of the CSS modules the app imports.
const cssModuleNamespace = "udone-css-module"

// packageSheet starts, in styles, a style sheet of a package, by the specifier
// the app imports it by.
const packageSheet = "npm:"

// styleMark starts the external path for dynamic CSS imports, which bundle
// replaces with Promise.resolve({}).
const styleMark = "udone-style:"

var dynamicStyleImport = regexp.MustCompile(`import\("` + regexp.QuoteMeta(styleMark) + `([^"]*)"\)`)

// marked is a string bundle writes for pathMark, which esbuild prints in
// double quotes because it holds none.
var marked = regexp.MustCompile(`"` + regexp.QuoteMeta(pathMark) + `([^"]*)"`)

// bundled is what bundle made.
type bundled struct {
	// script is, relative to the output, the file that holds the app's
	// modules.
	script string
	// entries maps each entry, relative to the app, to the file written for
	// it, relative to the output: script, or a file that imports it. An
	// entry split makes chunks for is here once name names them.
	entries map[string]string
	// styles are the style sheets the app's modules import, relative to the
	// app or, after packageSheet, by the specifier of a package's, in the
	// order they apply.
	styles []string
	// files are what write writes: code by its name relative to the output.
	files map[string]string
	// preload are the files, relative to the output, that the page's script
	// imports, which the page declares up front.
	preload []string
	// awaits holds the app's modules, relative to the app, that await at
	// the top.
	awaits map[string]bool
	// mapped maps the specifiers the files import each other by to the
	// files, relative to the output, for the import map.
	mapped map[string]string
	// unnamed are the chunks split made, which name names and puts in files,
	// mapped, script, entries and preload.
	unnamed []unnamedChunk
	// loads are, by the lazy module an import() loads, relative to the app,
	// what the import() starts loading at once.
	loads map[string]lazyLoad
	// imports are the package specifiers the modules import, which the
	// bundle leaves to the import map.
	imports map[string]bool
	// rewritten is whether the bundle changed a module's code before esbuild
	// read it, giving it the env or its own URL, and with it, perhaps, what
	// the module imports.
	rewritten bool
}

// entryNames are the entries, relative to the app, that b writes files
// for, named yet or not.
func (b *bundled) entryNames() []string {
	names := slices.Collect(maps.Keys(b.entries))
	for _, ch := range b.unnamed {
		if ch.entry != "" {
			names = append(names, ch.entry)
		}
	}
	return names
}

// write writes the files of b into outDir.
func (b *bundled) write(outDir string) error {
	for _, name := range slices.Sorted(maps.Keys(b.files)) {
		if err := writeFile(outDir, name, b.files[name]); err != nil {
			return err
		}
	}
	return nil
}

// covers reports whether made has every package the bundle imports, which
// spares the build importmap.WalkApp. It cannot stand in for the walk when
// the bundle rewrote a module, which the walk reads as compiled, nor when
// made has barrels, whose names the walk reads; then it reports false.
func (b *bundled) covers(made *importmap.Map) bool {
	if b.rewritten || len(made.Barrels) > 0 {
		return false
	}
	for specifier := range b.imports {
		if _, ok := made.Imports[specifier]; !ok {
			return false
		}
	}
	return true
}

// bundle bundles the app's own modules, which the entries reach through
// static imports and import(), into one file, so that a large app needs as
// few requests as a small one. Packages are never bundled: their imports
// stay bare, for the import map to resolve. A relative import of a file that
// is not JavaScript or compiled stays an import of that file, which copyApp
// writes.
//
// One entry is written where its own module would be: src/main.tsx as
// src/main.js. Several entries are joined in udone/app.js, and each one's
// own file only imports it: modules run once, in the order of the entries.
// The join starts each entry with import(), so that, as with separate
// scripts, one that awaits at the top or throws does not hold up the next.
//
// Every file bundle makes is named by its content, as src/main.1a2b3c4d.js,
// so that a host can keep it for good; index.html, which names them, is
// revalidated.
//
// esbuild keeps what the browser would do with the separate files: every
// module keeps its own scope, the app's modules run in the same order,
// circular imports and live bindings work, and a module that an import()
// reaches runs only when that import() does, though its code is in the same
// file. Not so the packages: they are imports of the one file, so they all
// load and run before the app's first module, even those only an import()
// needs.
//
// bundle writes nothing; bundled.write does.
func bundle(ctx context.Context, c compiler, env viteenv.Env, appDir, outDir string, entries []string) (*bundled, error) {
	made := &bundled{entries: map[string]string{}, files: map[string]string{}, mapped: map[string]string{}, loads: map[string]lazyLoad{}, awaits: map[string]bool{}, imports: map[string]bool{}}
	relEntries := make([]string, len(entries))
	for i, entry := range entries {
		rel, err := filepath.Rel(appDir, entry)
		if err != nil {
			return nil, err
		}
		relEntries[i] = filepath.ToSlash(rel)
	}
	script, input := appEntry+".js", "app"
	if len(entries) == 1 {
		script, input = builtName(relEntries[0]), entries[0]
	}
	points := []api.EntryPoint{{InputPath: input, OutputPath: strings.TrimSuffix(script, path.Ext(script))}}
	options := api.BuildOptions{
		EntryPointsAdvanced: points,
		AbsWorkingDir:       appDir,
		Outdir:              outDir,
		Bundle:              true, Write: false, Metafile: true,
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		// Unescaped, so that relativePaths reads app files' names as they are;
		// a module script is always UTF-8.
		Charset:          api.CharsetUTF8,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true,
		LegalComments: api.LegalCommentsNone,
		LogLevel:      api.LogLevelSilent,
		TsconfigRaw:   compat.Tsconfig(appDir),
	}
	b, ok := c.(bundler)
	loads := ok && b.Bundle(&options)
	options.Plugins = []api.Plugin{appModules(ctx, c, loads, env, appDir, relEntries, made, nil)}
	result := api.Build(options)
	if len(result.Errors) > 0 {
		return nil, bundleError(appDir, result.Errors[0])
	}
	if len(entries) == 1 {
		var meta metaInputs
		if err := json.Unmarshal([]byte(result.Metafile), &meta); err != nil {
			return nil, err
		}
		if ok, err := split(ctx, c, loads, env, appDir, outDir, relEntries[0], &meta, options, made); err != nil || ok {
			return made, err
		}
	}
	// Without code splitting, and with every other file external, the one
	// entry makes one file.
	if len(result.OutputFiles) != 1 {
		return nil, fmt.Errorf("bundling the app made %d files, not one", len(result.OutputFiles))
	}
	styles, err := bundleStyles(result.Metafile, appDir, entries)
	if err != nil {
		return nil, err
	}
	made.styles = styles
	code, err := shareImports(string(result.OutputFiles[0].Contents), options)
	if err != nil {
		return nil, err
	}
	code = dynamicStyleImport.ReplaceAllString(code, "Promise.resolve({})")
	code = relativePaths(code, path.Dir(script))
	made.script = contentName(script, code)
	made.files[made.script] = code
	if len(entries) == 1 {
		made.entries[relEntries[0]] = made.script
		return made, nil
	}
	for _, entry := range relEntries {
		out := builtName(entry)
		quotedURL, _ := json.Marshal(relativeURL(path.Dir(out), made.script))
		code := `import ` + string(quotedURL) + `;`
		made.entries[entry] = contentName(out, code)
		made.files[made.entries[entry]] = code
	}
	return made, nil
}

// appModules resolves and loads the app's modules for esbuild, as the
// browser would find them: by the exact file an import names. It notes in
// made the packages they import, as importmap.WalkApp finds them, and whether
// it rewrote one. With loads, esbuild compiles the files that c would, as c
// would (see bundler), but for those it may rewrite. With s, it builds the
// chunks s plans, each holding only its own modules.
func appModules(ctx context.Context, c compiler, loads bool, env viteenv.Env, appDir string, entries []string, made *bundled, s *splitter) api.Plugin {
	var mu sync.Mutex
	return api.Plugin{Name: "app", Setup: func(b api.PluginBuild) {
		resolve := compat.Resolver(b, appDir)
		if s != nil {
			s.setup(b, appDir)
		}
		b.OnResolve(api.OnResolveOptions{Filter: `^app$`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
			if args.Kind != api.ResolveEntryPoint {
				return api.OnResolveResult{}, nil
			}
			return api.OnResolveResult{Path: "app", Namespace: joinNamespace}, nil
		})
		b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: joinNamespace}, func(api.OnLoadArgs) (api.OnLoadResult, error) {
			var code strings.Builder
			for _, entry := range entries {
				quoted, _ := json.Marshal(href(entry))
				code.WriteString(`import(` + string(quoted) + `).catch(reportError);` + "\n")
			}
			joined := code.String()
			return api.OnLoadResult{Contents: &joined, ResolveDir: appDir, Loader: api.LoaderJS}, nil
		})
		b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
			if args.Kind == api.ResolveEntryPoint || compat.Probing(args) {
				return api.OnResolveResult{}, nil
			}
			importer := args.Importer
			if rel, err := filepath.Rel(appDir, importer); err == nil && filepath.IsLocal(rel) {
				importer = filepath.ToSlash(rel)
			}
			file, ok := resolve(args)
			switch {
			case !ok && (args.Path == "." || args.Path == ".." || strings.HasPrefix(args.Path, "./") || strings.HasPrefix(args.Path, "../")):
				return api.OnResolveResult{}, fmt.Errorf("%s imports %q, which is not a file of the app", importer, args.Path)
			case !ok && path.Ext(args.Path) == ".css" && len(args.With) == 0 && !strings.HasPrefix(args.Path, "/") && !strings.Contains(args.Path, ":"):
				// A style sheet of a package, linked from index.html too.
				if args.Kind == api.ResolveJSDynamicImport {
					return api.OnResolveResult{Path: styleMark + packageSheet + args.Path, External: true}, nil
				}
				return api.OnResolveResult{Path: packageSheet + args.Path, Namespace: styleNamespace, SideEffects: api.SideEffectsFalse}, nil
			case !ok:
				// Packages, for the import map, and URLs.
				if !strings.HasPrefix(args.Path, ".") && !strings.HasPrefix(args.Path, "/") && !strings.Contains(args.Path, "://") {
					mu.Lock()
					made.imports[args.Path] = true
					mu.Unlock()
					if s != nil {
						s.notePackage(appDir, args)
					}
					// Marked, for shareImports to find.
					return api.OnResolveResult{Path: packageMark + args.Path, External: true}, nil
				}
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			}
			// As dev serves the app's modules: see compat.Rewrite.
			rel, err := filepath.Rel(appDir, file)
			if err != nil {
				return api.OnResolveResult{}, err
			}
			rel, with := filepath.ToSlash(rel), len(args.With) > 0
			if !strings.HasPrefix(rel, "src/") {
				return api.OnResolveResult{}, fmt.Errorf("%s imports %q, which is outside src: only what is under src is served", importer, args.Path)
			}
			if compat.IsTest(rel) {
				return api.OnResolveResult{}, fmt.Errorf("%s imports %q, which is a test: tests are not part of the app", importer, args.Path)
			}
			switch {
			case with:
				// The web's own kind of import, of a file copyApp copies.
				return api.OnResolveResult{Path: pathMark + builtName(rel), External: true}, nil
			case compat.IsCSSModule(rel):
				// Its classes are bundled in; its sheet is linked from
				// index.html.
				return api.OnResolveResult{Path: rel, Namespace: cssModuleNamespace}, nil
			case compat.IsAsset(rel):
				// Bundled in as the asset's URL, which copyApp copies.
				return api.OnResolveResult{Path: rel, Namespace: assetNamespace}, nil
			case path.Ext(rel) == ".css":
				// Linked from index.html instead.
				if args.Kind == api.ResolveJSDynamicImport {
					return api.OnResolveResult{Path: styleMark + rel, External: true}, nil
				}
				return api.OnResolveResult{Path: rel, Namespace: styleNamespace, SideEffects: api.SideEffectsFalse}, nil
			case module(file) && s != nil:
				return s.resolve(appDir, rel, file, args), nil
			case module(file):
				return api.OnResolveResult{Path: file}, nil
			}
			return api.OnResolveResult{}, fmt.Errorf("%s imports %q, which is not a module a browser can run", importer, args.Path)
		})
		b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: styleNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			empty := "export default {};\n"
			return api.OnLoadResult{Contents: &empty, Loader: api.LoaderJS}, nil
		})
		b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: cssModuleNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			_, classes, err := compat.CSSModule(appDir, args.Path, true)
			return api.OnLoadResult{Contents: &classes, Loader: api.LoaderJS}, err
		})
		b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: assetNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			// Its URL is the file's own, as in dev.
			code := compat.AssetURL(pathMark + args.Path)
			return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS}, nil
		})
		b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "file"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			source, err := os.ReadFile(args.Path)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			rel, err := filepath.Rel(appDir, args.Path)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			code, loader := string(source), api.LoaderJS
			switch {
			case !importmap.Compiled(filepath.Ext(args.Path)):
			case loads && !strings.Contains(code, "import.meta"):
				// Neither the env nor ownURL rewrites it.
				loader = jsx.Loader(args.Path)
			default:
				code, err = c.Compile(ctx, filepath.Base(args.Path), source)
			}
			compiled := code
			if err == nil {
				code, err = env.Module(filepath.ToSlash(rel), code)
			}
			if err == nil {
				code, err = ownURL(code, builtName(filepath.ToSlash(rel)))
			}
			if err != nil {
				return api.OnLoadResult{}, fmt.Errorf("%s: %w", filepath.ToSlash(rel), err)
			}
			awaits := made.awaits != nil && topLevelAwait(code, loader)
			mu.Lock()
			made.rewritten = made.rewritten || code != compiled
			if awaits {
				made.awaits[filepath.ToSlash(rel)] = true
			}
			mu.Unlock()
			// It is a module, as the browser runs it, though it has no import
			// or export: else esbuild takes one that names module or exports,
			// or that only import() reaches, for CommonJS and wraps it.
			code += "\nexport {};"
			return api.OnLoadResult{Contents: &code, Loader: loader, ResolveDir: filepath.Dir(args.Path)}, nil
		})
	}}
}

// topLevelAwait reports whether the module code, which loader reads, awaits
// at the top, as esbuild finds it.
func topLevelAwait(code string, loader api.Loader) bool {
	if !strings.Contains(code, "await") {
		return false
	}
	result := api.Transform(code, api.TransformOptions{Loader: loader, Format: api.FormatCommonJS})
	return slices.ContainsFunc(result.Errors, func(m api.Message) bool { return strings.Contains(m.Text, "Top-level await") })
}

// ownURL keeps import.meta.url in code the URL of the module's own file,
// built, rather than of the file it is bundled into, and has
// import.meta.resolve resolve a relative URL against it. esbuild replaces the
// expressions, not text in strings or comments.
func ownURL(code, built string) (string, error) {
	if !strings.Contains(code, "import.meta.url") && !strings.Contains(code, "import.meta.resolve") {
		return code, nil
	}
	// The bundle renames them apart in each module, and drops what is unused.
	const url, resolve = "__udoneModuleURL", "__udoneResolve"
	result := api.Transform(code, api.TransformOptions{
		Loader: api.LoaderJS, Format: api.FormatDefault,
		Define: map[string]string{"import.meta.url": url, "import.meta.resolve": resolve},
	})
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	// A bare specifier is the import map's to resolve.
	quotedMark, _ := json.Marshal(pathMark + built)
	return `const ` + url + `=/* @__PURE__ */new URL(` + string(quotedMark) + `,import.meta.url).href;` +
		`const ` + resolve + `=s=>/^\.{0,2}\//.test(s)?new URL(s,` + url + `).href:import.meta.resolve(s);` +
		string(result.Code), nil
}

// bundleStyles walks the esbuild metafile inputs in source import order and
// returns the unique style sheets imported by the bundle.
func bundleStyles(rawMeta, appDir string, entries []string) ([]string, error) {
	var meta struct {
		Inputs map[string]struct {
			Imports []struct {
				Path string `json:"path"`
			} `json:"imports"`
		} `json:"inputs"`
	}
	if err := json.Unmarshal([]byte(rawMeta), &meta); err != nil {
		return nil, err
	}
	var styles []string
	seen := map[string]bool{}
	var visit func(key string)
	visit = func(key string) {
		if seen[key] {
			return
		}
		seen[key] = true
		sheet, ok := strings.CutPrefix(key, styleNamespace+":")
		if !ok {
			sheet, ok = strings.CutPrefix(key, cssModuleNamespace+":")
		}
		if ok {
			if !slices.Contains(styles, sheet) {
				styles = append(styles, sheet)
			}
			return
		}
		if sheet, ok := strings.CutPrefix(key, styleMark); ok {
			if !slices.Contains(styles, sheet) {
				styles = append(styles, sheet)
			}
			return
		}
		for _, imp := range meta.Inputs[key].Imports {
			visit(imp.Path)
		}
	}
	if len(entries) == 1 {
		if rel, err := filepath.Rel(appDir, entries[0]); err == nil {
			visit(filepath.ToSlash(rel))
		}
	} else {
		visit(joinNamespace + ":app")
	}
	return styles, nil
}

// module reports whether the app file is a module that is bundled.
func module(file string) bool {
	ext := filepath.Ext(file)
	return ext == ".js" || ext == ".mjs" || importmap.Compiled(ext)
}

// bundleError names the app file an esbuild error comes from. The plugin's
// own errors name it already.
func bundleError(appDir string, m api.Message) error {
	if err, ok := m.Detail.(error); ok && m.PluginName != "" {
		return err
	}
	text := compat.CSSModuleError(m.Text)
	if m.Location == nil {
		return errors.New(text)
	}
	file := m.Location.File
	if rel, err := filepath.Rel(appDir, file); err == nil && filepath.IsLocal(rel) {
		file = rel
	}
	return fmt.Errorf("%s: %s", filepath.ToSlash(file), text)
}

// relativePaths replaces each marked app file with its URL relative to dir,
// the directory of the file the code is written into.
func relativePaths(code, dir string) string {
	return marked.ReplaceAllStringFunc(code, func(found string) string {
		quoted, _ := json.Marshal(relativeURL(dir, marked.FindStringSubmatch(found)[1])) // not actionable: a string always marshals
		return string(quoted)
	})
}

// relativeURL is the URL of the file target from the directory dir, both
// relative to the output.
func relativeURL(dir, target string) string {
	rel, err := filepath.Rel(filepath.FromSlash(dir), filepath.FromSlash(target))
	if err != nil {
		return target // both are relative to the output, so Rel does not fail
	}
	rel = filepath.ToSlash(rel)
	if !strings.HasPrefix(rel, "../") {
		rel = "./" + rel
	}
	return rel
}

// contentName is name with the start of the SHA-256 of code before its
// extension: src/main.js as src/main.1a2b3c4d.js.
func contentName(name, code string) string {
	sum := sha256.Sum256([]byte(code))
	ext := path.Ext(name)
	return strings.TrimSuffix(name, ext) + "." + hex.EncodeToString(sum[:4]) + ext
}

// writeFile writes code at rel below outDir.
func writeFile(outDir, rel, code string) error {
	target := filepath.Join(outDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(code), 0o644)
}

// cachedCompiler compiles each file once, though the build may read the
// app's modules twice: to bundle them, then to check the import map.
//
// If c says what its output depends on besides the file, by a CacheKey
// method, and pack and esbuild are not empty, it also keeps what c compiles
// in the file pack, by a hash of esbuild's version, that key, the file's name
// and its source, so that the next build reads a file it has not changed
// instead of compiling it again. The pack is one file for the whole app, read
// on first use and written by keep: a thousand modules kept as a thousand
// files cost more to write than to compile.
type cachedCompiler struct {
	c       compiler
	pack    string
	esbuild string // the version of esbuild, as esbuildVersion gives it

	once sync.Once
	kept map[string]string // the pack as read, by entry; read-only after once

	mu       sync.Mutex
	done     map[string]string // by name and source
	used     map[string]string // by entry: what keep writes
	compiled bool              // whether c compiled a file it keeps
}

var _ compiler = (*cachedCompiler)(nil)

// keyed is a compiler whose output depends only on the file and on what
// CacheKey returns, given the same esbuild; an empty key keeps nothing.
type keyed interface {
	CacheKey() string
}

// bundler is a compiler that esbuild's own loaders can stand in for in the
// bundle, as jsx.Compiler can: Bundle sets the bundle's options to compile
// each file, loaded by jsx.Loader, as Compile would, if it reports true.
type bundler interface {
	Bundle(options *api.BuildOptions) bool
}

var _ bundler = (*cachedCompiler)(nil)

// Bundle is that of cc's compiler, if it has one. What the bundle compiles
// itself is not kept: reading it back would cost the bundle a parse all the
// same.
func (cc *cachedCompiler) Bundle(options *api.BuildOptions) bool {
	b, ok := cc.c.(bundler)
	return ok && b.Bundle(options)
}

func (cc *cachedCompiler) Compile(ctx context.Context, name string, source []byte) (string, error) {
	key := name + "\x00" + string(source)
	cc.mu.Lock()
	code, ok := cc.done[key]
	cc.mu.Unlock()
	if ok {
		return code, nil
	}
	entry := cc.entry(name, source)
	if entry != "" {
		cc.once.Do(cc.read)
		code, ok = cc.kept[entry]
	}
	read := ok
	if !ok {
		var err error
		if code, err = cc.c.Compile(ctx, name, source); err != nil {
			return "", err // not kept: it may be the context's
		}
	}
	cc.mu.Lock()
	defer cc.mu.Unlock()
	if cc.done == nil {
		cc.done, cc.used = map[string]string{}, map[string]string{}
	}
	cc.done[key] = code
	if entry != "" {
		cc.used[entry] = code
		cc.compiled = cc.compiled || !read
	}
	return code, nil
}

// entry is the key in the pack of what compiling source as name gives, or ""
// if cc keeps nothing.
func (cc *cachedCompiler) entry(name string, source []byte) string {
	k, ok := cc.c.(keyed)
	if !ok || cc.pack == "" || cc.esbuild == "" || k.CacheKey() == "" {
		return ""
	}
	key := sha256.New()
	key.Write([]byte(cc.esbuild + "\x00" + k.CacheKey() + "\x00" + name + "\x00"))
	key.Write(source)
	return hex.EncodeToString(key.Sum(nil))
}

// packHeader starts a pack. Each entry follows it: its key, a space, the
// length of its code in bytes and a newline, then the code.
const packHeader = "udone compiled 1\n"

// read reads the pack into kept. A pack it cannot read whole is left out.
func (cc *cachedCompiler) read() {
	data, err := os.ReadFile(cc.pack)
	if err != nil {
		return
	}
	rest, ok := strings.CutPrefix(string(data), packHeader)
	if !ok {
		return
	}
	kept := map[string]string{}
	for rest != "" {
		line, after, ok := strings.Cut(rest, "\n")
		entry, size, _ := strings.Cut(line, " ")
		n, err := strconv.Atoi(size)
		if !ok || err != nil || n < 0 || n > len(after) {
			return
		}
		kept[entry], rest = after[:n], after[n:]
	}
	cc.kept = kept
}

// keep writes into the pack what this build compiled and read, if it
// compiled anything: then the pack holds what the next build of the same
// files reads, and no more.
func (cc *cachedCompiler) keep() {
	cc.mu.Lock()
	defer cc.mu.Unlock()
	if !cc.compiled {
		return
	}
	var b strings.Builder
	b.WriteString(packHeader)
	for _, entry := range slices.Sorted(maps.Keys(cc.used)) {
		code := cc.used[entry]
		b.WriteString(entry + " " + strconv.Itoa(len(code)) + "\n" + code)
	}
	keep(cc.pack, []byte(b.String()))
}
