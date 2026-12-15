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

// Rewrite points the imports in code, the compiled module of the app file
// named file, at the files they mean, a style sheet's at the module
// StyleModule writes beside it; minify says to print the result minified. An
// import that a browser could not load is an error, since the page would be
// blank with nothing said. A module whose imports all name their files is
// returned as it is. files resolves the imports; its app is the module's.
func Rewrite(files *Resolver, file, code string, minify bool) (string, error) {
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
				asWritten := api.OnResolveResult{Path: args.Path, External: true}
				target, ok := resolve(args)
				if !ok {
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
				specifier := filepath.ToSlash(rel)
				if !strings.HasPrefix(specifier, "../") {
					specifier = "./" + specifier
				}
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
