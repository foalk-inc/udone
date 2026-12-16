// Package compat lets the app's own modules write imports that a browser does
// not take:
//
//   - as TypeScript resolves them with moduleResolution "bundler", without
//     the extension, naming a folder for its index file, or from the app's
//     root or src. udone compiles TypeScript, and resolves its imports as
//     TypeScript does, with no plugin: see Resolver.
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
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/evanw/esbuild/pkg/api"
)

// HiddenAppPath reports whether a slash-separated path relative to the app
// directory stays out of built output and the dev server's static files: what
// udone and the tools before it, such as Vite and the package managers, read
// to build the app.
func HiddenAppPath(slashRel string) bool {
	switch slashRel {
	case "package.json", "js.lock", "js.importmap.json", "tsconfig.json", "dist", "node_modules",
		"package-lock.json", "npm-shrinkwrap.json", "pnpm-lock.yaml", "yarn.lock", "bun.lock", "bun.lockb", "deno.lock":
		return true
	}
	if strings.HasPrefix(slashRel, "vite.config.") && !strings.Contains(slashRel, "/") {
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
// returned as it is. files resolves the imports; its app is the module's.
//
// A module a compiler wrote has its specifiers replaced where they are
// written, as the dev server serves each module the page loads; esbuild
// prints the module anew only where more than a specifier changes, as for
// an asset, which becomes code. Either way the module means the same.
func Rewrite(files *Resolver, file, code string, minify bool) (string, error) {
	if rewritten, ok, err := rewriteInPlace(files, file, code, minify); ok {
		return rewritten, err
	}
	return rewriteBuild(files, file, code, minify)
}

// rewriteInPlace is Rewrite without esbuild, which replaces each specifier
// where it is written: ok is false where esbuild must, which is when the
// module was not compiled, so may not even parse, when esbuild must
// resolve an import, when an asset is imported, or when minify and the
// module changes.
func rewriteInPlace(files *Resolver, file, code string, minify bool) (rewritten string, ok bool, err error) {
	if !slices.Contains(compiledExts, path.Ext(file)) {
		return "", false, nil
	}
	refs, ok := scanImports(code)
	if !ok {
		return "", false, nil
	}
	appDir := files.appDir
	dir := filepath.Dir(filepath.Join(appDir, filepath.FromSlash(file)))
	var out strings.Builder
	last, changed, cssModules := 0, false, false
	for _, ref := range refs {
		args := api.OnResolveArgs{
			Path: ref.path, Importer: filepath.Join(dir, path.Base(file)), Namespace: "file", ResolveDir: dir,
			Kind: api.ResolveJSImportStatement,
		}
		if ref.kind == dynamicImport {
			args.Kind = api.ResolveJSDynamicImport
		}
		target, found, known := files.resolve(nil, args)
		if !known {
			return "", false, nil
		}
		to, err := point(appDir, dir, args, ref.attributes, target, found)
		if err != nil {
			return "", true, err
		}
		if to.asset {
			return "", false, nil // the import becomes code
		}
		cssModules = cssModules || to.cssModule
		if to.specifier == ref.path {
			continue
		}
		if minify {
			return "", false, nil
		}
		out.WriteString(code[last:ref.start])
		out.WriteString(`"` + specifierEscaper.Replace(to.specifier) + `"`)
		last, changed = ref.end, true
	}
	if !changed {
		return code, true, nil // what else is wrong with it is the browser's to say
	}
	if cssModules {
		if err := checkCSSModuleImports(appDir, dir, path.Base(file), code, Tsconfig(appDir)); err != nil {
			return "", true, err
		}
	}
	out.WriteString(code[last:])
	return out.String(), true, nil
}

// specifierEscaper escapes a specifier for a string in double quotes.
var specifierEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// pointed is what an import of the app's modules becomes.
type pointed struct {
	specifier string // as written, if it is not rewritten
	asset     bool   // an asset's: the import becomes its URL
	cssModule bool   // a CSS module's
}

// point says what the import of args, from a module in dir, with
// attributes or not, becomes, given what it resolves to: target, if found.
// An import that a browser could not load is an error.
func point(appDir, dir string, args api.OnResolveArgs, attributes bool, target string, found bool) (pointed, error) {
	asWritten := pointed{specifier: args.Path}
	if !found {
		if args.Namespace == "file" && (args.Path == "." || args.Path == ".." || strings.HasPrefix(args.Path, "./") || strings.HasPrefix(args.Path, "../")) {
			if _, err := os.Stat(filepath.Join(args.ResolveDir, filepath.FromSlash(args.Path))); err == nil {
				return asWritten, fmt.Errorf("imports %q, which is outside src: only what is under src is served", args.Path)
			}
		}
		return asWritten, nil
	}
	rel, err := filepath.Rel(dir, target)
	if err != nil {
		return asWritten, err
	}
	inApp, err := filepath.Rel(appDir, target)
	if err != nil {
		return asWritten, err
	}
	if !strings.HasPrefix(filepath.ToSlash(inApp), "src/") {
		return asWritten, fmt.Errorf("imports %q, which is outside src: only what is under src is served", args.Path)
	}
	if IsTest(filepath.ToSlash(inApp)) {
		return asWritten, fmt.Errorf("imports %q, which is a test: tests are not part of the app", args.Path)
	}
	specifier := filepath.ToSlash(rel)
	if !strings.HasPrefix(specifier, "../") {
		specifier = "./" + specifier
	}
	switch ext := path.Ext(specifier); {
	case IsAsset(specifier) && !attributes:
		return pointed{specifier: specifier, asset: true}, nil
	case ext == ".css" && !attributes:
		return pointed{specifier: specifier + ".js", cssModule: IsCSSModule(specifier)}, nil
	case !slices.Contains(moduleExts, ext) && !attributes:
		return asWritten, fmt.Errorf("imports %q, which is not a module a browser can run", args.Path)
	}
	return pointed{specifier: specifier}, nil
}

// rewriteBuild is Rewrite through an esbuild build, which prints the
// module anew.
func rewriteBuild(files *Resolver, file, code string, minify bool) (string, error) {
	appDir := files.appDir
	dir := filepath.Dir(filepath.Join(appDir, filepath.FromSlash(file)))
	tsconfig := Tsconfig(appDir)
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
			resolve := files.For(b)
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if Probing(args) || args.Kind == api.ResolveEntryPoint {
					return api.OnResolveResult{}, nil
				}
				target, found := resolve(args)
				to, err := point(appDir, dir, args, len(args.With) > 0, target, found)
				switch {
				case err != nil:
					return api.OnResolveResult{Path: args.Path, External: true}, err
				case to.asset:
					changed.Store(true)
					return api.OnResolveResult{Path: to.specifier, Namespace: assetNamespace}, nil
				}
				if to.cssModule {
					cssModules.Store(true)
				}
				if to.specifier != args.Path {
					changed.Store(true)
				}
				return api.OnResolveResult{Path: to.specifier, External: true}, nil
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

// bare reports whether specifier names a package, as it does unless a
// package's own name maps it: not a path, an import from src (@/), a URL, or
// one of the "imports" of package.json (#name).
func bare(specifier string) bool {
	return specifier != "" && !strings.HasPrefix(specifier, "@/") && !strings.ContainsAny(specifier[:1], "./#") && !strings.Contains(specifier, ":")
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
