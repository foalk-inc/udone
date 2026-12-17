package build

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
)

// packageNamespace is esbuild's namespace for package files read from codes
// while joining ES modules.
const packageNamespace = "udone-package"

// esImport is a relative import of a package's ES module: the file it loads,
// or "" if it names no file of the record, and whether it is an import().
type esImport struct {
	target  string
	dynamic bool
}

// joinESModules writes the ES module files of a package that only one of the
// package's own modules reaches into that module, as joinedFiles does for
// CommonJS: the page then requests a module per package entry rather than per
// file. codes holds each file's minified code, and gets each joined module in
// place of the module's file, without the files joined to it, which it
// returns. made, which it changes, gets each wrapper's joined module.
//
// A file keeps a module of its own if the import map names it, if a
// CommonJS module or a file of another package imports it, if an import()
// loads it, or if it reads import.meta, whose URL would change; so does a
// file that more than one such module reaches, so that it still runs once
// and every module that imports it shares its state, as Solid's packages
// share their reactive owner. The import map still points every specifier
// at the same URL, and a module imports the files of other modules by their
// URLs and packages by their specifiers.
//
// The wrapper of a barrel is a module too, which reaches the files it
// imports: the files only it reaches are written into it, so that a page
// that imports 70 icons loads one module for them, holding those icons and
// no others. The map then names those files no more.
//
// A module that imports a file outside it now loads it before any of the
// files joined to it, rather than in the order of the imports, as any
// bundler that splits code does. A module that is in a cycle of imports with
// another module keeps its files apart, since there the order would change
// more than that. So does every file of a package that loads files by a
// pattern, as import(`./locale/${name}.js`) does: the files it may load are
// not known, and each must stay at its own URL.
func joinESModules(ctx context.Context, codes map[string][]byte, made *importmap.Map) ([]string, error) {
	var files []string
	for file := range codes {
		if _, commonJS := made.Requires[file]; !commonJS && isScript(file) {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	if len(files) == 0 {
		return nil, nil
	}
	imports, patterned, err := esImports(files, codes, made)
	if err != nil {
		return nil, err
	}
	isES := make(map[string]bool, len(files))
	for _, file := range files {
		isES[file] = true
	}
	wrapped := map[string]bool{} // the specifiers only wrappers import
	for _, b := range made.Barrels {
		for _, specifier := range b.Files() {
			wrapped[specifier] = true
		}
	}
	own := map[string]bool{}
	for specifier, file := range made.Imports {
		if !wrapped[specifier] {
			own[file] = true
		}
	}
	for _, requires := range made.Requires {
		for _, target := range requires {
			own[target] = true
		}
	}
	edges := make(map[string][]string, len(files))
	for _, file := range files {
		edges[file] = nil
		if patterned[packageDir(file)] || bytes.Contains(codes[file], []byte("import.meta")) {
			own[file] = true
		}
		for _, imp := range imports[file] {
			switch {
			case imp.target == "":
				own[file] = true // the import stays as written, relative to the file
			case imp.dynamic, packageDir(imp.target) != packageDir(file):
				own[imp.target] = true
			case isES[imp.target]:
				edges[file] = append(edges[file], imp.target)
			}
		}
	}
	wrappers := map[string]string{} // by the name of its module in edges
	for specifier, b := range made.Barrels {
		module := importmap.BarrelPath(specifier) // no package file, which has a version
		wrappers[module] = specifier
		own[module] = true
		edges[module] = nil
		for _, imported := range b.Files() {
			if target := made.Imports[imported]; isES[target] {
				edges[module] = append(edges[module], target)
			} else {
				own[target] = true
			}
		}
	}
	modules := groupFiles(edges, own)
	for {
		looped := false
		for module, joined := range modules {
			if len(joined) > 0 && inCycle(module, modules, imports) {
				looped = true
				for _, f := range joined {
					own[f] = true
				}
			}
		}
		if !looped {
			break
		}
		modules = groupFiles(edges, own)
	}
	var removed []string
	for _, module := range slices.Sorted(maps.Keys(modules)) {
		joined := modules[module]
		if len(joined) == 0 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if specifier, ok := wrappers[module]; ok {
			b := made.Barrels[specifier]
			code, err := wrapperModule(b, joined, codes, made)
			if err != nil {
				return nil, err
			}
			b.Module = string(code)
			made.Barrels[specifier] = b
		} else {
			code, err := esModule(module, joined, codes, made)
			if err != nil {
				return nil, err
			}
			codes[module] = code
		}
		for _, f := range joined {
			delete(codes, f)
		}
		removed = append(removed, joined...)
	}
	slices.Sort(removed)
	// Only a wrapper imported a joined file by a specifier, and holds it now.
	maps.DeleteFunc(made.Imports, func(_, file string) bool { return slices.Contains(removed, file) })
	return removed, nil
}

// inCycle reports whether the module, with the files modules joins to it,
// imports another module that imports it in turn, through any others.
func inCycle(module string, modules map[string][]string, imports map[string][]esImport) bool {
	of := map[string]string{} // a file -> the module it is written in
	for mod, joined := range modules {
		of[mod] = mod
		for _, f := range joined {
			of[f] = mod
		}
	}
	next := func(mod string) []string {
		var out []string
		for _, f := range append([]string{mod}, modules[mod]...) {
			for _, imp := range imports[f] {
				if to, ok := of[imp.target]; ok && !imp.dynamic && to != mod {
					out = append(out, to)
				}
			}
		}
		return out
	}
	seen := map[string]bool{}
	stack := next(module)
	for len(stack) > 0 {
		mod := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if mod == module {
			return true
		}
		if !seen[mod] {
			seen[mod] = true
			stack = append(stack, next(mod)...)
		}
	}
	return false
}

// relativeFile is the file of the record that the import specifier names
// from the package file importer, if it is a relative import that names one,
// as written or through a redirect.
func relativeFile(made *importmap.Map, importer, specifier string) (string, bool) {
	if !strings.HasPrefix(specifier, "./") && !strings.HasPrefix(specifier, "../") {
		return "", false
	}
	written := path.Join(path.Dir(importer), specifier)
	if _, ok := made.Integrity[written]; ok {
		return written, true
	}
	if to, ok := made.Redirects[written]; ok {
		return to, true
	}
	return "", false
}

// esImports finds the relative imports of each ES module file, from its code
// in codes. A bare specifier names a package, which the import map resolves,
// so it is not one. It also gives the packages, by packageDir, with a file
// that imports or requires files by a pattern, as import(`./${name}.js`)
// does, which esbuild reads as a glob it cannot resolve here.
func esImports(files []string, codes map[string][]byte, made *importmap.Map) (map[string][]esImport, map[string]bool, error) {
	var mu sync.Mutex
	imports := map[string][]esImport{}
	// Each entry has an output of its own name: by their own, index.js and
	// index.mjs would both be written as index.js, which esbuild refuses.
	entries := make([]api.EntryPoint, len(files))
	for i, file := range files {
		entries[i] = api.EntryPoint{InputPath: file, OutputPath: strconv.Itoa(i)}
	}
	result := api.Build(api.BuildOptions{
		EntryPointsAdvanced: entries,
		Bundle:              true,
		Write:               false,
		Format:              api.FormatESModule,
		Outdir:              "out",
		LogLevel:            api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "udone-imports", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Kind == api.ResolveEntryPoint {
					return api.OnResolveResult{Path: args.Path, Namespace: packageNamespace}, nil
				}
				if !strings.HasPrefix(args.Path, ".") {
					return api.OnResolveResult{Path: args.Path, External: true}, nil
				}
				imp := esImport{dynamic: args.Kind == api.ResolveJSDynamicImport}
				if target, ok := relativeFile(made, args.Importer, args.Path); ok && (imp.dynamic || args.Kind == api.ResolveJSImportStatement) {
					imp.target = target
				}
				mu.Lock()
				defer mu.Unlock()
				imports[args.Importer] = append(imports[args.Importer], imp)
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: packageNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				code := string(codes[args.Path])
				return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	patterned := map[string]bool{}
	for _, m := range result.Errors {
		file, ok := "", false
		if m.Location != nil {
			file, ok = strings.CutPrefix(m.Location.File, packageNamespace+":")
		}
		// The plugin resolves every import but those by a pattern.
		if !ok || m.PluginName != "" || !strings.HasPrefix(m.Text, "Could not resolve ") {
			return nil, nil, errors.New(m.Text)
		}
		patterned[packageDir(file)] = true
	}
	for file := range imports {
		slices.SortFunc(imports[file], func(a, b esImport) int { return strings.Compare(a.target, b.target) })
	}
	return imports, patterned, nil
}

// esModule bundles the ES module file module with the files joined to it,
// from their code in codes. It leaves every other import as it is, but for
// one of a file of the record, which it makes relative to the module.
func esModule(module string, joined []string, codes map[string][]byte, made *importmap.Map) ([]byte, error) {
	return joinModule(module, codes[module], nil, joined, codes, made, api.LegalCommentsInline, func(target string) (string, error) {
		return relativeURL(path.Dir(hostedPath(module)), hostedPath(target)), nil
	})
}

// wrapperModule bundles the wrapper b with the files joined to it, from their
// code in codes. The wrapper is not below the package files, so it imports
// any other file of the record by a specifier, which it adds to the map. The
// files' legal comments go once each at the end: a package's icons each
// carry the same.
func wrapperModule(b importmap.Barrel, joined []string, codes map[string][]byte, made *importmap.Map) ([]byte, error) {
	files := map[string]string{}
	for _, specifier := range b.Files() {
		files[specifier] = made.Imports[specifier]
	}
	var mu sync.Mutex
	return joinModule("wrapper", []byte(b.Module), files, joined, codes, made, api.LegalCommentsEndOfFile, func(target string) (string, error) {
		specifier, err := importmap.FileSpecifier(target)
		if err != nil {
			return "", err
		}
		mu.Lock()
		defer mu.Unlock()
		made.Imports[specifier] = target
		return specifier, nil
	})
}

// joinModule bundles code, the module's, with the files joined to it, from
// their code in codes. files maps the specifiers by which the module imports
// files of the record, besides relative ones. It leaves every other import
// as it is, but for one of a file of the record, which outside names. legal
// places the files' legal comments.
func joinModule(module string, code []byte, files map[string]string, joined []string, codes map[string][]byte, made *importmap.Map, legal api.LegalComments, outside func(target string) (string, error)) ([]byte, error) {
	member := map[string]bool{module: true}
	for _, f := range joined {
		member[f] = true
	}
	result := api.Build(api.BuildOptions{
		EntryPoints:       []string{module},
		Bundle:            true,
		Write:             false,
		Format:            api.FormatESModule,
		Charset:           api.CharsetUTF8,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		LegalComments:     legal,
		LogLevel:          api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "udone-join", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Kind == api.ResolveEntryPoint {
					return api.OnResolveResult{Path: args.Path, Namespace: packageNamespace}, nil
				}
				target, ok := relativeFile(made, args.Importer, args.Path)
				if !ok && args.Importer == module {
					target, ok = files[args.Path]
				}
				switch {
				case ok && member[target] && args.Kind != api.ResolveJSDynamicImport:
					return api.OnResolveResult{Path: target, Namespace: packageNamespace}, nil
				case ok:
					name, err := outside(target)
					return api.OnResolveResult{Path: name, External: true}, err
				}
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: packageNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				contents := string(codes[args.Path])
				if args.Path == module {
					contents = string(code)
				}
				return api.OnLoadResult{Contents: &contents, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return nil, errors.New(module + ": " + result.Errors[0].Text)
	}
	return result.OutputFiles[0].Contents, nil
}
