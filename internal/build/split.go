package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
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
	// chunkMark starts the URL of another chunk, by its index, which split
	// replaces with the chunk's file once every chunk is named.
	chunkMark = "udone-chunk:"
	// lazyMark starts an import() of a module of another chunk, which split
	// replaces with an import() of the chunk that has it.
	lazyMark = "udone-lazy:"
	// packageSheetMark starts a package's style sheet that a lazy chunk
	// loads through the import map.
	packageSheetMark = "udone-package-sheet:"
	// sheetsMark starts the import of a lazy chunk's sheets module, by the
	// chunk's index.
	sheetsMark = "udone-sheets:"
)

var (
	chunkURL   = regexp.MustCompile(`"` + regexp.QuoteMeta(chunkMark) + `(\d+)"`)
	lazyImport = regexp.MustCompile(`import\("` + regexp.QuoteMeta(lazyMark) + `([^"]*)"\)`)
	starExport = regexp.MustCompile(`(?m)^export \* from ("(?:[^"\\]|\\.)*");$`)
)

// metaInputs is what split reads of an esbuild metafile: what each input
// imports, in the order of its source.
type metaInputs struct {
	Inputs map[string]struct {
		Imports []struct {
			Path     string `json:"path"`
			Kind     string `json:"kind"`
			External bool   `json:"external"`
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
	// started is, for each module an import() reaches, the chunk that
	// import() loads: the page's, or the one that runs the module's.
	started map[string]int
	// ids name the modules in mangled names.
	ids map[string]string
}

// plan divides the modules into chunks for the page whose one entry is
// entry, both relative to the app. It reports false when the page needs only
// its one chunk: nothing is reached only through import(), or such modules
// import each other in a circle, which chunks that keep the order cannot
// hold.
//
// The page's chunk has every module the entry reaches through static
// imports: they all run before any import() can, so they stay one file, and
// it runs them as it did before. Each module only an import() reaches, a lazy
// one, belongs to the import()s whose modules reach it, its users. Lazy
// modules with the same users that run next to each other, in the same order,
// whichever of their users runs, make one chunk: so a chunk's modules all run
// together, in a row, never with another chunk's in between. The chunk of a
// module an import() starts imports, first, the chunks that run before its
// own; one with other users too is started by a chunk of its own that imports
// them all.
func plan(meta *metaInputs, entry string) (*splitPlan, bool) {
	page := meta.order(entry, nil)
	inPage := map[string]bool{}
	for _, key := range page {
		inPage[key] = true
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
		chunks:  []chunk{{stem: builtName(entry), modules: []string{entry}, reexport: -1}},
		chunkOf: map[string]int{},
		started: map[string]int{},
		ids:     map[string]string{},
	}
	for _, key := range page {
		made.chunkOf[key] = 0
	}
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
	// The chunks the page's chunk would make in a different order otherwise
	// would come out in the order of Go's map; sort them by their first
	// module.
	sortChunks(made)
	for _, start := range lazy {
		var runs []int
		for _, key := range orders[start] {
			if c := made.chunkOf[key]; !slices.Contains(runs, c) {
				runs = append(runs, c)
			}
		}
		own := runs[len(runs)-1] // holds start, which runs last
		made.chunks[own].namespaces = append(made.chunks[own].namespaces, start)
		if us := users[start]; len(us) == 1 && us[0] == start {
			made.chunks[own].before = runs[:len(runs)-1]
			made.started[start] = own
			continue
		}
		made.chunks = append(made.chunks, chunk{stem: udone + "/" + builtName(start), before: runs, reexport: own})
		made.started[start] = len(made.chunks) - 1
	}
	// What other chunks need of each chunk.
	exported := map[string]bool{}
	for key, c := range made.chunkOf {
		if c == 0 {
			continue
		}
		for _, dep := range meta.imports(key, "import-statement") {
			if made.chunkOf[dep] != c {
				exported[dep] = true
			}
		}
		for _, target := range meta.imports(key, "dynamic-import") {
			if inPage[target] && !slices.Contains(made.chunks[0].namespaces, target) {
				made.chunks[0].namespaces = append(made.chunks[0].namespaces, target)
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

// sortChunks orders the chunks after the page's by their first module, so
// that the plan does not depend on the order of Go's maps.
func sortChunks(made *splitPlan) {
	rest := made.chunks[1:]
	slices.SortFunc(rest, func(a, b chunk) int { return strings.Compare(a.modules[0], b.modules[0]) })
	for i, c := range rest {
		for _, key := range c.modules {
			made.chunkOf[key] = i + 1
		}
	}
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
	plan  *splitPlan
	names map[string][]string // what each exported module exports itself
	stars map[string][]string // what each exported module exports all of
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
	for _, before := range c.before {
		b.WriteString("import " + quote(chunkMark+strconv.Itoa(before)) + ";\n")
	}
	if c.reexport >= 0 {
		for _, start := range s.plan.chunks[c.reexport].namespaces {
			if s.plan.started[start] == k {
				id := "$" + s.plan.ids[start]
				b.WriteString("export { " + id + " } from " + quote(chunkMark+strconv.Itoa(c.reexport)) + ";\n")
			}
		}
		return b.String()
	}
	if len(c.sheets) > 0 {
		b.WriteString("import " + quote(sheetsMark+strconv.Itoa(k)) + ";\n")
	}
	for i, key := range c.modules {
		if k == 0 && i == 0 {
			b.WriteString("export * from " + quote("./"+key) + ";\n")
			continue
		}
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
	from, _ := json.Marshal(chunkMark + strconv.Itoa(s.plan.chunkOf[key])) // not actionable: a string always marshals
	code := "export { " + strings.Join(names, ", ") + " } from " + string(from) + ";\n"
	for _, star := range s.stars[key] {
		quoted, _ := json.Marshal(star) // not actionable: a string always marshals
		code += "export * from " + string(quoted) + ";\n"
	}
	return code
}

// sheetsCode loads the style sheets of chunk k, each unless the page has it
// already, and waits for them, so that the chunk's modules run once the page
// is styled for them, as the page's own do.
func sheetsCode(sheets []string) string {
	var urls []string
	var b strings.Builder
	for _, sheet := range sheets {
		if specifier, ok := strings.CutPrefix(sheet, packageSheet); ok {
			quoted, _ := json.Marshal(packageSheetMark + specifier) // not actionable: a string always marshals
			b.WriteString("import " + string(quoted) + ";\n")
			continue
		}
		quoted, _ := json.Marshal(pathMark + sheet) // not actionable: a string always marshals
		urls = append(urls, string(quoted))
	}
	if len(urls) > 0 {
		b.WriteString(`await Promise.all([` + strings.Join(urls, ",") + `].map((u) => {
  const href = new URL(u, import.meta.url).href;
  for (const l of document.querySelectorAll('link[rel="stylesheet"]')) if (l.href === href) return;
  const link = document.createElement("link");
  link.rel = "stylesheet";
  link.href = href;
  document.head.append(link);
  return new Promise((done) => { link.onload = link.onerror = done; });
}));
`)
	}
	return b.String()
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

// resolve resolves an import of the app's module rel, at file: into the
// chunk being built if it holds it, else from the chunk that does.
func (s *splitter) resolve(appDir, rel, file string, args api.OnResolveArgs) api.OnResolveResult {
	k := s.importerChunk(appDir, args)
	owner, ok := s.plan.chunkOf[rel]
	if args.Kind == api.ResolveJSDynamicImport {
		if k == 0 && ok && owner == 0 {
			return api.OnResolveResult{Path: file}
		}
		return api.OnResolveResult{Path: lazyMark + rel, External: true}
	}
	if !ok || owner == k {
		return api.OnResolveResult{Path: file}
	}
	return api.OnResolveResult{Path: strconv.Itoa(k) + ":" + rel, Namespace: refNamespace}
}

// splitStyles is, for each chunk of made, the style sheets its modules
// import, each in the first chunk that does, in the order they import them.
// The page's chunk follows modules through every chunk it holds; the page
// links its sheets, so a lazy chunk leaves those out.
func splitStyles(meta *metaInputs, made *splitPlan) [][]string {
	sheets := make([][]string, len(made.chunks))
	linked := map[string]bool{}
	sheetOf := func(key string) (string, bool) {
		for _, prefix := range []string{styleNamespace + ":", cssModuleNamespace + ":"} {
			if sheet, ok := strings.CutPrefix(key, prefix); ok {
				return sheet, true
			}
		}
		return "", false
	}
	for k, c := range made.chunks {
		seen := map[string]bool{}
		var visit func(string)
		visit = func(key string) {
			if seen[key] {
				return
			}
			seen[key] = true
			if sheet, ok := sheetOf(key); ok {
				if !linked[sheet] && (k == 0 || !slices.Contains(sheets[0], sheet)) && !slices.Contains(sheets[k], sheet) {
					sheets[k] = append(sheets[k], sheet)
				}
				return
			}
			if appModule(key) && made.chunkOf[key] != k {
				return
			}
			for _, imp := range meta.Inputs[key].Imports {
				visit(imp.Path)
			}
		}
		for _, key := range c.modules {
			visit(key)
		}
		if k == 0 {
			for _, sheet := range sheets[0] {
				linked[sheet] = true
			}
		}
	}
	return sheets
}

// split builds the page as chunks, by plan: see plan. Every chunk is named by
// a hash: a chunk that imports none of the chunks that import it, by its
// content, as the other files bundle writes; chunks that import each other,
// by the content of them all.
func split(ctx context.Context, c compiler, env viteenv.Env, appDir, outDir, entry string, meta *metaInputs, made *bundled) (bool, error) {
	p, ok := plan(meta, entry)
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
	sheets := splitStyles(meta, p)
	for k := range p.chunks {
		if k > 0 {
			p.chunks[k].sheets = sheets[k]
		}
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
		code = lazyImport.ReplaceAllStringFunc(code, func(found string) string {
			key := lazyImport.FindStringSubmatch(found)[1]
			target, ok := p.started[key]
			if !ok {
				target = 0 // a module of the page's chunk
			}
			return `import("` + chunkMark + strconv.Itoa(target) + `").then(m=>m.$` + p.ids[key] + `)`
		})
		codes[k] = relativePaths(code, path.Dir(ch.stem))
	}
	files := nameChunks(p.chunks, codes)
	for k, ch := range p.chunks {
		made.files[files[k]] = linkChunks(codes[k], path.Dir(ch.stem), files)
	}
	made.script = files[0]
	made.entries[entry] = files[0]
	made.styles = sheets[0]
	return true, nil
}

// nameChunks names each chunk by a hash, given codes that name the chunks
// they import by chunkMark: see split.
func nameChunks(chunks []chunk, codes []string) []string {
	refs := make([][]int, len(codes))
	for k, code := range codes {
		for _, m := range chunkURL.FindAllStringSubmatch(code, -1) {
			j, _ := strconv.Atoi(m[1])
			if !slices.Contains(refs[k], j) {
				refs[k] = append(refs[k], j)
			}
		}
	}
	files := make([]string, len(codes))
	// Tarjan's algorithm finds the chunks that import each other, each set
	// after the sets it imports, so that their names are known.
	index, low, onStack := make([]int, len(codes)), make([]int, len(codes)), make([]bool, len(codes))
	for k := range index {
		index[k] = -1
	}
	var stack []int
	next := 0
	var connect func(int)
	connect = func(k int) {
		index[k], low[k] = next, next
		next++
		stack = append(stack, k)
		onStack[k] = true
		for _, j := range refs[k] {
			if index[j] < 0 {
				connect(j)
				low[k] = min(low[k], low[j])
			} else if onStack[j] {
				low[k] = min(low[k], index[j])
			}
		}
		if low[k] != index[k] {
			return
		}
		var set []int
		for {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[j] = false
			set = append(set, j)
			if j == k {
				break
			}
		}
		slices.Sort(set)
		if len(set) == 1 && !slices.Contains(refs[k], k) {
			files[k] = contentName(chunks[k].stem, linkChunks(codes[k], path.Dir(chunks[k].stem), files))
			return
		}
		sum := sha256.New()
		for _, j := range set {
			// Names outside the set are known; inside, the marks stay.
			sum.Write([]byte(chunks[j].stem + "\x00" + linkChunks(codes[j], path.Dir(chunks[j].stem), files) + "\x00"))
		}
		hash := hex.EncodeToString(sum.Sum(nil)[:4])
		for _, j := range set {
			ext := path.Ext(chunks[j].stem)
			files[j] = strings.TrimSuffix(chunks[j].stem, ext) + "." + hash + ext
		}
	}
	for k := range codes {
		if index[k] < 0 {
			connect(k)
		}
	}
	return files
}

// linkChunks replaces in code, written in dir, each chunk that files names
// with its URL; those not named yet stay marked.
func linkChunks(code, dir string, files []string) string {
	return chunkURL.ReplaceAllStringFunc(code, func(found string) string {
		k, _ := strconv.Atoi(chunkURL.FindStringSubmatch(found)[1])
		if files[k] == "" {
			return found
		}
		quoted, _ := json.Marshal(relativeURL(dir, files[k])) // not actionable: a string always marshals
		return string(quoted)
	})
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
	b.OnResolve(api.OnResolveOptions{Filter: `^` + regexp.QuoteMeta(chunkMark)}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
		return api.OnResolveResult{Path: args.Path, External: true}, nil
	})
	b.OnResolve(api.OnResolveOptions{Filter: `^` + regexp.QuoteMeta(packageSheetMark)}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
		return api.OnResolveResult{Path: strings.TrimPrefix(args.Path, packageSheetMark), External: true}, nil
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
