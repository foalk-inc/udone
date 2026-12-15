package build

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/viteenv"
)

// Namespaces and marks of the split build: see split.
const (
	// chunkEntryNamespace holds the module each chunk is built from.
	chunkEntryNamespace = "udone-chunk-entry"
	// refNamespace holds, in one chunk, a module of another chunk: it
	// imports that module's exports from the chunk that has it.
	refNamespace = "udone-ref"
	// sheetsNamespace holds the module that loads a lazy chunk's style
	// sheets.
	sheetsNamespace = "udone-sheets"
	// chunkSpecifier starts the specifier one chunk imports another by: the
	// import map maps it to the chunk's file, so that a chunk's name
	// depends on its own content alone, though chunks import each other.
	chunkSpecifier = "@udone/chunk/"
	// lazyMark starts an import() of a module of another chunk, which split
	// replaces with an import() of the chunk that has it.
	lazyMark = "udone-lazy:"
	// packageSheetMark starts a string that name replaces with the URL and
	// the integrity of a package's style sheet that a chunk links, by the
	// specifier the app imports it by: known once the packages are hosted.
	packageSheetMark = "udone-package-sheet:"
	// sheetsMark starts the import of a lazy chunk's sheets module, by the
	// chunk's index.
	sheetsMark = "udone-sheets:"
	// sheetMark starts a string that name replaces with the URL of an app's
	// style sheet a lazy chunk loads, by its name relative to the app: the
	// sheet's file named by its content, known once the sheets are built.
	sheetMark = "udone-sheet:"
	// loadMark starts a string that name replaces with what an import() of
	// a lazy module, by its name relative to the app, starts loading at
	// once: see lazyLoad.
	loadMark = "udone-load:"
)

var (
	lazyImport         = regexp.MustCompile(`import\("` + regexp.QuoteMeta(lazyMark) + `([^"]*)"\)`)
	starExport         = regexp.MustCompile(`(?m)^export \* from ("(?:[^"\\]|\\.)*");$`)
	sheetMarked        = regexp.MustCompile(`"` + regexp.QuoteMeta(sheetMark) + `([^"]*)"`)
	packageSheetMarked = regexp.MustCompile(`"` + regexp.QuoteMeta(packageSheetMark) + `([^"]*)"`)
	loadMarked         = regexp.MustCompile(`"` + regexp.QuoteMeta(loadMark) + `([^"]*)"`)
)

// metaInputs is what split reads of an esbuild metafile: what each input
// imports, in the order of its source.
type metaInputs struct {
	Inputs map[string]struct {
		Imports []struct {
			Path     string `json:"path"`
			Kind     string `json:"kind"`
			External bool   `json:"external"`
			// Original is the specifier as the module writes it.
			Original string `json:"original"`
		} `json:"imports"`
	} `json:"inputs"`
}

// appModule reports whether key, an input of the metafile, is one of the
// app's modules, which split places in chunks; the rest are style sheets,
// assets and CSS modules, bundled into each chunk that imports them.
func appModule(key string) bool {
	return strings.HasPrefix(key, "src/") && module(key)
}

// imports is what the app module key imports of the app's modules: of kind
// "import-statement" for static imports, "dynamic-import" for import().
func (m *metaInputs) imports(key, kind string) []string {
	var found []string
	for _, imp := range m.Inputs[key].Imports {
		if imp.Kind == kind && !imp.External && appModule(imp.Path) && !slices.Contains(found, imp.Path) {
			found = append(found, imp.Path)
		}
	}
	return found
}

// order is the order in which the browser runs the modules root reaches
// through static imports, when it imports root and has run none of them:
// each module after those it imports, in the order it imports them. It
// leaves out, and does not enter, the modules in skip.
func (m *metaInputs) order(root string, skip map[string]bool) []string {
	var order []string
	seen := map[string]bool{}
	var visit func(string)
	visit = func(key string) {
		if seen[key] || skip[key] {
			return
		}
		seen[key] = true
		for _, dep := range m.imports(key, "import-statement") {
			visit(dep)
		}
		order = append(order, key)
	}
	visit(root)
	return order
}

// isPackage reports whether path, of an external import in the metafile,
// names a package, for the import map: not a URL, nor a file of the app's
// that bundle marks.
func isPackage(path string) bool {
	return !strings.HasPrefix(path, ".") && !strings.HasPrefix(path, "/") && !strings.Contains(path, ":")
}

// starTarget is the app's module that key's `export * from specifier` names,
// if it is one.
func (m *metaInputs) starTarget(key, specifier string) (string, bool) {
	for _, imp := range m.Inputs[key].Imports {
		if imp.Original == specifier && imp.Kind == "import-statement" && !imp.External && appModule(imp.Path) {
			return imp.Path, true
		}
	}
	return "", false
}

// chunk is a file of the split build.
type chunk struct {
	// stem is the file's name, relative to the output, before its hash is
	// added: the built name of its last module, or of the entry.
	stem string
	// modules are the app's modules it holds, in the order they run. The
	// first chunk, the page's, holds the entry's and lists only the entry.
	modules []string
	// before are the chunks it imports first, in this order, so that their
	// modules run before its own, as they would unbundled.
	before []int
	// ahead holds, for each chunk of before, the packages it imports just
	// before that chunk: those that run, unbundled, before that chunk's
	// modules and after the modules of the chunks before it. A package its
	// own modules import would otherwise run only after all of before.
	ahead [][]string
	// exports are the modules whose exports it gives to other chunks, by
	// mangled names.
	exports []string
	// namespaces are the modules other chunks import(), whose namespaces it
	// exports.
	namespaces []string
	// reexport, for a chunk that only starts a lazy module, is the chunk
	// whose namespace of that module it exports.
	reexport int
	// sheets are the app's style sheets it loads before its modules run,
	// relative to the app, or after packageSheet, a package's.
	sheets []string
}

// splitPlan is how split divides the app's modules into chunks.
type splitPlan struct {
	chunks []chunk
	// chunkOf is the chunk that holds each module.
	chunkOf map[string]int
	// pageChunks is how many of the first chunks are the page's: the first,
	// and the one with the modules the entry imports, if the entry awaits at
	// the top.
	pageChunks int
	// started is, for each lazy module an import() starts, the chunk the
	// import() loads: the one that holds the module, or one that only
	// starts it.
	started map[string]int
	// loads lists, for each lazy module an import() starts, the chunks
	// whose modules it runs, in order.
	loads map[string][]int
	// ids name the modules in mangled names.
	ids map[string]string
}

// plan divides the modules into chunks for the page whose one entry is
// entry, both relative to the app. It reports false when the page needs only
// its one chunk: nothing is reached only through import(), or such modules
// import each other in a circle, which chunks that keep the order cannot
// hold, or a module of the page other than entry awaits at the top, which a
// chunk that imports the page's modules would wait for. awaits holds the
// modules that await at the top.
//
// The page's chunk has every module the entry reaches through static
// imports: they all run before any import() can, so they stay one file, and
// it runs them as it did before; if the entry awaits at the top, all but the
// entry are a second file, which the entry imports first. Each module only an import() reaches, a lazy
// one, belongs to the import()s whose modules reach it, its users. Lazy
// modules with the same users that run next to each other, in the same order,
// whichever of their users runs, make one chunk: so a chunk's modules all run
// together, in a row, never with another chunk's in between. The chunk of a
// module an import() starts imports, first, the chunks that run before its
// own; one with other users too is started by a chunk of its own that imports
// them all.
func plan(meta *metaInputs, entry string, awaits map[string]bool) (*splitPlan, bool) {
	page := meta.order(entry, nil)
	inPage := map[string]bool{}
	for _, key := range page {
		inPage[key] = true
		if awaits[key] && key != entry {
			return nil, false
		}
	}
	var lazy []string               // what import() starts, in the order found
	orders := map[string][]string{} // by lazy module: what it runs
	scan := slices.Clone(page)
	for len(scan) > 0 {
		key := scan[0]
		scan = scan[1:]
		for _, target := range meta.imports(key, "dynamic-import") {
			if inPage[target] || orders[target] != nil {
				continue
			}
			lazy = append(lazy, target)
			orders[target] = meta.order(target, inPage)
			scan = append(scan, orders[target]...)
		}
	}
	if len(lazy) == 0 {
		return nil, false
	}
	// Where each lazy module runs in each order, and who uses it.
	at := map[string]map[string]int{}
	users := map[string][]string{}
	for _, start := range lazy {
		at[start] = map[string]int{}
		for i, key := range orders[start] {
			at[start][key] = i
			users[key] = append(users[key], start)
		}
	}
	for key := range users {
		for _, dep := range meta.imports(key, "import-statement") {
			if inPage[dep] {
				continue
			}
			// Each user runs dep before key, unless they import each
			// other in a circle.
			if at[users[key][0]][dep] > at[users[key][0]][key] {
				return nil, false
			}
		}
	}
	made := &splitPlan{
		chunks:     []chunk{{stem: builtName(entry), modules: []string{entry}, reexport: -1}},
		chunkOf:    map[string]int{},
		pageChunks: 1,
		started:    map[string]int{},
		loads:      map[string][]int{},
		ids:        map[string]string{},
	}
	for _, key := range page {
		made.chunkOf[key] = 0
	}
	if awaits[entry] && len(page) > 1 {
		// The entry awaits at the top, perhaps an import() of a chunk that
		// imports the page's modules: those are in a chunk of their own,
		// which runs whole before the entry does, so that such a chunk does
		// not wait for the entry, nor the entry for it.
		lib := page[:len(page)-1]
		made.chunks = append(made.chunks, chunk{stem: builtName(lib[len(lib)-1]), modules: lib, reexport: -1})
		for _, key := range lib {
			made.chunkOf[key] = 1
		}
		made.chunks[0].before = []int{1}
		made.chunks[0].ahead = made.ahead(meta, entry, nil, made.chunks[0].before)
		made.pageChunks = 2
	}
	pageChunks := made.pageChunks
	// Runs of modules with the same users, in the order of their first
	// user's, cut where any user runs another module between two of them.
	groups := map[string][]string{}
	for key, us := range users {
		groups[strings.Join(us, "\x00")] = append(groups[strings.Join(us, "\x00")], key)
	}
	for _, sig := range slices.Sorted(maps.Keys(groups)) {
		keys := groups[sig]
		us := users[keys[0]]
		slices.SortFunc(keys, func(a, b string) int { return at[us[0]][a] - at[us[0]][b] })
		run := []string{keys[0]}
		flush := func() {
			made.chunks = append(made.chunks, chunk{stem: builtName(run[len(run)-1]), modules: run, reexport: -1})
			for _, key := range run {
				made.chunkOf[key] = len(made.chunks) - 1
			}
		}
		for i := 1; i < len(keys); i++ {
			next := true
			for _, u := range us {
				next = next && at[u][keys[i]] == at[u][keys[i-1]]+1
			}
			if !next {
				flush()
				run = nil
			}
			run = append(run, keys[i])
		}
		flush()
	}
	sortChunks(made, pageChunks)
	for _, start := range lazy {
		var runs []int
		for _, key := range orders[start] {
			if c := made.chunkOf[key]; !slices.Contains(runs, c) {
				runs = append(runs, c)
			}
		}
		made.loads[start] = runs
		own := runs[len(runs)-1] // holds start, which runs last
		made.chunks[own].namespaces = append(made.chunks[own].namespaces, start)
		if us := users[start]; len(us) == 1 && us[0] == start {
			made.chunks[own].before = runs[:len(runs)-1]
			made.chunks[own].ahead = made.ahead(meta, start, inPage, made.chunks[own].before)
			made.started[start] = own
			continue
		}
		made.chunks = append(made.chunks, chunk{stem: udone + "/" + builtName(start), before: runs, ahead: made.ahead(meta, start, inPage, runs), reexport: own})
		made.started[start] = len(made.chunks) - 1
	}
	// What other chunks need of each chunk.
	exported := map[string]bool{}
	for _, key := range slices.Sorted(maps.Keys(made.chunkOf)) {
		c := made.chunkOf[key]
		for _, dep := range meta.imports(key, "import-statement") {
			if made.chunkOf[dep] != c {
				exported[dep] = true
			}
		}
		for _, target := range meta.imports(key, "dynamic-import") {
			owner := made.chunkOf[target]
			if inPage[target] && !made.bundles(c, owner) && !slices.Contains(made.chunks[owner].namespaces, target) {
				made.chunks[owner].namespaces = append(made.chunks[owner].namespaces, target)
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(exported)) {
		c := made.chunkOf[key]
		made.chunks[c].exports = append(made.chunks[c].exports, key)
	}
	ids := slices.Sorted(maps.Keys(made.chunkOf))
	for i, key := range ids {
		made.ids[key] = strconv.FormatInt(int64(i), 36)
	}
	return made, true
}

// sortChunks orders the chunks after the first n, the page's, by their
// first module, so that the plan does not depend on the order of Go's maps.
func sortChunks(made *splitPlan, n int) {
	rest := made.chunks[n:]
	slices.SortFunc(rest, func(a, b chunk) int { return strings.Compare(a.modules[0], b.modules[0]) })
	for i, c := range rest {
		for _, key := range c.modules {
			made.chunkOf[key] = n + i
		}
	}
}

// ahead is, for each chunk of before, the packages that root, which runs the
// chunks of before in that order, runs before that chunk's first module and
// after the modules of the chunks before it: see chunk.ahead. It does not
// enter the modules in skip, which have run.
func (p *splitPlan) ahead(meta *metaInputs, root string, skip map[string]bool, before []int) [][]string {
	ahead := make([][]string, len(before))
	var pending []string
	seen := map[string]bool{}
	var visit func(string)
	visit = func(key string) {
		if seen[key] || skip[key] {
			return
		}
		seen[key] = true
		for _, imp := range meta.Inputs[key].Imports {
			switch {
			case imp.Kind != "import-statement":
			case imp.External && isPackage(imp.Path):
				if !seen[imp.Path] {
					seen[imp.Path] = true
					pending = append(pending, imp.Path)
				}
			case !imp.External && appModule(imp.Path):
				visit(imp.Path)
			}
		}
		// key runs now, after the packages pending.
		if i := slices.Index(before, p.chunkOf[key]); i >= 0 {
			ahead[i] = append(ahead[i], pending...)
		}
		pending = nil
	}
	visit(root)
	return ahead
}

// page reports whether chunk k is one of the page's.
func (p *splitPlan) page(k int) bool {
	return k < p.pageChunks
}

// bundles reports whether an import() in chunk k of a module of chunk owner
// stays in k, as esbuild bundles it: in one of the page's chunks, which have
// run whole before any import() returns, of a module of the same chunk.
func (p *splitPlan) bundles(k, owner int) bool {
	return k == owner && p.page(k)
}

// exportNames reads, for each module, the names it exports itself and the
// specifiers it exports everything of, by building them alone.
func exportNames(ctx context.Context, c compiler, env viteenv.Env, appDir, outDir string, keys []string) (map[string][]string, map[string][]string, error) {
	names, stars := map[string][]string{}, map[string][]string{}
	if len(keys) == 0 {
		return names, stars, nil
	}
	scratch := &bundled{imports: map[string]bool{}}
	result := api.Build(api.BuildOptions{
		EntryPoints:   keys,
		AbsWorkingDir: appDir,
		Outdir:        outDir, Outbase: appDir,
		Write: false, Metafile: true,
		Platform: api.PlatformBrowser, Format: api.FormatESModule, Charset: api.CharsetUTF8,
		LogLevel:    api.LogLevelSilent,
		TsconfigRaw: compat.Tsconfig(appDir),
		Plugins:     []api.Plugin{appModules(ctx, c, env, appDir, nil, scratch, nil)},
	})
	if len(result.Errors) > 0 {
		return nil, nil, bundleError(appDir, result.Errors[0])
	}
	var meta struct {
		Outputs map[string]struct {
			EntryPoint string   `json:"entryPoint"`
			Exports    []string `json:"exports"`
		} `json:"outputs"`
	}
	if err := json.Unmarshal([]byte(result.Metafile), &meta); err != nil {
		return nil, nil, err
	}
	code := map[string]string{}
	for _, file := range result.OutputFiles {
		code[filepath.Clean(file.Path)] = string(file.Contents)
	}
	for out, o := range meta.Outputs {
		names[o.EntryPoint] = slices.Sorted(slices.Values(o.Exports))
		for _, m := range starExport.FindAllStringSubmatch(code[filepath.Join(appDir, filepath.FromSlash(out))], -1) {
			var specifier string
			if err := json.Unmarshal([]byte(m[1]), &specifier); err != nil {
				return nil, nil, err
			}
			stars[o.EntryPoint] = append(stars[o.EntryPoint], specifier)
		}
	}
	for _, key := range keys {
		if _, ok := names[key]; !ok {
			return nil, nil, fmt.Errorf("%s: could not read what it exports", key)
		}
	}
	return names, stars, nil
}

// mangled is the name chunks give to the name at index i of what the module
// with id exports.
func mangled(id string, i int) string {
	return "$" + id + "_" + strconv.Itoa(i)
}

// splitter resolves, in the build of the chunks, what each chunk holds and
// what it imports from others.
type splitter struct {
	mu       sync.Mutex
	packages map[int][]string // what each chunk imports through the import map, but for other chunks
	plan     *splitPlan
	names    map[string][]string // what each exported module exports itself
	stars    map[string][]string // what each exported module exports all of
}

// entryCode is the module chunk k is built from: it imports the chunks that
// run first, loads its style sheets, runs its modules in their order, and
// exports what other chunks need of them.
func (s *splitter) entryCode(k int) string {
	c := s.plan.chunks[k]
	var b strings.Builder
	quote := func(v string) string {
		quoted, _ := json.Marshal(v) // not actionable: a string always marshals
		return string(quoted)
	}
	for i, before := range c.before {
		for _, specifier := range c.ahead[i] {
			b.WriteString("import " + quote(specifier) + ";\n")
		}
		b.WriteString("import " + quote(s.specifier(before)) + ";\n")
	}
	if c.reexport >= 0 {
		for _, start := range s.plan.chunks[c.reexport].namespaces {
			if s.plan.started[start] == k {
				id := "$" + s.plan.ids[start]
				b.WriteString("export { " + id + " } from " + quote(s.specifier(c.reexport)) + ";\n")
			}
		}
		return b.String()
	}
	if len(c.sheets) > 0 {
		b.WriteString("import " + quote(sheetsMark+strconv.Itoa(k)) + ";\n")
	}
	for _, key := range c.modules {
		b.WriteString("import " + quote("./"+key) + ";\n")
	}
	for _, key := range c.exports {
		var names []string
		for i, name := range s.names[key] {
			names = append(names, quote(name)+" as "+mangled(s.plan.ids[key], i))
		}
		b.WriteString("export { " + strings.Join(names, ", ") + " } from " + quote("./"+key) + ";\n")
	}
	for _, key := range c.namespaces {
		b.WriteString("export * as $" + s.plan.ids[key] + " from " + quote("./"+key) + ";\n")
	}
	return b.String()
}

// refCode is what a chunk imports in place of key, a module of another chunk:
// its exports, from that chunk.
func (s *splitter) refCode(key string) string {
	var names []string
	for i, name := range s.names[key] {
		quoted, _ := json.Marshal(name) // not actionable: a string always marshals
		names = append(names, mangled(s.plan.ids[key], i)+" as "+string(quoted))
	}
	from, _ := json.Marshal(s.specifier(s.plan.chunkOf[key])) // not actionable: a string always marshals
	code := "export { " + strings.Join(names, ", ") + " } from " + string(from) + ";\n"
	for _, star := range s.stars[key] {
		quoted, _ := json.Marshal(star) // not actionable: a string always marshals
		code += "export * from " + string(quoted) + ";\n"
	}
	return code
}

// sheetURLs is the style sheets, the app's relative to the app or, after
// packageSheet, a package's by its specifier, as the strings of a JS array
// that the chunk's code gives sheetLink: each the URL of an app's sheet, or a
// mark that split replaces with the URL and the integrity of a package's.
func sheetURLs(sheets []string) []string {
	var urls []string
	for _, sheet := range sheets {
		mark := sheetMark + sheet
		if specifier, ok := strings.CutPrefix(sheet, packageSheet); ok {
			mark = packageSheetMark + specifier
		}
		quoted, _ := json.Marshal(mark) // not actionable: a string always marshals
		urls = append(urls, string(quoted))
	}
	return urls
}

// sheetLink is a function that links the style sheet s, a URL relative to
// the chunk or a URL and the integrity it must have, unless the page links it
// already, and returns the link. The link notes in data-udone whether it
// loaded or failed, so that a chunk that finds it later can tell.
const sheetLink = `(s)=>{const[u,integrity]=typeof s=="string"?[s,""]:s;const href=new URL(u,import.meta.url).href;` +
	`let l=[...document.querySelectorAll('link[rel="stylesheet"]')].find(l=>l.href===href);if(l)return l;` +
	`l=document.createElement("link");l.rel="stylesheet";if(integrity){l.integrity=integrity;l.crossOrigin="anonymous"}l.href=href;` +
	`l.addEventListener("load",()=>{l.dataset.udone="load"});l.addEventListener("error",()=>{l.dataset.udone="error"});` +
	`document.head.append(l);return l}`

// sheetsCode links the style sheets of a chunk, in order, each unless the page
// has it already, and waits for them, so that the chunk's modules run once
// the page is styled for them, as the page's own do. A sheet that fails to
// load fails the chunk, so that the import() rejects rather than waits.
func sheetsCode(sheets []string) string {
	if len(sheets) == 0 {
		return ""
	}
	return `const link = ` + sheetLink + `;
await Promise.all([` + strings.Join(sheetURLs(sheets), ",") + `].map((s) => {
  const l = link(s);
  if (l.sheet || l.dataset.udone === "load") return undefined;
  const failed = () => new Error("udone: could not load the style sheet " + l.href);
  if (l.dataset.udone === "error") return Promise.reject(failed());
  return new Promise((done, fail) => {
    l.addEventListener("load", done);
    l.addEventListener("error", () => fail(failed()));
  });
}));
`
}

// importerChunk is the chunk whose build args comes from.
func (s *splitter) importerChunk(appDir string, args api.OnResolveArgs) int {
	switch args.Namespace {
	case chunkEntryNamespace, sheetsNamespace:
		k, _ := strconv.Atoi(args.Importer)
		return k
	case refNamespace:
		k, _ := strconv.Atoi(strings.SplitN(args.Importer, ":", 2)[0])
		return k
	}
	rel, err := filepath.Rel(appDir, args.Importer)
	if err != nil {
		return 0
	}
	return s.plan.chunkOf[filepath.ToSlash(rel)]
}

// notePackage notes the package an import of the chunk being built names.
func (s *splitter) notePackage(appDir string, args api.OnResolveArgs) {
	k := s.importerChunk(appDir, args)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.packages == nil {
		s.packages = map[int][]string{}
	}
	if !slices.Contains(s.packages[k], args.Path) {
		s.packages[k] = append(s.packages[k], args.Path)
	}
}

// loadCall is what an import() of the lazy module key becomes: it starts
// loading, at once, what lazyLoad lists, which the browser would find only
// one chunk, or one package file, after another, then imports the module.
func (s *splitter) loadCall(key string) string {
	quote := func(v string) string {
		quoted, _ := json.Marshal(v) // not actionable: a string always marshals
		return string(quoted)
	}
	return `(` + loadHelper + `(` + quote(loadMark+key) + `),import(` + quote(s.specifier(s.plan.started[key])) + `)).then(m=>m.$` + s.plan.ids[key] + `)`
}

// lazyLoad is what an import() of a lazy module starts loading at once.
type lazyLoad struct {
	// sheets are the style sheets of the chunks it runs, in order: the
	// app's relative to the app, or, after packageSheet, a package's by its
	// specifier.
	sheets []string
	// modules are the specifiers of those chunks, but the one it imports,
	// and of the packages they import.
	modules []string
}

// toLoad is what an import() of the lazy module key starts loading at once.
func (s *splitter) toLoad(key string) lazyLoad {
	var load lazyLoad
	for _, k := range s.plan.loads[key] {
		load.sheets = append(load.sheets, s.plan.chunks[k].sheets...)
		if k != s.plan.started[key] {
			load.modules = append(load.modules, s.specifier(k))
		}
		for _, specifier := range slices.Sorted(slices.Values(s.packages[k])) {
			if !slices.Contains(load.modules, specifier) {
				load.modules = append(load.modules, specifier)
			}
		}
	}
	return load
}

// loadArgs are the arguments of loadHelper for load, in a chunk written into
// dir, relative to the output. files are, by their names in packages, the
// package files the import() reaches that the page has not loaded, below dir:
// declared with their hashes, as the page declares its own. A specifier that
// names one of them, or one the page declares, is left out.
func loadArgs(load lazyLoad, sheets map[string]string, packages *importmap.Map, prefix, dir string, files []string) (string, error) {
	quote := func(v string) string {
		quoted, _ := json.Marshal(v) // not actionable: a string always marshals
		return string(quoted)
	}
	var urls, modules, preloads []string
	for _, sheet := range load.sheets {
		url, err := sheetURL(sheets, packages, prefix, dir, sheet)
		if err != nil {
			return "", err
		}
		urls = append(urls, url)
	}
	for _, specifier := range load.modules {
		if file, ok := packages.Imports[specifier]; ok && (slices.Contains(files, file) || slices.Contains(packages.Preload, file)) {
			continue
		}
		modules = append(modules, quote(specifier))
	}
	for _, file := range files {
		preloads = append(preloads, `[`+quote(relativeURL(dir, prefix+file))+`,`+quote(packages.Integrity[file])+`]`)
	}
	return `[` + strings.Join(urls, ",") + `],[` + strings.Join(modules, ",") + `],[` + strings.Join(preloads, ",") + `]`, nil
}

// sheetURL is what a chunk written into dir, relative to the output, gives
// sheetLink for the style sheet sheet: the URL of the file written for an
// app's, relative to the app, in sheets; or, after packageSheet, the URL of a
// package's, by its specifier in packages, below prefix, and its integrity.
func sheetURL(sheets map[string]string, packages *importmap.Map, prefix, dir, sheet string) (string, error) {
	if specifier, ok := strings.CutPrefix(sheet, packageSheet); ok {
		file, integrity, ok := packages.Style(specifier)
		if !ok {
			return "", fmt.Errorf("%s is no style sheet of js.importmap.json; run udone tidy", specifier)
		}
		link, _ := json.Marshal([]string{relativeURL(dir, prefix+file), integrity}) // not actionable: strings always marshal
		return string(link), nil
	}
	built, ok := sheets[sheet]
	if !ok {
		return "", fmt.Errorf("%s: no file was written for this style sheet", sheet)
	}
	quoted, _ := json.Marshal(relativeURL(dir, built)) // not actionable: a string always marshals
	return string(quoted), nil
}

// loadHelper names, in a chunk, the function that loadCall calls; loadCode
// defines it.
const loadHelper = "__udoneLoad"

// loadCode links each style sheet of sheets the page does not have, in
// order, as sheetLink does, and declares up front each module of modules, by
// specifier, and each of files, by URL and hash.
const loadCode = `const ` + loadHelper + `=(sheets,modules,files)=>{const link=` + sheetLink + `;` +
	`for(const s of sheets)link(s);` +
	`const preload=(href,integrity)=>{const l=document.createElement("link");l.rel="modulepreload";l.href=href;if(integrity)l.integrity=integrity;document.head.append(l)};` +
	`if(typeof import.meta.resolve=="function")for(const m of modules)preload(import.meta.resolve(m));` +
	`for(const[u,integrity]of files)preload(new URL(u,import.meta.url).href,integrity)};`

// resolve resolves an import of the app's module rel, at file: into the
// chunk being built if it holds it, else from the chunk that does.
func (s *splitter) resolve(appDir, rel, file string, args api.OnResolveArgs) api.OnResolveResult {
	k := s.importerChunk(appDir, args)
	owner, ok := s.plan.chunkOf[rel]
	if args.Kind == api.ResolveJSDynamicImport {
		if ok && s.plan.bundles(k, owner) {
			return api.OnResolveResult{Path: file}
		}
		return api.OnResolveResult{Path: lazyMark + rel, External: true}
	}
	if !ok || owner == k {
		return api.OnResolveResult{Path: file}
	}
	return api.OnResolveResult{Path: strconv.Itoa(k) + ":" + rel, Namespace: refNamespace}
}

// splitStyles is the style sheets the modules of the page's chunks import,
// which the page links, and, for each other chunk of made, those its own
// modules import but for those, which it loads: each in the order the modules
// import them, as bundleStyles gives them.
func splitStyles(meta *metaInputs, made *splitPlan, entry string) (page []string, chunks [][]string) {
	chunks = make([][]string, len(made.chunks))
	collect := func(roots []string, follow func(key string) bool, skip []string) []string {
		var sheets []string
		seen := map[string]bool{}
		var visit func(string)
		visit = func(key string) {
			if seen[key] {
				return
			}
			seen[key] = true
			for _, prefix := range []string{styleNamespace + ":", cssModuleNamespace + ":"} {
				if sheet, ok := strings.CutPrefix(key, prefix); ok {
					if !slices.Contains(skip, sheet) && !slices.Contains(sheets, sheet) {
						sheets = append(sheets, sheet)
					}
					return
				}
			}
			if appModule(key) && !follow(key) {
				return
			}
			for _, imp := range meta.Inputs[key].Imports {
				visit(imp.Path)
			}
		}
		for _, key := range roots {
			visit(key)
		}
		return sheets
	}
	page = collect([]string{entry}, func(key string) bool { return made.page(made.chunkOf[key]) }, nil)
	for k, c := range made.chunks {
		if !made.page(k) {
			chunks[k] = collect(c.modules, func(key string) bool { return made.chunkOf[key] == k }, page)
		}
	}
	return page, chunks
}

// split builds the page as chunks, by plan: see plan. Each chunk is named by
// its content, as the other files bundle writes, and the chunks import each
// other through the import map, by made.mapped. name names them once they
// are whole.
func split(ctx context.Context, c compiler, env viteenv.Env, appDir, outDir, entry string, meta *metaInputs, made *bundled) (bool, error) {
	p, ok := plan(meta, entry, made.awaits)
	if !ok {
		return false, nil
	}
	var exported []string
	for _, ch := range p.chunks {
		exported = append(exported, ch.exports...)
	}
	names, stars, err := exportNames(ctx, c, env, appDir, outDir, exported)
	if err != nil {
		return false, err
	}
	// A chunk that imports a module of another re-exports, as refCode
	// writes, what it exports all of from the modules it names: those must
	// give their exports to other chunks too, and so on.
	for next := exported; len(next) > 0; {
		var found []string
		for _, key := range next {
			for _, star := range stars[key] {
				if target, ok := meta.starTarget(key, star); ok && !slices.Contains(found, target) {
					if _, named := names[target]; !named {
						found = append(found, target)
					}
				}
			}
		}
		slices.Sort(found)
		moreNames, moreStars, err := exportNames(ctx, c, env, appDir, outDir, found)
		if err != nil {
			return false, err
		}
		maps.Copy(names, moreNames)
		maps.Copy(stars, moreStars)
		for _, key := range found {
			k := p.chunkOf[key]
			p.chunks[k].exports = append(p.chunks[k].exports, key)
		}
		next = found
	}
	pageSheets, sheets := splitStyles(meta, p, entry)
	for k := range p.chunks {
		p.chunks[k].sheets = sheets[k]
	}
	s := &splitter{plan: p, names: names, stars: stars}
	points := make([]api.EntryPoint, len(p.chunks))
	for k, ch := range p.chunks {
		points[k] = api.EntryPoint{InputPath: chunkEntryNamespace + ":" + strconv.Itoa(k), OutputPath: strings.TrimSuffix(ch.stem, ".js")}
	}
	scratch := &bundled{imports: map[string]bool{}}
	result := api.Build(api.BuildOptions{
		EntryPointsAdvanced: points,
		AbsWorkingDir:       appDir,
		Outdir:              outDir,
		Bundle:              true, Write: false,
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		Charset:          api.CharsetUTF8,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true,
		LegalComments: api.LegalCommentsNone,
		LogLevel:      api.LogLevelSilent,
		TsconfigRaw:   compat.Tsconfig(appDir),
		Plugins:       []api.Plugin{appModules(ctx, c, env, appDir, nil, scratch, s)},
	})
	if len(result.Errors) > 0 {
		return false, bundleError(appDir, result.Errors[0])
	}
	if len(result.OutputFiles) != len(p.chunks) {
		return false, fmt.Errorf("bundling the app in %d chunks made %d files", len(p.chunks), len(result.OutputFiles))
	}
	codes := make([]string, len(p.chunks))
	for k, ch := range p.chunks {
		want := filepath.Join(outDir, filepath.FromSlash(ch.stem))
		for _, file := range result.OutputFiles {
			if filepath.Clean(file.Path) == want {
				codes[k] = string(file.Contents)
			}
		}
		code := dynamicStyleImport.ReplaceAllString(codes[k], "Promise.resolve({})")
		loads := false
		code = lazyImport.ReplaceAllStringFunc(code, func(found string) string {
			key := lazyImport.FindStringSubmatch(found)[1]
			if _, ok := p.started[key]; ok {
				loads = true
				made.loads[key] = s.toLoad(key)
				return s.loadCall(key)
			}
			// A module of the page's chunks, which the page has loaded.
			return `import("` + s.specifier(p.chunkOf[key]) + `").then(m=>m.$` + p.ids[key] + `)`
		})
		if loads {
			code = loadCode + code
		}
		codes[k] = relativePaths(code, path.Dir(ch.stem))
	}
	for k, ch := range p.chunks {
		made.unnamed = append(made.unnamed, unnamedChunk{stem: ch.stem, specifier: s.specifier(k), code: codes[k], page: p.page(k)})
	}
	made.unnamed[0].entry = entry
	made.styles = pageSheets
	return true, nil
}

// unnamedChunk is a chunk split made, which name names.
type unnamedChunk struct {
	// stem is its name, relative to the output, before its hash is added.
	stem string
	// specifier is what other chunks import it by.
	specifier string
	code      string
	// page is whether it is one of the page's chunks.
	page bool
	// entry is, for the page's first chunk, the entry it is written for,
	// relative to the app.
	entry string
}

// name gives the chunks split made their names, by their content, once that
// is whole: the URLs of the app's style sheets they load, in sheets, the
// files written for them by their names relative to the app; those of the
// packages' style sheets, by the specifiers in packages, below prefix, with
// their hashes; and those of the package files below prefix, by their names
// in packages, with their hashes, that each import() of a lazy module
// declares, the record's Lazy for it.
func (b *bundled) name(sheets map[string]string, packages *importmap.Map, prefix string) error {
	for k, ch := range b.unnamed {
		dir := path.Dir(ch.stem)
		var err error
		code := sheetMarked.ReplaceAllStringFunc(ch.code, func(found string) string {
			url, e := sheetURL(sheets, packages, prefix, dir, sheetMarked.FindStringSubmatch(found)[1])
			err = cmp.Or(err, e)
			return url
		})
		code = packageSheetMarked.ReplaceAllStringFunc(code, func(found string) string {
			url, e := sheetURL(sheets, packages, prefix, dir, packageSheet+packageSheetMarked.FindStringSubmatch(found)[1])
			err = cmp.Or(err, e)
			return url
		})
		code = loadMarked.ReplaceAllStringFunc(code, func(found string) string {
			key := loadMarked.FindStringSubmatch(found)[1]
			args, e := loadArgs(b.loads[key], sheets, packages, prefix, dir, packages.Lazy[key])
			err = cmp.Or(err, e)
			return args
		})
		if err != nil {
			return err
		}
		file := contentName(ch.stem, code)
		b.files[file] = code
		b.mapped[ch.specifier] = file
		switch {
		case k == 0:
			b.script, b.entries[ch.entry] = file, file
		case ch.page:
			b.preload = append(b.preload, file)
		}
	}
	b.unnamed = nil
	return nil
}

// specifier is what other chunks import chunk k by.
func (s *splitter) specifier(k int) string {
	return chunkSpecifier + s.plan.chunks[k].stem
}

// setup resolves and loads, in the build of the chunks, the modules split
// makes: each chunk's entry, its sheets module, and the modules that stand
// for those of other chunks; and leaves the chunks' URLs for split to write.
func (s *splitter) setup(b api.PluginBuild, appDir string) {
	b.OnResolve(api.OnResolveOptions{Filter: `^` + regexp.QuoteMeta(chunkEntryNamespace+":")}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
		return api.OnResolveResult{Path: strings.TrimPrefix(args.Path, chunkEntryNamespace+":"), Namespace: chunkEntryNamespace}, nil
	})
	b.OnResolve(api.OnResolveOptions{Filter: `^` + regexp.QuoteMeta(sheetsMark)}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
		return api.OnResolveResult{Path: strings.TrimPrefix(args.Path, sheetsMark), Namespace: sheetsNamespace}, nil
	})
	b.OnResolve(api.OnResolveOptions{Filter: `^` + regexp.QuoteMeta(chunkSpecifier)}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
		return api.OnResolveResult{Path: args.Path, External: true}, nil
	})
	b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: chunkEntryNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
		k, err := strconv.Atoi(args.Path)
		if err != nil {
			return api.OnLoadResult{}, err
		}
		code := s.entryCode(k)
		return api.OnLoadResult{Contents: &code, ResolveDir: appDir, Loader: api.LoaderJS}, nil
	})
	b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: sheetsNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
		k, err := strconv.Atoi(args.Path)
		if err != nil {
			return api.OnLoadResult{}, err
		}
		code := sheetsCode(s.plan.chunks[k].sheets)
		return api.OnLoadResult{Contents: &code, ResolveDir: appDir, Loader: api.LoaderJS}, nil
	})
	b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: refNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
		_, key, _ := strings.Cut(args.Path, ":")
		code := s.refCode(key)
		return api.OnLoadResult{Contents: &code, ResolveDir: filepath.Join(appDir, filepath.FromSlash(path.Dir(key))), Loader: api.LoaderJS}, nil
	})
}
