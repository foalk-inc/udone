package build

import (
	"encoding/json"
	"maps"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
)

// quietNamespace holds, in the build that tells which modules are quiet, each
// module with its imports taken out.
const quietNamespace = "udone-quiet"

var (
	// importDecl is an import declaration as esbuild prints it, but for
	// import() and import.meta, which start with "import(" and "import.".
	importDecl = regexp.MustCompile(`(?m)^import [\w$*{"](?:[^;"]|"(?:[^"\\]|\\.)*")*;`)
	// exportClause is an export of names or of another module's, as esbuild
	// prints it: it runs nothing.
	exportClause = regexp.MustCompile(`(?m)^export (?:\{[^}]*\}|\*(?: as [\w$]+)?)(?: from "(?:[^"\\]|\\.)*")?;`)
)

// quietModules reports which of the app's modules only an import() reaches
// from entry, as the metafile meta finds them, are quiet: running one only
// declares its names, from values that do not depend on when it runs. So it
// may run at any time after the modules it imports, as long as it runs before
// the modules that import it, which is what import order already guarantees.
// entryAwaits tells whether entry awaits at the top; compiled holds the code
// of the page's modules and of the lazy ones, as compileModules gives it.
//
// esbuild tells: a module is quiet if, with its imports taken out, a bundle
// that imports it is empty. Such a module calls nothing at the top but what
// is marked pure, writes nothing outside itself, and reads no binding it
// imports at the top, for the module that exports a binding may change it
// (with its imports taken out, such a read is of an unknown global, which
// esbuild keeps). Reading imported bindings in functions is fine: they run
// later. See quietCode for what Solid's compiler adds. A module that imports
// a style sheet is not quiet: where its sheet comes in the cascade depends on
// when it runs.
func quietModules(meta *metaInputs, entry string, entryAwaits bool, compiled map[string]compiledModule) map[string]bool {
	page := meta.order(entry, nil)
	var lazy []string
	for _, key := range slices.Sorted(maps.Keys(meta.Inputs)) {
		sheet := slices.ContainsFunc(meta.Inputs[key].Imports, func(imp metaImport) bool {
			return strings.HasPrefix(imp.Path, styleNamespace+":") || strings.HasPrefix(imp.Path, cssModuleNamespace+":")
		})
		if appModule(key) && !slices.Contains(page, key) && !sheet {
			lazy = append(lazy, key)
		}
	}
	if entryAwaits {
		page = page[:len(page)-1] // a lazy module can run before the entry ends
	}
	delegated := map[string]bool{}
	for _, key := range page {
		for _, call := range delegateCalls(compiled[key].code) {
			for _, name := range call.names {
				delegated[name] = true
			}
		}
	}
	codes := make([]string, len(lazy))
	var names []string
	for i, key := range lazy {
		codes[i] = withoutDelegated(compiled[key].code, delegated)
		names = append(names, importedNames(codes[i])...)
	}
	known := knownGlobals(names)
	found := make([]bool, len(lazy))
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				found[i] = codes[i] != "" && quietCode(codes[i], known)
			}
		})
	}
	for i := range lazy {
		next <- i
	}
	close(next)
	wg.Wait()
	quiet := map[string]bool{}
	for i, key := range lazy {
		if found[i] {
			quiet[key] = true
		}
	}
	return quiet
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

// quietCode reports whether a bundle that imports the module code, as
// esbuild prints it, is empty once its imports are taken out. A name it
// imported is then a global, which esbuild keeps a read of, but for one it
// knows, such as Map: a module that imports such a name is not quiet. known
// holds those of its names that esbuild knows, as knownGlobals finds them.
//
// Solid's template() is pure, as Solid's compiler for Babel marks it: it only
// returns a function that makes the template's elements when first called.
// The compiler udone runs does not mark it.
func quietCode(code string, known map[string]bool) bool {
	var pure []string
	for _, decl := range importDecl.FindAllString(code, -1) {
		specifier, items := importItems(decl)
		for _, item := range items {
			if known[item.local] {
				return false
			}
			if specifier == solidWeb && item.name == "template" {
				pure = append(pure, item.local)
			}
		}
	}
	kept, ok := bareBundle(exportClause.ReplaceAllString(importDecl.ReplaceAllString(code, ""), ""), pure)
	return ok && kept == ""
}

// importedNames are the names the import declarations of the module code,
// as esbuild prints it, declare.
func importedNames(code string) []string {
	var names []string
	for _, decl := range importDecl.FindAllString(code, -1) {
		_, items := importItems(decl)
		for _, item := range items {
			names = append(names, item.local)
		}
	}
	return names
}

// knownGlobals reports which of names esbuild knows as globals that reading
// does nothing, such as Map: it drops a read of those, in one bundle of a
// read of each.
func knownGlobals(names []string) map[string]bool {
	names = slices.Compact(slices.Sorted(slices.Values(names)))
	var code strings.Builder
	for _, name := range names {
		code.WriteString(name + ";\n")
	}
	kept, ok := bareBundle(code.String(), nil)
	if !ok && len(names) > 1 {
		// One of them breaks the bundle: take them one at a time.
		known := map[string]bool{}
		for _, name := range names {
			maps.Copy(known, knownGlobals([]string{name}))
		}
		return known
	}
	left := map[string]bool{}
	for _, name := range identifier.FindAllString(kept, -1) {
		left[name] = true
	}
	known := map[string]bool{}
	for _, name := range names {
		known[name] = ok && !left[name]
	}
	return known
}

// identifier is a name in JavaScript, as esbuild prints it.
var identifier = regexp.MustCompile(`[\p{L}\p{Nl}$_][\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}$]*`)

// bareBundle is what a bundle that imports the module code, which imports
// nothing, keeps of it, with calls of the globals pure dropped too, and
// whether it bundles.
func bareBundle(code string, pure []string) (string, bool) {
	result := api.Build(api.BuildOptions{
		EntryPoints: []string{"entry"},
		Bundle:      true, Write: false,
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		MinifySyntax: true, MinifyWhitespace: true,
		Pure:     pure,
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
	if len(result.Errors) > 0 || len(result.OutputFiles) != 1 {
		return "", false
	}
	return strings.TrimSpace(string(result.OutputFiles[0].Contents)), true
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
