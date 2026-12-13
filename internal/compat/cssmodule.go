package compat

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// IsCSSModule reports whether the file named name is a CSS module, as
// bundlers take a .module.css file: its class names are its own, and
// importing it gives them.
func IsCSSModule(name string) bool {
	return strings.HasSuffix(name, ".module.css")
}

// CSSModuleNamespace holds, for esbuild, the CSS modules that modules import,
// each by its CSSModulePath, so that esbuild gives the importing module the
// class names, by default or by name, and fails an import of a name the
// sheet does not give.
const CSSModuleNamespace = "udone-css-module"

// CSSModulePath is the path, beside it, under which esbuild compiles the CSS
// module rel, a slash-separated path relative to the app. esbuild names a
// class after the file, without .module.css, so the hash of rel in it makes
// each name the file's own, as card_1a2b3c4d_title for src/card.module.css:
// two files of one name never clash, and dev, which compiles a module at a
// time, and a build give the same names.
func CSSModulePath(rel string) string {
	sum := sha256.Sum256([]byte(rel))
	return strings.TrimSuffix(rel, ".module.css") + "_" + hex.EncodeToString(sum[:4]) + ".module.css"
}

var cssModuleHash = regexp.MustCompile(`_[0-9a-f]{8}\.module\.css$`)

// CSSModuleFile is the CSS module that CSSModulePath gave p for.
func CSSModuleFile(p string) string {
	return cssModuleHash.ReplaceAllString(p, ".module.css")
}

var cssModuleRef = regexp.MustCompile(regexp.QuoteMeta(CSSModuleNamespace) + `:([^"\s]+\.module\.css)`)

// CSSModuleText is esbuild's text with each CSS module it names by its
// CSSModulePath named by its file, as the app knows it.
func CSSModuleText(text string) string {
	return cssModuleRef.ReplaceAllStringFunc(text, func(found string) string {
		return CSSModuleFile(cssModuleRef.FindStringSubmatch(found)[1])
	})
}

// CSSModulePlugin has esbuild compile the CSS modules in CSSModuleNamespace,
// of the app at appDir; a module that imports one is to resolve it there.
// What a CSS module imports or refers to stays as written, for the browser
// to load beside it, so the plugin comes before any that resolves
// everything.
func CSSModulePlugin(appDir string) api.Plugin {
	return api.Plugin{Name: "css-module", Setup: func(b api.PluginBuild) {
		b.OnResolve(api.OnResolveOptions{Filter: `.*`, Namespace: CSSModuleNamespace}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
			if args.Kind == api.ResolveCSSComposesFrom {
				return api.OnResolveResult{}, fmt.Errorf("%s: composes from another file is not supported", CSSModuleFile(args.Importer))
			}
			return api.OnResolveResult{Path: args.Path, External: true}, nil
		})
		b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: CSSModuleNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			file := filepath.Join(appDir, filepath.FromSlash(CSSModuleFile(args.Path)))
			source, err := os.ReadFile(file)
			contents := string(source)
			return api.OnLoadResult{Contents: &contents, Loader: api.LoaderLocalCSS, ResolveDir: filepath.Dir(file)}, err
		})
	}}
}

// CSSModule compiles the CSS module rel, a slash-separated path relative to
// appDir: css is the sheet with its class names made the file's own, as
// CSSModulePath says, and classes the names it gives, as a module that
// exports them, by which a change to the sheet tells whether the modules that
// import it change. What the sheet imports or refers to stays as written.
func CSSModule(appDir, rel string, minify bool) (css, classes string, err error) {
	result := api.Build(api.BuildOptions{
		Stdin:  &api.StdinOptions{Contents: `import * as classes from "./sheet"; export { classes };`, Loader: api.LoaderJS},
		Bundle: true, Write: false, Outdir: appDir,
		Format: api.FormatESModule, Charset: api.CharsetUTF8,
		MinifyWhitespace: minify, MinifySyntax: minify,
		LegalComments: api.LegalCommentsNone,
		LogLevel:      api.LogLevelSilent,
		Plugins: []api.Plugin{CSSModulePlugin(appDir), {Name: "sheet", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `^\./sheet$`}, func(api.OnResolveArgs) (api.OnResolveResult, error) {
				return api.OnResolveResult{Path: CSSModulePath(rel), Namespace: CSSModuleNamespace}, nil
			})
		}}},
	})
	if len(result.Errors) > 0 {
		if e := result.Errors[0]; e.PluginName == "" {
			return "", "", errors.New(rel + ": " + CSSModuleText(e.Text))
		}
		return "", "", errors.New(result.Errors[0].Text) // which names the file
	}
	for _, out := range result.OutputFiles {
		switch path.Ext(filepath.ToSlash(out.Path)) {
		case ".css":
			css = string(out.Contents)
		case ".js":
			classes = string(out.Contents)
		}
	}
	return css, classes, nil
}
