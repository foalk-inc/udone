package importmap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// A package marked "sideEffects": false may have an entry that only
// re-exports its other files, as lucide-react's does for more than a
// thousand icons. A bundler drops the files the app does not use; a browser
// loads them all before the page can run. For such a barrel the import map
// points the specifier at a small ES module, its wrapper, that re-exports
// only the names the app imports, from the files that define them. esbuild
// writes it, so the files it imports are the ones a bundler would keep. The
// package files stay as published.

// barrelNamespace is esbuild's namespace for the wrappers during the walk:
// their metafile names start with it and a colon.
const barrelNamespace = "barrel"

// barrelFile starts the specifier by which a wrapper imports a package file,
// followed by name/path. The prefix keeps it apart from what the package
// exports under the same words.
const barrelFile = "udone:"

// wholeModule, among the names imported from a specifier, means the app uses
// the module as a whole, as with import * as or import(): no wrapper can
// cover that.
const wholeModule = "*"

// importsAndExports matches esbuild's output, with whitespace minified, when
// it holds nothing else.
var importsAndExports = regexp.MustCompile(`^(?:(?:import(?: [\w$]+,?)?(?:\{[^{}]*\}|\*as [\w$]+)?(?: ?from)?"[^"]*"|export\{[^{}]*\});?\s*)*$`)

// Barrel is the wrapper of a specifier whose package entry only re-exports.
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
// is not marked free of side effects, or its entry does more than re-export
// files of its own package: then the package loads as it is.
func barrel(pkgDir, specifier string, names []string, conditions []string, define map[string]string) (*Barrel, string, error) {
	if len(names) == 0 || slices.Contains(names, wholeModule) {
		return nil, "", nil
	}
	module, entry, err := reexports(pkgDir, specifier, "export { "+strings.Join(names, ", ")+" } from "+quote(specifier)+";", conditions, define)
	if err != nil || module == "" {
		return nil, "", err
	}
	return &Barrel{Names: names, Module: module}, entry, nil
}

// reexports bundles source, which re-exports from specifier, leaving the files
// the specifier's entry re-exports unbundled. It returns the module and the
// entry, a name relative to pkgDir, or "" when the specifier is not a barrel.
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
	// An entry that esbuild cannot take apart this way loads as it is. So
	// does one with code of its own, which the wrapper would otherwise serve
	// from somewhere it was not published.
	if len(result.Errors) > 0 || len(result.OutputFiles) != 1 || !importsAndExports.Match(result.OutputFiles[0].Contents) {
		return "", "", nil
	}
	name, err := filepath.Rel(pkgDir, entry)
	if err != nil {
		return "", "", err
	}
	return string(result.OutputFiles[0].Contents), filepath.ToSlash(name), nil
}

// quote is s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}

var (
	// esbuild writes each import of a package on a line of its own, or across
	// multiple lines for long named import lists, and an export of one's names
	// as an import and a local export.
	importFrom = regexp.MustCompile(`(?m)^import ([A-Za-z_$][\w$]*\s*,\s*\{[^}]*\}|\{[^}]*\}|[^\n;]+) from ("[^"]+");$`)
	importOnly = regexp.MustCompile(`(?m)^import ("[^"]+");$`)
	// moduleLoad matches a specifier where it loads a module: after from, as
	// in import and export ... from, after import, and in import() and
	// require(), which esbuild writes as __require() in an ES module. A
	// specifier loaded beyond the imports importFrom and importOnly read,
	// such as by export * from, import() or require(), is used whole. The
	// same name as a string anywhere else, such as a class name, loads
	// nothing.
	moduleLoad = regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*\(?\s*|\b(?:__)?require\s*\(\s*)("(?:[^"\\\n]|\\.)*")`)
	// esbuild heads the code of each file with a comment naming it.
	fileComment = regexp.MustCompile(`(?m)^// (.+)$`)
)

// importedNames reads, from esbuild's output for the app, the names imported
// from each specifier, and a file that uses it as a whole if one does. A
// specifier that a file loads other than by the imports read, as by import()
// or export * from, counts as used whole.
func importedNames(outputs []api.OutputFile, inputs map[string]bool, specifiers map[string]bool) (names map[string][]string, whole map[string]string) {
	names, whole = map[string][]string{}, map[string]string{}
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
				if slices.Contains(used, wholeModule) && whole[specifier] == "" {
					whole[specifier] = file
				}
			}
		}
	}
	for specifier := range names {
		slices.Sort(names[specifier])
		names[specifier] = slices.Compact(names[specifier])
	}
	return names, whole
}

// fileNames reads the names one file's code imports from each specifier.
func fileNames(code []byte, specifiers map[string]bool) map[string][]string {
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
	for _, m := range importFrom.FindAllSubmatch(code, -1) {
		add(m[2], clauseNames(string(m[1]))...)
	}
	for _, m := range importOnly.FindAllSubmatch(code, -1) {
		add(m[1])
	}
	loads := map[string]int{} // the mentions that load a module, by specifier
	for _, m := range moduleLoad.FindAllSubmatch(code, -1) {
		var specifier string
		if json.Unmarshal(m[1], &specifier) == nil {
			loads[specifier]++
		}
	}
	for specifier := range specifiers {
		if loads[specifier] > read[specifier] {
			names[specifier] = append(names[specifier], wholeModule)
		}
	}
	return names
}

// clauseNames are the names an import clause takes, such as D, { a as b, c }:
// default, a and c.
func clauseNames(clause string) []string {
	if strings.Contains(clause, "*") || strings.Contains(clause, `"`) {
		return []string{wholeModule}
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
