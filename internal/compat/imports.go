// Package compat lets the app's own modules write imports that a browser does
// not take:
//
//   - as TypeScript resolves them with moduleResolution "bundler", without
//     the extension, naming a folder for its index file, from src through
//     @/, or from the app's root (/src/...). udone compiles TypeScript, and
//     resolves its imports as TypeScript does, with no plugin.
//   - of a style sheet, as bundlers allow, which adds it to the page. It is
//     rewritten to a module beside the sheet that adds it once, however many
//     modules import it.
//
// Each import is rewritten to the file it means. Only the app's modules are
// rewritten; packages are served as published.
//
// An import of an asset, such as an image, needs no plugin: it is rewritten
// to the web's own way of naming the file, new URL("./logo.svg",
// import.meta.url).href, which means the same.
package compat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/localpkg"
)

// probe marks a resolution that Resolve asked for, so that the OnResolve
// handlers it passes through leave it to esbuild.
type probe struct{}

// Probing reports whether args are of a resolution that Resolve asked for.
func Probing(args api.OnResolveArgs) bool {
	_, ok := args.PluginData.(probe)
	return ok
}

// Resolver returns a function that resolves an import as a bundler would, one
// from the app's root (/src/...) included, and returns the file of the app,
// or of one of its local packages, it means. It reports false for a package
// of npm and for what resolves to nothing. A local package reaches only its
// own files, and other local packages by their names: any other file it
// imports resolves to nothing.
//
// It resolves each specifier once per directory and kind of import. Each
// resolution esbuild does for a plugin starts with nothing cached, and so
// lists every directory from the importer's up and checks each entry for a
// link: in an app of many modules, every one of which imports react, that
// grew with the square of the app's size.
func Resolver(b api.PluginBuild, appDir string) func(api.OnResolveArgs) (string, bool) {
	packages, _ := localpkg.Read(appDir) // none: Aliases has none to resolve to
	// The real directory of the app, and of each local package, by its path.
	roots := map[string]string{appDir: appDir}
	for _, p := range packages {
		roots[p.Dir] = p.Dir
	}
	for dir := range roots {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			roots[dir] = real
		}
	}
	type key struct {
		path, dir, namespace string
		kind                 api.ResolveKind
	}
	type file struct {
		path string
		ok   bool
	}
	var mu sync.Mutex
	done := map[key]file{}
	dirs := map[string]map[string]fs.FileMode{}
	// exact reports whether name is a file, not a link, in dir, by its name
	// exactly, as the listing of dir has it.
	exact := func(dir, name string) bool {
		mu.Lock()
		names, ok := dirs[dir]
		mu.Unlock()
		if !ok {
			entries, _ := os.ReadDir(dir) // none: esbuild says what is wrong
			names = make(map[string]fs.FileMode, len(entries))
			for _, e := range entries {
				names[e.Name()] = e.Type()
			}
			mu.Lock()
			dirs[dir] = names
			mu.Unlock()
		}
		mode, ok := names[name]
		return ok && mode.IsRegular()
	}
	// realPath is filepath.EvalSymlinks, which checks every directory of the
	// path for a link, each time: on Windows that was most of a build of a
	// large app. A file that is not a link is where its directory really is,
	// and each directory is looked up once. Like dirs, what it knows lasts
	// one build, so a change on disk is seen by the next.
	reals := map[string]string{}
	realPath := func(file string) (string, error) {
		dir, name := filepath.Dir(file), filepath.Base(file)
		if !exact(dir, name) {
			return filepath.EvalSymlinks(file)
		}
		mu.Lock()
		realDir, ok := reals[dir]
		mu.Unlock()
		if !ok {
			var err error
			if realDir, err = filepath.EvalSymlinks(dir); err != nil {
				return "", fmt.Errorf("real path of %s: %w", file, err)
			}
			mu.Lock()
			reals[dir] = realDir
			mu.Unlock()
		}
		return filepath.Join(realDir, name), nil
	}
	own := func(args api.OnResolveArgs, file string) (string, bool) {
		root := appDir
		if p, _, ok := localpkg.Holding(packages, file); ok {
			root = p.Dir
		}
		if !reachable(packages, args, file) {
			return "", false
		}
		return within(root, roots[root], realPath, file)
	}
	return func(args api.OnResolveArgs) (string, bool) {
		// An import that names a file exactly, as a browser's must, means that
		// file, so esbuild need not look.
		if args.Namespace == "file" && (strings.HasPrefix(args.Path, "./") || strings.HasPrefix(args.Path, "../")) {
			target := filepath.Join(args.ResolveDir, filepath.FromSlash(args.Path))
			if exact(filepath.Dir(target), filepath.Base(target)) {
				return own(args, target)
			}
		}
		k := key{args.Path, args.ResolveDir, args.Namespace, args.Kind}
		mu.Lock()
		f, ok := done[k]
		mu.Unlock()
		if ok {
			return f.path, f.ok
		}
		f.path, f.ok = appFile(b, own, args)
		mu.Lock()
		defer mu.Unlock()
		done[k] = f
		return f.path, f.ok
	}
}

func appFile(b api.PluginBuild, own func(api.OnResolveArgs, string) (string, bool), args api.OnResolveArgs) (string, bool) {
	found := b.Resolve(args.Path, api.ResolveOptions{
		Kind: args.Kind, Importer: args.Importer, Namespace: args.Namespace, ResolveDir: args.ResolveDir, PluginData: probe{},
	})
	if len(found.Errors) > 0 || found.External {
		return "", false
	}
	return own(args, found.Path)
}

// reachable reports whether the import of args may load file: an import
// of the app may load any file of the app, and a local package's by that
// package's name; one of a local package only its own files, and another
// local package's by that package's name.
func reachable(packages []localpkg.Package, args api.OnResolveArgs, file string) bool {
	from, _, ok := localpkg.Holding(packages, args.ResolveDir)
	if !ok {
		_, _, toLocal := localpkg.Holding(packages, file)
		return !toLocal || bare(args.Path)
	}
	to, _, ok := localpkg.Holding(packages, file)
	return ok && (to.Name == from.Name || bare(args.Path))
}

// within reports whether file is below root, the app's directory or a local
// package's, not in a package of npm, and does not escape root through a
// symlink; realRoot is root's real path, and realPath is
// filepath.EvalSymlinks.
func within(root, realRoot string, realPath func(string) (string, error), file string) (string, bool) {
	rel, err := filepath.Rel(root, file)
	if err != nil || !filepath.IsLocal(rel) || slices.Contains(strings.Split(filepath.ToSlash(rel), "/"), "node_modules") {
		return "", false
	}
	realFile, err := realPath(file)
	if err != nil {
		return "", false
	}
	realRel, err := filepath.Rel(realRoot, realFile)
	if err != nil || !filepath.IsLocal(realRel) || slices.Contains(strings.Split(filepath.ToSlash(realRel), "/"), "node_modules") {
		return "", false
	}
	return filepath.Join(root, realRel), true
}

// HiddenAppPath reports whether a slash-separated path relative to the app
// directory stays out of built output and the dev server's static files: what
// udone and the tools before it, such as Vite and the package managers, read
// to build the app.
func HiddenAppPath(slashRel string) bool {
	lower := strings.ToLower(slashRel)
	switch lower {
	case "package.json", "js.lock", "js.importmap.json", "tsconfig.json", "dist", "node_modules",
		"package-lock.json", "npm-shrinkwrap.json", "pnpm-lock.yaml", "yarn.lock", "bun.lock", "bun.lockb", "deno.lock":
		return true
	}
	if strings.HasPrefix(lower, "dist/") || strings.HasPrefix(lower, "node_modules/") {
		return true
	}
	if strings.HasPrefix(lower, "vite.config.") && !strings.Contains(lower, "/") {
		return true // vite.config.ts and the like
	}
	for _, part := range strings.Split(slashRel, "/") {
		if strings.HasPrefix(part, ".") && part != "." {
			return true
		}
	}
	return false
}

// compiledExts are the extensions of the files that are built as .js.
var compiledExts = []string{".tsx", ".ts", ".jsx"}

// moduleExts are the extensions of the files a browser can run, compiled or
// not.
var moduleExts = append([]string{".js", ".mjs"}, compiledExts...)

// testSuffixes end the name of a test module before its extension: a_test.ts
// as Deno names tests, a.test.tsx and a.spec.ts as Vitest and Jest do.
var testSuffixes = []string{"_test", ".test", ".spec"}

// IsTest reports whether a slash-separated path relative to the app directory
// is a test module below src. Another tool runs it; it is not the app, so it
// is neither built nor served, and the app may not import it.
func IsTest(slashRel string) bool {
	if !strings.HasPrefix(slashRel, "src/") {
		return false
	}
	ext := path.Ext(slashRel)
	if !slices.Contains(moduleExts, ext) {
		return false
	}
	stem := strings.TrimSuffix(path.Base(slashRel), ext)
	return slices.ContainsFunc(testSuffixes, func(suffix string) bool { return strings.HasSuffix(stem, suffix) })
}

// Rewrite points the imports in code, the compiled module of the app file
// named file, at the files they mean, a style sheet's at the module
// StyleModule writes beside it; minify says to print the result minified. An
// import that a browser could not load is an error, since the page would be
// blank with nothing said. A module whose imports all name their files is
// returned as it is.
func Rewrite(appDir, file, code string, minify bool) (string, error) {
	appDir = Real(appDir)
	locals, err := localpkg.Read(appDir)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(File(appDir, locals, file))
	_, local := localpkg.File(locals, file) // file is a local package's
	tsconfig := Tsconfig(appDir)
	// Without local packages and a package.json that names itself, a bare
	// specifier such as "react" means a package, so esbuild need not look. To
	// find that nothing of the app is there, it lists every directory from the
	// module's up, and the dev server asks once for each module the page
	// loads.
	packages := len(locals) == 0 && !selfReferencing(appDir, dir)
	var changed atomic.Bool    // whether an import is rewritten
	var cssModules atomic.Bool // whether a CSS module is imported
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: code, ResolveDir: dir, Sourcefile: path.Base(file), Loader: api.LoaderJS},
		AbsWorkingDir: appDir,
		Bundle:        true, Write: false, TreeShaking: api.TreeShakingFalse,
		// Not the browser platform, which would replace process.env.NODE_ENV.
		Platform: api.PlatformNeutral, Format: api.FormatESModule, Charset: api.CharsetUTF8,
		MinifyWhitespace: minify, MinifySyntax: minify, MinifyIdentifiers: minify,
		LogLevel:    api.LogLevelSilent,
		TsconfigRaw: tsconfig,
		Plugins: []api.Plugin{{Name: "compat", Setup: func(b api.PluginBuild) {
			resolve := Resolver(b, appDir)
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if Probing(args) || args.Kind == api.ResolveEntryPoint {
					return api.OnResolveResult{}, nil
				}
				asWritten := api.OnResolveResult{Path: args.Path, External: true}
				if packages && bare(args.Path) {
					return asWritten, nil
				}
				if local && FromRoot(args.Path) {
					return asWritten, RootOfApp(args.Path)
				}
				target, ok := resolve(args)
				if !ok {
					if args.Namespace == "file" && (args.Path == "." || args.Path == ".." || strings.HasPrefix(args.Path, "./") || strings.HasPrefix(args.Path, "../")) {
						joined := filepath.Join(args.ResolveDir, filepath.FromSlash(args.Path))
						if local && moduleExists(joined) {
							return asWritten, OutsidePackage(args.Path)
						}
						if outsideSrcFallback(appDir, joined) {
							return asWritten, fmt.Errorf("imports %q, which is outside src: only what is under src is served", args.Path)
						}
					}
					return asWritten, nil
				}
				// The URL of the target relative to the module's, as dev
				// serves them both.
				name, _ := Name(appDir, locals, target) // resolve gives only those
				_, toLocal := localpkg.File(locals, name)
				if !toLocal && !strings.HasPrefix(name, "src/") {
					return asWritten, fmt.Errorf("imports %q, which is outside src: only what is under src is served", args.Path)
				}
				if IsTest(name) && !IsTest(file) { // a test may import a helper named as one
					return asWritten, fmt.Errorf("imports %q, which is a test: tests are not part of the app", args.Path)
				}
				specifier := relativeURL(path.Dir(file), name)
				switch ext := path.Ext(specifier); {
				case IsAsset(specifier) && len(args.With) == 0:
					changed.Store(true)
					return api.OnResolveResult{Path: specifier, Namespace: assetNamespace}, nil
				case ext == ".css" && len(args.With) == 0:
					if IsCSSModule(specifier) {
						cssModules.Store(true)
					}
					specifier += ".js"
				case !slices.Contains(moduleExts, ext) && len(args.With) == 0:
					return asWritten, fmt.Errorf("imports %q, which is not a module a browser can run", args.Path)
				}
				if specifier != args.Path {
					changed.Store(true)
				}
				return api.OnResolveResult{Path: specifier, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: assetNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				code := AssetURL(args.Path)
				return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	for _, e := range result.Errors {
		if e.PluginName == "compat" {
			return "", errors.New(e.Text)
		}
	}
	if !changed.Load() {
		return code, nil // what else is wrong with it is the browser's to say
	}
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	if cssModules.Load() {
		if err := checkCSSModuleImports(appDir, dir, path.Base(file), code, tsconfig); err != nil {
			return "", err
		}
	}
	return string(result.OutputFiles[0].Contents), nil
}

func outsideSrcFallback(appDir, joined string) bool {
	realApp, err := filepath.EvalSymlinks(appDir)
	if err != nil {
		realApp = appDir
	}
	realInSrc := func(p string) bool {
		realP, err := filepath.EvalSymlinks(p)
		if err != nil {
			return false
		}
		rel, err := filepath.Rel(realApp, realP)
		if err != nil || !filepath.IsLocal(rel) {
			return false
		}
		slash := filepath.ToSlash(rel)
		if slices.Contains(strings.Split(slash, "/"), "node_modules") {
			return false
		}
		return slash == "src" || strings.HasPrefix(slash, "src/")
	}
	if info, err := os.Stat(joined); err == nil {
		return !info.IsDir() || !realInSrc(joined)
	}
	for _, ext := range moduleExts {
		if info, err := os.Stat(joined + ext); err == nil && !info.IsDir() && !realInSrc(joined+ext) {
			return true
		}
	}
	return false
}

// moduleExists reports whether joined, or joined with one of moduleExts, is
// a file.
func moduleExists(joined string) bool {
	for _, ext := range append([]string{""}, moduleExts...) {
		if info, err := os.Stat(joined + ext); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

// relativeURL is the URL of the file named target relative to the
// directory dir, both as Name gives them.
func relativeURL(dir, target string) string {
	rel, err := filepath.Rel(filepath.FromSlash(dir), filepath.FromSlash(target))
	if err != nil {
		return target // both are relative to the app, so Rel does not fail
	}
	if rel = filepath.ToSlash(rel); !strings.HasPrefix(rel, "../") {
		rel = "./" + rel
	}
	return rel
}

// FromRoot reports whether specifier starts at the app's root, as /src/x.ts
// and @/x do.
func FromRoot(specifier string) bool {
	return strings.HasPrefix(specifier, "@/") || strings.HasPrefix(specifier, "/") && !strings.HasPrefix(specifier, "//")
}

// RootOfApp is the error of a local package's module that imports
// specifier, which starts at the app's root: the package does not know the
// app that imports it.
func RootOfApp(specifier string) error {
	return fmt.Errorf("imports %q, which starts at the app's root: a local package does not know the app that imports it, so it imports its own files relatively", specifier)
}

// OutsidePackage is the error of a local package's module that imports
// specifier, a file outside the package.
func OutsidePackage(specifier string) error {
	return fmt.Errorf("imports %q, which is outside its package: a local package imports its own files, and other packages by their names", specifier)
}

// bare reports whether specifier names a package, as it does unless a
// package's own name maps it: not a path, an import from src (@/), a URL, or
// one of the "imports" of package.json (#name).
func bare(specifier string) bool {
	return specifier != "" && !strings.HasPrefix(specifier, "@/") && !strings.ContainsAny(specifier[:1], "./#") && !strings.Contains(specifier, ":")
}

// selfReferencing reports whether the package.json nearest dir, up to the app
// at appDir, has "exports", through which its own name maps to its files.
func selfReferencing(appDir, dir string) bool {
	appDir = filepath.Clean(appDir)
	dir = filepath.Clean(dir)
	for {
		content, err := os.ReadFile(filepath.Join(dir, "package.json"))
		if err == nil {
			var manifest struct {
				Exports json.RawMessage `json:"exports"`
			}
			// One that does not parse is esbuild's to report.
			return json.Unmarshal(content, &manifest) != nil || manifest.Exports != nil
		}
		if dir == appDir || filepath.Dir(dir) == dir {
			return false
		}
		dir = filepath.Dir(dir)
	}
}

// assetNamespace holds the modules that imports of assets become.
const assetNamespace = "asset"

// AssetExts are the extensions of the assets a module may import, as Vite's
// are: images, media, fonts and a few documents.
var AssetExts = []string{
	".apng", ".avif", ".bmp", ".cur", ".gif", ".ico", ".jfif", ".jpeg", ".jpg", ".jxl", ".pjp", ".pjpeg", ".png", ".svg", ".webp",
	".aac", ".flac", ".m4a", ".mov", ".mp3", ".mp4", ".ogg", ".opus", ".vtt", ".wav", ".webm",
	".eot", ".otf", ".ttf", ".woff", ".woff2",
	".pdf", ".txt", ".webmanifest",
}

// IsAsset reports whether the file named name is an asset, by its extension.
func IsAsset(name string) bool {
	return slices.Contains(AssetExts, strings.ToLower(path.Ext(name)))
}

// AssetURL is the module that an import of the asset at the relative URL
// url becomes, bundled into the module that imports it: its default export
// is the asset's URL, as the web names it.
func AssetURL(url string) string {
	quoted, _ := json.Marshal(url) // not actionable: a string always marshals
	return "export default new URL(" + string(quoted) + ", import.meta.url).href;\n"
}

// StyleModule is the module that importing a style sheet loads: it adds the
// sheet at url, relative to the module, to the page. A sheet of a package
// comes with its integrity, which the browser then checks, as the import map
// has it check the package's modules.
func StyleModule(url, integrity string) string {
	quoted, _ := json.Marshal(url) // not actionable: a string always marshals
	code := `const link = document.createElement("link");
link.rel = "stylesheet";
link.href = new URL(` + string(quoted) + `, import.meta.url).href;
`
	if integrity != "" {
		quoted, _ = json.Marshal(integrity) // not actionable: a string always marshals
		code += "link.integrity = " + string(quoted) + ";\nlink.crossOrigin = \"anonymous\";\n"
	}
	return code + "document.head.append(link);\n"
}
