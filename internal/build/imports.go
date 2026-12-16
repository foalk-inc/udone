package build

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// packageMark starts, in the bundle as esbuild first writes it, the specifier
// of each package the app imports, so that shareImports finds the imports of
// packages and nothing else.
const packageMark = "udone-package:"

// shareNamespace holds, in the second pass of shareImports, one module for
// each package: it re-exports what the app imports from the package.
const shareNamespace = "udone-share"

// importClause matches the start of an import statement of a package, up to
// its specifier, as esbuild writes it minified: import{a,b as c}from, import
// d from and import d,{a}from. Its groups are the default import and the
// names in braces. A namespace import does not match.
var importClause = regexp.MustCompile(`^import ?(?:([\pL_$][\pL\pN_$]*) ?,?)?(?:\{([^{}"'*]*)\})?from$`)

// clauseWindow bounds how far before its specifier sharedNames looks for the
// start of an import statement.
const clauseWindow = 4096

// identifier is a name an import statement may import, unquoted.
var identifier = regexp.MustCompile(`^[\pL_$][\pL\pN_$]*$`)

// shareImports has the bundle import each name of a package once, by one
// local name, where esbuild writes an import statement for every module that
// imports the package, each with names of its own: a thousand components that
// call useState import it a thousand times, under a thousand names, which
// gzip can do little with. It bundles code again, with each package's
// imports routed through a module that re-exports them, so that esbuild binds
// them all to one import.
//
// A package that code imports in any other way, such as by a namespace
// import, keeps its imports as they are. Every package is unmarked: code
// imports it by its specifier.
func shareImports(code string, options api.BuildOptions) (string, error) {
	if !strings.Contains(code, packageMark) {
		return code, nil
	}
	names := sharedNames(code)
	result := api.Build(api.BuildOptions{
		Stdin:            &api.StdinOptions{Contents: code, Sourcefile: "app.js", Loader: api.LoaderJS},
		Bundle:           true,
		Write:            false,
		Platform:         options.Platform,
		Format:           options.Format,
		Charset:          options.Charset,
		MinifyWhitespace: options.MinifyWhitespace, MinifyIdentifiers: options.MinifyIdentifiers, MinifySyntax: options.MinifySyntax,
		LegalComments: options.LegalComments,
		LogLevel:      api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "share", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				specifier, marked := strings.CutPrefix(args.Path, packageMark)
				if _, ok := names[specifier]; marked && ok && args.Kind == api.ResolveJSImportStatement {
					return api.OnResolveResult{Path: specifier, Namespace: shareNamespace}, nil
				}
				return api.OnResolveResult{Path: specifier, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: shareNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				quoted := `"` + args.Path + `"`
				reexport := `import` + quoted + `;`
				if n := names[args.Path]; len(n) > 0 {
					reexport = `export{` + strings.Join(n, ",") + `}from` + quoted + `;`
				}
				return api.OnLoadResult{Contents: &reexport, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return "", fmt.Errorf("sharing the imports of packages: %s", result.Errors[0].Text)
	}
	return string(result.OutputFiles[0].Contents), nil
}

// sharedNames is, for each package code imports only by import statements
// that name what they import, or by import(), the names they import, sorted.
// A package it finds imported any other way, as by a namespace import, or
// named where an import cannot name it, stays out.
func sharedNames(code string) map[string][]string {
	imported := map[string]map[string]bool{}
	unshared := map[string]bool{}
	mark := `"` + packageMark
	for rest, at := code, 0; ; {
		i := strings.Index(rest, mark)
		if i < 0 {
			break
		}
		prefix := code[:at+i]
		specifier, _, _ := strings.Cut(rest[i+len(mark):], `"`)
		rest, at = rest[i+len(mark):], at+i+len(mark)
		if imported[specifier] == nil {
			imported[specifier] = map[string]bool{}
		}
		switch {
		case strings.HasSuffix(prefix, "import("):
			// Stays an import() of the package.
			continue
		case strings.HasSuffix(prefix, "import"):
			// Run only.
			continue
		}
		window := prefix[max(0, len(prefix)-clauseWindow):]
		// The nearest import, unless a name in braces holds the word.
		m := importClause.FindStringSubmatch(window[max(strings.LastIndex(window, "import"), 0):])
		if m == nil {
			unshared[specifier] = true
			continue
		}
		if m[1] != "" {
			imported[specifier]["default"] = true
		}
		if m[2] == "" {
			continue
		}
		for _, part := range strings.Split(m[2], ",") {
			name, local, as := strings.Cut(part, " as ")
			if !identifier.MatchString(name) || as && !identifier.MatchString(local) {
				unshared[specifier] = true
				break
			}
			imported[specifier][name] = true
		}
	}
	names := map[string][]string{}
	for specifier, set := range imported {
		if !unshared[specifier] {
			names[specifier] = slices.Sorted(maps.Keys(set))
		}
	}
	return names
}
