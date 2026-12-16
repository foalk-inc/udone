package importmap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// A package marked "sideEffects": false may have an entry that re-exports its
// other files, as lucide-react's does for more than a thousand icons. A
// bundler drops the files the app does not use; a browser loads them all
// before the page can run. For such a barrel the import map points the
// specifier at a small ES module, its wrapper, that re-exports only the names
// the app imports, from the files that define them. esbuild takes the entry
// apart, so the files the wrapper imports are the ones a bundler would keep.
// The entry may have code of its own too, as lucide's does: "sideEffects":
// false is what makes skipping it safe, for its code has nothing to run that
// an app importing only the names it re-exports could miss, as long as that
// code does not use those names, such as by Menu.Item = MenuItem. An app that
// imports a name the entry defines itself loads the entry, which imports
// every file it re-exports, so the package loads as published then. The
// package files stay as published.

// barrelNamespace is esbuild's namespace for the wrappers during the walk:
// their metafile names start with it and a colon.
const barrelNamespace = "barrel"

// barrelFile starts the specifier by which a wrapper imports a package file,
// followed by name/path. The prefix keeps it apart from what the package
// exports under the same words.
const barrelFile = "udone:"

// WholeModule, among the names imported from a specifier, means the app uses
// the module as a whole, as with import * as or import(): no wrapper can
// cover that. ClauseBindings binds the name of an import * as to it.
const WholeModule = "*"

var (
	// fileImport matches, in esbuild's output with whitespace minified, an
	// import of a package file: its clause, as X,{a as b} or *as ns, and the
	// file. A name as a string literal is left out, so that the name loads
	// from the entry.
	fileImport = regexp.MustCompile(`import\s*([^"'();]*?)\s*from\s*"(` + barrelFile + `[^"]*)"`)
	// namespaceGetters matches esbuild's call that gives the entry's
	// namespace object, which it makes for export * from, a getter for each
	// name, as __export(ns,{A:()=>a}).
	namespaceGetters = regexp.MustCompile(`\b__export\([\w$]+,\{[^{}]*\}\)`)
	// lastExport matches the export that ends esbuild's output.
	lastExport = regexp.MustCompile(`export\s*\{([^{}]*)\}\s*;?\s*$`)
)

// Barrel is the wrapper of a specifier whose package entry re-exports files.
type Barrel struct {
	// Names are the names the app imports from the specifier.
	Names []string `json:"names"`
	// Module re-exports them, importing each package file by a specifier
	// that the import map resolves.
	Module string `json:"module"`
}

// BarrelPath is where the wrapper of specifier is, below udone's own files.
func BarrelPath(specifier string) string {
	return "barrel/" + specifier + ".js"
}

// BarrelModule is the wrapper of specifier.
func (r *Map) BarrelModule(specifier string) (string, bool) {
	b, ok := r.Barrels[specifier]
	return b.Module, ok
}

// wrapperImport matches an import of a package file in a wrapper.
var wrapperImport = regexp.MustCompile(`from\s*"(` + barrelFile + `[^"]*)"`)

// Files are the specifiers by which the wrapper imports package files, which
// the import map resolves.
func (b Barrel) Files() []string {
	var files []string
	for _, m := range wrapperImport.FindAllStringSubmatch(b.Module, -1) {
		files = append(files, m[1])
	}
	return files
}

// FileSpecifier is a specifier by which a wrapper can import the package file,
// a name@version/path, for the import map to resolve.
func FileSpecifier(file string) (string, error) {
	tree, err := TreePath(file)
	if err != nil {
		return "", err
	}
	return barrelFile + tree, nil
}

// Stale lists, sorted, the specifiers whose wrappers miss a name the app
// imports, or that the app now uses as a whole.
func (r *Map) Stale(app *App) []string {
	var stale []string
	for specifier, b := range r.Barrels {
		for _, name := range app.Names[specifier] {
			if !slices.Contains(b.Names, name) {
				stale = append(stale, specifier)
				break
			}
		}
	}
	slices.Sort(stale)
	return stale
}

// barrel is the wrapper of specifier exporting names, and the package file it
// replaces, a name relative to pkgDir. It is nil when the specifier's package
// is not marked free of side effects, or its entry defines one of the names
// itself rather than re-export it from a file of its own package: then the
// package loads as it is, and own lists, sorted, the names the entry defines.
func barrel(pkgDir, specifier string, names []string, conditions []string, define map[string]string) (b *Barrel, entry string, own []string, err error) {
	if len(names) == 0 || slices.Contains(names, WholeModule) {
		return nil, "", nil, nil
	}
	output, entry, err := reexports(pkgDir, specifier, "export { "+strings.Join(names, ", ")+" } from "+Quote(specifier)+";", conditions, define)
	if err != nil || output == "" {
		return nil, "", nil, err
	}
	module, own := wrapper(output)
	if module == "" {
		return nil, "", own, nil
	}
	return &Barrel{Names: names, Module: module}, entry, nil, nil
}

// reexports bundles source, which re-exports from specifier, leaving the files
// the specifier's entry imports unbundled. It returns esbuild's output and the
// entry, a name relative to pkgDir, or "" when the specifier's package is not
// marked free of side effects or esbuild cannot take its entry apart.
func reexports(pkgDir, specifier, source string, conditions []string, define map[string]string) (string, string, error) {
	pkg := filepath.Join(pkgDir, filepath.FromSlash(PackageName(specifier)))
	manifest, err := os.ReadFile(filepath.Join(pkg, "package.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", "", nil
	} else if err != nil {
		return "", "", err
	}
	var declared struct {
		SideEffects any `json:"sideEffects"`
	}
	if err := json.Unmarshal(manifest, &declared); err != nil {
		return "", "", fmt.Errorf("%s: %w", filepath.Join(pkg, "package.json"), err)
	}
	if declared.SideEffects != false {
		return "", "", nil
	}

	entry := ""
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: source, ResolveDir: pkgDir},
		AbsWorkingDir: pkgDir,
		NodePaths:     []string{pkgDir},
		Bundle:        true, Write: false,
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		Conditions: conditions, Define: define,
		MinifyWhitespace: true, // also drops the comments naming files
		LegalComments:    api.LegalCommentsNone,
		LogLevel:         api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "barrel", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.PluginData == barrelNamespace {
					return api.OnResolveResult{}, nil
				}
				if args.Importer == "<stdin>" {
					found := b.Resolve(args.Path, api.ResolveOptions{ResolveDir: args.ResolveDir, Kind: args.Kind, PluginData: barrelNamespace})
					if len(found.Errors) > 0 {
						return api.OnResolveResult{}, errors.New(found.Errors[0].Text)
					}
					entry = found.Path
					return api.OnResolveResult{Path: found.Path}, nil
				}
				// What the entry re-exports is left unresolved: an entry may
				// name thousands of files, and the walk resolves the few that
				// remain. Only files of the same package are known to be free
				// of side effects, so that esbuild may drop those not needed.
				file := filepath.Join(args.ResolveDir, filepath.FromSlash(args.Path))
				rel, err := filepath.Rel(pkg, file)
				if !strings.HasPrefix(args.Path, ".") || err != nil || !filepath.IsLocal(rel) {
					return api.OnResolveResult{}, fmt.Errorf("%s is outside the package", args.Path)
				}
				name, _ := filepath.Rel(pkgDir, file) // inside pkg, so inside pkgDir
				return api.OnResolveResult{Path: barrelFile + filepath.ToSlash(name), External: true, SideEffects: api.SideEffectsFalse}, nil
			})
		}}},
	})
	// An entry that esbuild cannot take apart this way loads as it is.
	if len(result.Errors) > 0 || len(result.OutputFiles) != 1 {
		return "", "", nil
	}
	name, err := filepath.Rel(pkgDir, entry)
	if err != nil {
		return "", "", err
	}
	return string(result.OutputFiles[0].Contents), filepath.ToSlash(name), nil
}

// origin is where esbuild's output takes a name it exports from: a package
// file, as the specifier by which a wrapper imports it, and the name the file
// exports, or WholeModule for its namespace. The file is "" for a name the
// entry defines itself, as code of its own or through export * from, which
// esbuild cannot follow into a file it leaves unbundled, and for a name the
// entry's code uses, such as by Menu.Item = MenuItem: the wrapper would skip
// what that code does to it.
type origin struct{ file, name string }

// exportsOf reads, from esbuild's output, where each name it exports comes
// from, by the name as exported.
func exportsOf(output string) map[string]origin {
	bound := map[string]origin{} // by the local name
	for _, m := range fileImport.FindAllStringSubmatch(output, -1) {
		for local, name := range ClauseBindings(m[1]) {
			bound[local] = origin{m[2], name}
		}
	}
	exports := map[string]origin{}
	last := lastExport.FindStringSubmatchIndex(output)
	if last == nil {
		return exports
	}
	// The entry's code is what remains without the imports of files, the
	// export, and the getters esbuild makes for export * from. A file whose
	// local name it mentions, even in a string, counts as used, for the code
	// could change what the file exports through any of its names.
	code := fileImport.ReplaceAllString(output[:last[0]], ";")
	code = namespaceGetters.ReplaceAllString(code, ";")
	used := map[string]bool{} // files, by the specifier
	for local, o := range bound {
		if mentions(code, local) {
			used[o.file] = true
		}
	}
	for exported, local := range exportList(output[last[2]:last[3]]) {
		if o := bound[local]; !used[o.file] {
			exports[exported] = o
		} else {
			exports[exported] = origin{}
		}
	}
	return exports
}

// ExportedNames maps each name the export that ends esbuild's output, as
// export{a,b as c}, exports to its local name: here a to a, and c to b.
func ExportedNames(output string) map[string]string {
	last := lastExport.FindStringSubmatch(output)
	if last == nil {
		return map[string]string{}
	}
	return exportList(last[1])
}

// exportList maps each name a list of exports, as a,b as c, exports to its
// local name.
func exportList(list string) map[string]string {
	names := map[string]string{}
	for item := range strings.SplitSeq(list, ",") {
		local, exported, renamed := strings.Cut(strings.TrimSpace(item), " as ")
		if !renamed {
			exported = local
		}
		if local = strings.TrimSpace(local); local != "" {
			names[strings.TrimSpace(exported)] = local
		}
	}
	return names
}

// mentions reports whether code has the identifier name, not as part of a
// longer one.
func mentions(code, name string) bool {
	return regexp.MustCompile(`(?:^|[^\w$])` + regexp.QuoteMeta(name) + `(?:[^\w$]|$)`).MatchString(code)
}

// wrapper is the module that re-exports what esbuild's output for an entry
// exports, each name from the package file it comes from. It is "" when the
// entry defines a name itself, or its code uses one, as by
// Menu.Item = MenuItem: the wrapper would have to load the entry, which
// imports every file it re-exports. own lists, sorted, those names.
func wrapper(output string) (module string, own []string) {
	exports := exportsOf(output)
	byFile := map[string][]string{} // what each file exports, as name as exported
	var lines []string
	for _, exported := range slices.Sorted(maps.Keys(exports)) {
		switch o := exports[exported]; {
		case o.file == "":
			own = append(own, exported)
		case o.name == WholeModule:
			lines = append(lines, "export*as "+exported+" from"+Quote(o.file)+";")
		default:
			byFile[o.file] = append(byFile[o.file], o.name+" as "+exported)
		}
	}
	if len(own) > 0 || len(exports) == 0 {
		return "", own
	}
	for _, file := range slices.Sorted(maps.Keys(byFile)) {
		lines = append(lines, "export{"+strings.Join(byFile[file], ",")+"}from"+Quote(file)+";")
	}
	return strings.Join(lines, "\n"), nil
}

// fromFiles reports whether esbuild's output for an entry exports a name that
// comes from a package file, which a wrapper could import alone.
func fromFiles(output string) bool {
	for _, o := range exportsOf(output) {
		if o.file != "" {
			return true
		}
	}
	return false
}

// ClauseBindings are the local names an import clause, such as X,{a as b}
// or *as ns, binds, each to the name it imports: here default, a and
// WholeModule. A clause may span lines, as esbuild writes a long one when it
// does not minify.
func ClauseBindings(clause string) map[string]string {
	bindings := map[string]string{}
	before, list, braces := strings.Cut(clause, "{")
	for part := range strings.SplitSeq(before, ",") {
		part = strings.TrimSpace(part)
		if ns, ok := strings.CutPrefix(part, "*"); ok {
			bindings[strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ns), "as"))] = WholeModule
		} else if part != "" {
			bindings[part] = "default"
		}
	}
	if braces {
		for item := range strings.SplitSeq(strings.TrimSuffix(strings.TrimSpace(list), "}"), ",") {
			name, local, renamed := strings.Cut(strings.TrimSpace(item), " as ")
			if !renamed {
				local = name
			}
			if name, local = strings.TrimSpace(name), strings.TrimSpace(local); local != "" {
				bindings[local] = name
			}
		}
	}
	return bindings
}

// Quote is s as a JavaScript string literal.
func Quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}

var (
	// esbuild writes each import of a package on a line of its own, or across
	// multiple lines for long named import lists, and an export of one's names
	// as an import and a local export.
	importFrom = regexp.MustCompile(`(?m)^import ([A-Za-z_$][\w$]*\s*,\s*\{[^}]*\}|\{[^}]*\}|[^\n;]+) from ("[^"]+");$`)
	importOnly = regexp.MustCompile(`(?m)^import ("[^"]+");$`)
	// staticLoad matches a specifier where an import or export statement
	// loads it: after from, or right after import. A specifier loaded beyond
	// the imports importFrom and importOnly read, such as by export * from,
	// is used whole. The same name as a string anywhere else, such as a class
	// name, loads nothing. import() and require() are read from esbuild's
	// metafile instead, for esbuild keeps the comments in them.
	staticLoad = regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*)("(?:[^"\\\n]|\\.)*")`)
	// esbuild heads the code of each file with a comment naming it.
	fileComment = regexp.MustCompile(`(?m)^// (.+)$`)
	// Minified, esbuild writes the imports of packages one after another,
	// with no spaces but around as.
	minifiedImportFrom = regexp.MustCompile(`(?:^|[;}\n])import\s*((?:[A-Za-z_$][\w$]*\s*,\s*)?(?:\{[^}]*\}|\*\s*as\s+[A-Za-z_$][\w$]*)|[A-Za-z_$][\w$]*)\s*from\s*("[^"]+")`)
	minifiedImportOnly = regexp.MustCompile(`(?:^|[;}\n])import\s*("[^"]+")`)
)

// importedNames reads, from esbuild's output for the app and its metafile,
// the names imported from each specifier, a file that uses it as a whole if
// one does, and, by specifier and name, a file that imports the name. A
// specifier that a file loads other than by the imports read, as by import()
// or export * from, counts as used whole.
func importedNames(outputs []api.OutputFile, meta metafile, specifiers map[string]bool) (names map[string][]string, whole map[string]string, namedIn map[string]map[string]string) {
	names, whole, namedIn = map[string][]string{}, map[string]string{}, map[string]map[string]string{}
	inputs := make(map[string]bool, len(meta.Inputs))
	for _, file := range slices.Sorted(maps.Keys(meta.Inputs)) {
		inputs[file] = true
		for _, specifier := range meta.loads(file, specifiers) {
			names[specifier] = append(names[specifier], WholeModule)
			if whole[specifier] == "" {
				whole[specifier] = file
			}
		}
	}
	for _, output := range outputs {
		var headers [][]int
		for _, h := range fileComment.FindAllSubmatchIndex(output.Contents, -1) {
			if inputs[string(output.Contents[h[2]:h[3]])] {
				headers = append(headers, h)
			}
		}
		for i, header := range headers {
			end := len(output.Contents)
			if i+1 < len(headers) {
				end = headers[i+1][0]
			}
			file, code := string(output.Contents[header[2]:header[3]]), output.Contents[header[1]:end]
			for specifier, used := range fileNames(code, specifiers) {
				names[specifier] = append(names[specifier], used...)
				if slices.Contains(used, WholeModule) && whole[specifier] == "" {
					whole[specifier] = file
				}
				if namedIn[specifier] == nil {
					namedIn[specifier] = map[string]string{}
				}
				for _, name := range used {
					if namedIn[specifier][name] == "" {
						namedIn[specifier][name] = file
					}
				}
			}
		}
	}
	for specifier := range names {
		slices.Sort(names[specifier])
		names[specifier] = slices.Compact(names[specifier])
	}
	return names, whole, namedIn
}

// MinifiedNames reads, from code that esbuild bundled and minified and from
// the build's metafile, the names imported from each of specifiers, as
// App.Names has them. An import or export statement of a specifier that it
// cannot read counts as used whole, so an import it misreads can only add
// "*", never leave a name out; import() and require() it reads from the
// metafile, as WalkApp does.
func MinifiedNames(code []byte, metafileJSON string, specifiers map[string]bool) (map[string][]string, error) {
	var meta metafile
	if err := json.Unmarshal([]byte(metafileJSON), &meta); err != nil {
		return nil, err
	}
	names := readNames(code, specifiers, minifiedImportFrom, minifiedImportOnly)
	for input := range meta.Inputs {
		for _, specifier := range meta.loads(input, specifiers) {
			names[specifier] = append(names[specifier], WholeModule)
		}
	}
	for specifier := range names {
		slices.Sort(names[specifier])
		names[specifier] = slices.Compact(names[specifier])
	}
	return names, nil
}

// fileNames reads the names one file's code imports from each specifier.
func fileNames(code []byte, specifiers map[string]bool) map[string][]string {
	return readNames(code, specifiers, importFrom, importOnly)
}

// readNames reads the names code imports from each specifier, by from, which
// matches an import's clause and its quoted specifier, and only, which matches
// an import of the specifier alone.
func readNames(code []byte, specifiers map[string]bool, from, only *regexp.Regexp) map[string][]string {
	names := map[string][]string{}
	read := map[string]int{} // the mentions understood, by specifier
	add := func(quoted []byte, more ...string) {
		var specifier string
		if json.Unmarshal(quoted, &specifier) != nil {
			return
		}
		read[specifier]++
		names[specifier] = append(names[specifier], more...)
	}
	for _, m := range from.FindAllSubmatch(code, -1) {
		add(m[2], clauseNames(string(m[1]))...)
	}
	for _, m := range only.FindAllSubmatch(code, -1) {
		add(m[1])
	}
	loads := map[string]int{} // the statements that load a module, by specifier
	for _, m := range staticLoad.FindAllSubmatch(code, -1) {
		var specifier string
		if json.Unmarshal(m[1], &specifier) == nil {
			loads[specifier]++
		}
	}
	for specifier := range specifiers {
		if loads[specifier] > read[specifier] {
			names[specifier] = append(names[specifier], WholeModule)
		}
	}
	return names
}

// loads are the specifiers among specifiers that file, an input of m, loads
// by import() or require(), which take the module as a whole.
func (m metafile) loads(file string, specifiers map[string]bool) []string {
	var whole []string
	for _, imp := range m.Inputs[file].Imports {
		if imp.External && specifiers[imp.Path] && (imp.Kind == "dynamic-import" || imp.Kind == "require-call") {
			whole = append(whole, imp.Path)
		}
	}
	return whole
}

// clauseNames are the names an import clause takes, such as D, { a as b, c }:
// default, a and c.
func clauseNames(clause string) []string {
	if strings.Contains(clause, "*") || strings.Contains(clause, `"`) {
		return []string{WholeModule}
	}
	var names []string
	before, list, braces := strings.Cut(clause, "{")
	if strings.Trim(before, " ,") != "" {
		names = append(names, "default")
	}
	if braces {
		for item := range strings.SplitSeq(strings.TrimSuffix(strings.TrimSpace(list), "}"), ",") {
			if name, _, _ := strings.Cut(strings.TrimSpace(item), " as "); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}
