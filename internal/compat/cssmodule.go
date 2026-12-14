package compat

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/localpkg"
)

// IsCSSModule reports whether the file named name is a CSS module, as
// bundlers take a .module.css file: its class names are its own, and
// importing it gives them.
func IsCSSModule(name string) bool {
	return strings.HasSuffix(name, ".module.css")
}

// cssModuleNamespace holds the CSS module CSSModule compiles.
const cssModuleNamespace = "udone-css-module"

// CSSModule compiles the CSS module rel, a slash-separated path relative to
// appDir, or a local package's, as Name names it. css is the sheet with each class name made the file's own, as
// card_1a2b3c4d_title for src/card.module.css; the hash of rel keeps two
// files of one name apart, the same in dev and in a build. classes is a
// module whose default export maps each name the sheet gives, title, to the
// one it has in css. What the sheet imports or refers to stays as written,
// for the browser to load beside it.
func CSSModule(appDir, rel string, minify bool) (css, classes string, err error) {
	packages, err := localpkg.Read(appDir)
	if err != nil {
		return "", "", err
	}
	file := File(appDir, packages, rel)
	sum := sha256.Sum256([]byte(rel))
	// esbuild names a class after the file it is in, without .module.css.
	name := strings.TrimSuffix(path.Base(rel), ".module.css") + "_" + hex.EncodeToString(sum[:4]) + ".module.css"
	stdin := `export { default } from "` + cssModuleNamespace + `";`
	result := api.Build(api.BuildOptions{
		Stdin:  &api.StdinOptions{Contents: stdin, Loader: api.LoaderJS},
		Bundle: true, Write: false, Outdir: appDir,
		Format: api.FormatESModule, Charset: api.CharsetUTF8,
		MinifyWhitespace: minify, MinifySyntax: minify,
		LegalComments: api.LegalCommentsNone,
		LogLevel:      api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "css-module", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				switch {
				case args.Kind == api.ResolveJSImportStatement && args.Path == cssModuleNamespace:
					return api.OnResolveResult{Path: name, Namespace: cssModuleNamespace}, nil
				case args.Kind == api.ResolveCSSComposesFrom:
					return api.OnResolveResult{}, errors.New("composes from another file is not supported")
				}
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: cssModuleNamespace}, func(api.OnLoadArgs) (api.OnLoadResult, error) {
				source, err := os.ReadFile(file)
				contents := string(source)
				return api.OnLoadResult{Contents: &contents, Loader: api.LoaderLocalCSS, ResolveDir: filepath.Dir(file)}, err
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return "", "", errors.New(rel + ": " + result.Errors[0].Text)
	}
	for _, out := range result.OutputFiles {
		switch filepath.Ext(out.Path) {
		case ".css":
			css = string(out.Contents)
		case ".js":
			classes = string(out.Contents)
		}
	}
	return css, classes, nil
}

// CSSModuleScript is the module that importing the CSS module sheet, beside
// it, loads: it gives classes, from CSSModule, and adds the sheet to the page.
func CSSModuleScript(classes, sheet string) string {
	return classes + StyleModule("./"+sheet, "")
}
