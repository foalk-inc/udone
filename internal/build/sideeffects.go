package build

import (
	"context"
	"encoding/json"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/viteenv"
)

// quietNamespace holds, in the build that tells which modules are quiet, each
// module with its imports taken out.
const quietNamespace = "udone-quiet"

var (
	// importDecl is an import declaration that declares names, as esbuild
	// prints it: not import(), import.meta, nor sideEffectImport.
	importDecl = regexp.MustCompile(`(?m)^import [\w$*{](?:[^;"]|"(?:[^"\\]|\\.)*")*;`)
	// sideEffectImport is an import declaration that declares no name, as
	// esbuild prints it, as import "./setup.ts";.
	sideEffectImport = regexp.MustCompile(`(?m)^import "(?:[^"\\]|\\.)*";`)
	// exportClause is an export of names or of another module's, as esbuild
	// prints it: it runs nothing.
	exportClause = regexp.MustCompile(`(?m)^export (?:\{[^}]*\}|\*(?: as [\w$]+)?)(?: from "(?:[^"\\]|\\.)*")?;`)
)

// quietModules reports which of the app's modules only an import() reaches
// from entry, as the metafile meta finds them, are quiet: running one only
// declares its names, from values that do not depend on when it runs. So it
// may run at any time after the modules it imports, as long as it runs before
// the modules that import it, which is what import order already guarantees.
// entryAwaits tells whether entry awaits at the top.
//
// esbuild tells: a module is quiet if, with its imports taken out, a bundle
// that imports it is empty. Such a module calls nothing at the top but what
// is marked pure, writes nothing outside itself, and reads no binding it
// imports at the top, for the module that exports a binding may change it
// (with its imports taken out, such a read is of a property of an unknown
// object, which esbuild keeps). Reading imported bindings in functions is
// fine: they run later. See quietCode for what Solid's compiler adds.
//
// A module that imports a style sheet is not quiet: where its sheet comes in
// the cascade depends on when it runs. Nor is one that imports a package the
// page's modules do not: the first import of a package runs it.
func quietModules(ctx context.Context, c compiler, env viteenv.Env, appDir, outDir string, meta *metaInputs, entry string, entryAwaits bool) (map[string]bool, error) {
	page := meta.order(entry, nil)
	ran := map[string]bool{} // the packages that have run before any import()
	for _, key := range page {
		for _, imp := range meta.Inputs[key].Imports {
			if imp.Kind == "import-statement" && imp.External && isPackage(imp.Path) {
				ran[imp.Path] = true
			}
		}
	}
	var lazy []string
	for _, key := range slices.Sorted(maps.Keys(meta.Inputs)) {
		sheet := slices.ContainsFunc(meta.Inputs[key].Imports, func(imp metaImport) bool {
			return strings.HasPrefix(imp.Path, styleNamespace+":") || strings.HasPrefix(imp.Path, cssModuleNamespace+":")
		})
		runs := slices.ContainsFunc(meta.Inputs[key].Imports, func(imp metaImport) bool {
			return imp.Kind == "import-statement" && imp.External && isPackage(imp.Path) && !ran[imp.Path]
		})
		if appModule(key) && !slices.Contains(page, key) && !sheet && !runs {
			lazy = append(lazy, key)
		}
	}
	if entryAwaits {
		page = page[:len(page)-1] // a lazy module can run before the entry ends
	}
	quiet := map[string]bool{}
	if len(lazy) == 0 {
		return quiet, nil
	}
	keys := append(slices.Clone(page), lazy...)
	points := make([]api.EntryPoint, len(keys))
	for i, key := range keys {
		// Named by index: names that differ only in case, as
		// PageLoadRecovery.tsx and pageLoadRecovery.ts, would clash on Windows.
		points[i] = api.EntryPoint{InputPath: key, OutputPath: strconv.Itoa(i)}
	}
	scratch := &bundled{imports: map[string]bool{}}
	compiled := api.Build(api.BuildOptions{
		EntryPointsAdvanced: points,
		AbsWorkingDir:       appDir,
		Outdir:              outDir, Outbase: appDir,
		Write: false, Metafile: true,
		Platform: api.PlatformBrowser, Format: api.FormatESModule, Charset: api.CharsetUTF8,
		LogLevel:    api.LogLevelSilent,
		TsconfigRaw: compat.Tsconfig(appDir),
		Plugins:     []api.Plugin{appModules(ctx, c, env, appDir, nil, scratch, nil)},
	})
	if len(compiled.Errors) > 0 {
		return nil, bundleError(appDir, compiled.Errors[0])
	}
	var built struct {
		Outputs map[string]struct {
			EntryPoint string `json:"entryPoint"`
		} `json:"outputs"`
	}
	if err := json.Unmarshal([]byte(compiled.Metafile), &built); err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, file := range compiled.OutputFiles {
		files[filepath.Clean(file.Path)] = string(file.Contents)
	}
	code := map[string]string{}
	for out, o := range built.Outputs {
		code[o.EntryPoint] = files[filepath.Join(appDir, filepath.FromSlash(out))]
	}
	delegated := map[string]bool{}
	for _, key := range page {
		for _, call := range delegateCalls(code[key]) {
			for _, name := range call.names {
				delegated[name] = true
			}
		}
	}
	for _, key := range lazy {
		if js := code[key]; js != "" && quietCode(withoutDelegated(js, delegated)) {
			quiet[key] = true
		}
	}
	return quiet, nil
}

// delegateCall is a call of Solid's delegateEvents() at the top of a module,
// with the event names it delegates.
type delegateCall struct {
	statement string
	names     []string
}

// delegateCalls finds the calls of Solid's delegateEvents() at the top of the
// module code, as esbuild prints it, that name the events in a literal array,
// as Solid's compiler writes them.
//
// Such a call adds each name that Solid has not delegated yet to its set of
// delegated events, which it never takes one from, and listens for the event
// on each root. For names Solid delegated already, it does nothing.
func delegateCalls(code string) []delegateCall {
	var calls []delegateCall
	for _, decl := range importDecl.FindAllString(code, -1) {
		specifier, items := importItems(decl)
		for _, item := range items {
			if specifier != solidWeb || item.name != "delegateEvents" {
				continue
			}
			call := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(item.local) + `\(\[((?:"[\w-]*"(?:, )?)*)\]\);$`)
			for _, m := range call.FindAllStringSubmatch(code, -1) {
				var names []string
				if err := json.Unmarshal([]byte("["+m[1]+"]"), &names); err == nil {
					calls = append(calls, delegateCall{m[0], names})
				}
			}
		}
	}
	return calls
}

// withoutDelegated is the module code without its calls of Solid's
// delegateEvents() that name only events in delegated, which Solid has
// delegated before the module runs: they do nothing.
func withoutDelegated(code string, delegated map[string]bool) string {
	for _, call := range delegateCalls(code) {
		if !slices.ContainsFunc(call.names, func(name string) bool { return !delegated[name] }) {
			code = strings.Replace(code, call.statement, "", 1)
		}
	}
	return code
}

// solidWeb is the module Solid's compiler imports its runtime from.
const solidWeb = "@solidjs/web"

// importsObject names, in the code quietCode checks, the object whose
// properties stand for the bindings the module imports.
const importsObject = "__udoneImports"

// quietCode reports whether a bundle that imports the module code, as
// esbuild prints it, is empty once its imports are taken out. Each name it
// imported is then a property of an object esbuild knows nothing of, so that
// it keeps any read of one at the top, even by typeof. A call is dropped only
// if the code marks it pure, as Solid's compiler marks its template() calls.
// A module that imports a module for its side effects alone is not quiet.
func quietCode(code string) bool {
	if sideEffectImport.MatchString(code) {
		return false
	}
	define := map[string]string{}
	for _, decl := range importDecl.FindAllString(code, -1) {
		_, items := importItems(decl)
		for _, item := range items {
			define[item.local] = importsObject + "." + item.local
		}
	}
	bare := exportClause.ReplaceAllString(importDecl.ReplaceAllString(code, ""), "")
	// Printed once with the reads in place, which esbuild would drop as it
	// drops reads of what it defines.
	read := api.Transform(bare, api.TransformOptions{Loader: api.LoaderJS, Format: api.FormatESModule, Define: define, LogLevel: api.LogLevelSilent})
	if len(read.Errors) > 0 {
		return false
	}
	return bareQuiet(string(read.Code))
}

// bareQuiet reports whether a bundle that imports the module code, which
// imports nothing, is empty.
func bareQuiet(code string) bool {
	result := api.Build(api.BuildOptions{
		EntryPoints: []string{"entry"},
		Bundle:      true, Write: false,
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		MinifySyntax: true, MinifyWhitespace: true,
		LogLevel: api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "quiet", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Kind == api.ResolveEntryPoint || args.Path == "module" && args.Namespace == quietNamespace {
					return api.OnResolveResult{Path: args.Path, Namespace: quietNamespace}, nil
				}
				// What is left is import() in functions.
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: quietNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				if args.Path == "entry" {
					entry := `import "module";`
					return api.OnLoadResult{Contents: &entry, Loader: api.LoaderJS}, nil
				}
				return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	// Taking the imports out can break a module, as one that exports a name
	// it imports: it is not known quiet.
	return len(result.Errors) == 0 && len(result.OutputFiles) == 1 && strings.TrimSpace(string(result.OutputFiles[0].Contents)) == ""
}

// importItem is a name an import declaration imports: name is the exported
// name, "default" or, for the namespace, "*"; local is the name it declares.
type importItem struct{ name, local string }

// importItems is the specifier and the names of the import declaration decl,
// as esbuild prints it.
func importItems(decl string) (string, []importItem) {
	clause, from, ok := strings.Cut(strings.TrimPrefix(decl, "import "), ` from "`)
	if !ok {
		return "", nil // import "x";
	}
	var specifier string
	if err := json.Unmarshal([]byte(`"`+strings.TrimSuffix(from, ";")), &specifier); err != nil {
		return "", nil
	}
	var items []importItem
	if open := strings.Index(clause, "{"); open >= 0 {
		for _, item := range strings.Split(strings.Trim(clause[open:], "{} \n"), ",") {
			name, local, as := strings.Cut(strings.TrimSpace(item), " as ")
			if !as {
				local = name
			}
			if local != "" {
				items = append(items, importItem{strings.Trim(name, `"`), local})
			}
		}
		clause = clause[:open]
	}
	for _, item := range strings.Split(clause, ",") {
		item = strings.TrimSpace(item)
		if local, ok := strings.CutPrefix(item, "* as "); ok {
			items = append(items, importItem{"*", local})
		} else if item != "" {
			items = append(items, importItem{"default", item})
		}
	}
	return specifier, items
}
