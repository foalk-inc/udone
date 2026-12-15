package build

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
)

// A package that declares in its package.json which of its files have side
// effects, with "sideEffects": false or a list of them, says that importing
// any other file runs nothing an app could miss: a bundler drops what the
// app does not use. build does the same for each module of such a package.
// It reads from the modules that import it, the app's and the packages',
// the names they take, and for a name that is a namespace, such as zod's z,
// the members they read of it, and writes the module with only the code
// those need, as esbuild's tree shaking of the files leaves it. The module
// is still where the import map points, and still apart from the app's code
// and from other packages.

// shakeNamespace is esbuild's namespace for the entry of a shaken module and
// the namespaces it exports.
const shakeNamespace = "udone-shake"

// shakeEntry is the path of a shaken module's entry, and namespacePrefix
// starts the path of each namespace it exports, followed by its name.
const (
	shakeEntry      = "entry"
	namespacePrefix = "namespace:"
)

// declaration is what a package's package.json says of its files' side
// effects: all free of them, or all but those matching patterns. A package
// that says nothing has none.
type declaration struct {
	all      bool
	patterns []*regexp.Regexp // matched against name/path, as TreePath gives it
}

// sideEffects holds the declaration of each package, by its name@version
// directory, as packageDir gives it.
type sideEffects map[string]declaration

// readSideEffects reads the declarations of the packages of files from their
// package.json in the unpacked tree in pkgDir. A package without one, or one
// without "sideEffects", declares nothing.
func readSideEffects(pkgDir string, files []string) (sideEffects, error) {
	read := sideEffects{}
	for _, file := range files {
		dir := packageDir(file)
		if _, ok := read[dir]; ok {
			continue
		}
		read[dir] = declaration{}
		manifest, err := importmap.TreePath(dir + "/package.json")
		if err != nil {
			continue // not a package file: nothing to read
		}
		content, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(manifest)))
		if errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		var declared struct {
			SideEffects json.RawMessage `json:"sideEffects"`
		}
		if err := json.Unmarshal(content, &declared); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest, err)
		}
		var all bool
		var list []string
		switch {
		case json.Unmarshal(declared.SideEffects, &all) == nil && !all:
			read[dir] = declaration{all: true}
		case json.Unmarshal(declared.SideEffects, &list) == nil && list != nil:
			d := declaration{}
			root := path.Dir(manifest)
			for _, pattern := range list {
				// As esbuild reads it: a pattern without a slash matches a
				// file's name in any directory.
				if !strings.Contains(pattern, "/") {
					pattern = "**/" + pattern
				}
				d.patterns = append(d.patterns, globRegexp(path.Join(root, pattern)))
			}
			if d.patterns == nil {
				d.all = true // an empty list: no file has any
			}
			read[dir] = d
		}
	}
	return read, nil
}

// globRegexp matches what the glob matches, as esbuild reads sideEffects: *
// in a segment, ** for any number of them, ? for a character. Anything else,
// braces among them, matches itself.
func globRegexp(glob string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(glob); i++ {
		switch c := glob[i]; c {
		case '?':
			b.WriteString(".")
		case '*':
			start := i
			for i+1 < len(glob) && glob[i+1] == '*' {
				i++
			}
			atStart := start == 0 || glob[start-1] == '/'
			atEnd := i+1 == len(glob) || glob[i+1] == '/'
			if i > start && atStart && atEnd {
				b.WriteString("(?:[^/]*(?:/|$))*")
				i++ // the slash after it
			} else {
				b.WriteString("[^/]*")
			}
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

// declared reports whether the package of file declares which of its files
// have side effects.
func (s sideEffects) declared(file string) bool {
	d := s[packageDir(file)]
	return d.all || d.patterns != nil
}

// free reports whether the package of file declares it free of side effects.
func (s sideEffects) free(file string) bool {
	d, ok := s[packageDir(file)]
	if !ok || d.all {
		return d.all
	}
	if d.patterns == nil {
		return false
	}
	tree, err := importmap.TreePath(file)
	if err != nil {
		return false
	}
	return !slices.ContainsFunc(d.patterns, func(re *regexp.Regexp) bool { return re.MatchString(tree) })
}

// uses are what the modules that import a module take from it.
type uses struct {
	// whole is whether one takes its namespace, or more than its imports say,
	// as an import() does.
	whole bool
	// names holds each name taken, with the members read of it, or nil if
	// its value is used.
	names map[string]map[string]bool
	// imported is whether a module imports it at all. One that none does
	// is loaded another way, as a worker by its URL, and keeps everything.
	imported bool
}

// add notes the name as taken: its value, or only the members.
func (u *uses) add(name string, members []string, value bool) {
	if u.names == nil {
		u.names = map[string]map[string]bool{}
	}
	read, seen := u.names[name]
	switch {
	case value || seen && read == nil:
		u.names[name] = nil
	case !seen:
		read = map[string]bool{}
		u.names[name] = read
		fallthrough
	default:
		for _, m := range members {
			read[m] = true
		}
	}
}

// merge adds what other takes.
func (u *uses) merge(other *uses) {
	u.imported = true
	u.whole = u.whole || other.whole
	for _, name := range slices.Sorted(maps.Keys(other.names)) {
		read := other.names[name]
		u.add(name, slices.Sorted(maps.Keys(read)), read == nil)
	}
}

var (
	// esbuild writes, without minifying, each import on a line of its own,
	// its clause across several for a long list of names, and an export *
	// from as written. The module's other exports end it, in one list, which
	// importmap.ExportedNames reads.
	importClause = regexp.MustCompile(`(?m)^import\s*([^"';]*?)\s*from\s*("(?:[^"\\\n]|\\.)*");?$`)
	exportStar   = regexp.MustCompile(`(?m)^export\s*\*\s*from\s*("(?:[^"\\\n]|\\.)*");?$`)
)

// readable is code as esbuild writes it without minifying, with every import
// left as it is: one statement per line, as the patterns above read it, and
// every name of the module its own, for esbuild renames one that would hide
// another of an outer scope.
func readable(code []byte) (string, error) {
	contents := string(code)
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: contents, Loader: api.LoaderJS},
		Bundle:        true,
		Write:         false,
		Format:        api.FormatESModule,
		LegalComments: api.LegalCommentsNone,
		LogLevel:      api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "udone-external", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	return string(result.OutputFiles[0].Contents), nil
}

// probeNamespace is esbuild's namespace for the modules that stand in for
// those importsOf reads the uses of, and probeExternal starts the specifier
// by which each imports what it stands in for.
const (
	probeNamespace = "udone-probe"
	probeExternal  = "udone-probe:"
)

var (
	// In esbuild's output, minified or not: an import with a clause, a list
	// of names re-exported from a module, an export * or export * as from
	// it, and an import().
	writtenImport     = regexp.MustCompile(`import\s*([^"'();]*?)\s*from\s*("(?:[^"\\\n]|\\.)*")`)
	writtenExportFrom = regexp.MustCompile(`export\s*\{([^}]*)\}\s*from\s*("(?:[^"\\\n]|\\.)*")`)
	writtenExportStar = regexp.MustCompile(`export\s*\*[^"';]*?from\s*("(?:[^"\\\n]|\\.)*")`)
	// The URL of a file relative to the module's, as new URL("./w.js",
	// import.meta.url) makes it for a worker.
	urlReference = regexp.MustCompile(`new\s+URL\(\s*("(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*')\s*,\s*import\.meta\.url\s*\)`)
)

// importsOf reads what code, a module, takes from each module it imports, by
// the module, as target names it for each specifier; it ignores a specifier
// target names none for. A name the module only reads members of, as
// z.string of import { z }, is noted with those members.
//
// esbuild reads the code, with each such module replaced by one that
// imports, from a module left external, each name the code imports from it,
// as a name of importsOf's own: esbuild then writes each use of the name as
// that name, which nothing else in the code is called. A module that is used
// as an object, as by import() or export * as, or by an import * as whose
// value the code uses, has that object written, which names a mark of its
// own too; then the code takes the module whole, as it does with export *
// from, or when the stand-in lacks a name the code imports, as an import *
// as whose members the code reads by a name not written after a dot.
func importsOf(code []byte, target func(specifier string) (string, bool)) map[string]*uses {
	text := string(code)
	modules := map[string]map[string]bool{} // the names the code imports, by module
	// The names an import statement names must be exported for the module to
	// link, used or not: esbuild keeps those it does not use.
	linked := map[string]map[string]bool{} // by module
	whole := map[string]bool{}
	note := func(quoted string, names ...string) (string, bool) {
		var specifier string
		if json.Unmarshal([]byte(quoted), &specifier) != nil {
			return "", false
		}
		module, ok := target(specifier)
		if !ok {
			return "", false
		}
		if modules[module] == nil {
			modules[module] = map[string]bool{}
		}
		for _, name := range names {
			modules[module][name] = true
		}
		return module, true
	}
	for _, m := range writtenImport.FindAllStringSubmatch(text, -1) {
		var names, bound []string
		for local, name := range importmap.ClauseBindings(m[1]) {
			if name != importmap.WholeModule {
				names = append(names, name)
				bound = append(bound, name)
				continue
			}
			// The members the code may read of the namespace: a name it
			// reads otherwise makes esbuild warn, and the module whole.
			member := regexp.MustCompile(`(?:^|[^\w$.])` + regexp.QuoteMeta(local) + `\s*\??\.\s*([A-Za-z_$][\w$]*)`)
			for _, read := range member.FindAllStringSubmatch(text, -1) {
				names = append(names, read[1])
			}
		}
		if module, ok := note(m[2], names...); ok {
			if linked[module] == nil {
				linked[module] = map[string]bool{}
			}
			for _, name := range bound {
				linked[module][name] = true
			}
		}
	}
	for _, m := range writtenExportFrom.FindAllStringSubmatch(text, -1) {
		var names []string
		for item := range strings.SplitSeq(m[1], ",") {
			if name, _, _ := strings.Cut(strings.TrimSpace(item), " as "); strings.TrimSpace(name) != "" {
				names = append(names, strings.TrimSpace(name))
			}
		}
		note(m[2], names...)
	}
	for _, m := range writtenExportStar.FindAllStringSubmatch(text, -1) {
		if module, ok := note(m[1]); ok {
			whole[module] = true
		}
	}
	// A module loaded by its URL, as a worker is, runs whole.
	for _, m := range urlReference.FindAllStringSubmatch(text, -1) {
		quoted := m[1]
		if strings.HasPrefix(quoted, "'") {
			quoted = quoteJS(strings.Trim(quoted, "'"))
		}
		if module, ok := note(quoted); ok {
			whole[module] = true
		}
	}
	// Each module that esbuild finds, by its index, with its names in order.
	index := map[string]int{}
	var order []string
	var names [][]string
	var mu sync.Mutex
	stub := func(module string) int {
		mu.Lock()
		defer mu.Unlock()
		if i, ok := index[module]; ok {
			return i
		}
		index[module] = len(order)
		order = append(order, module)
		names = append(names, slices.Sorted(maps.Keys(modules[module])))
		return index[module]
	}
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: text, Loader: api.LoaderJS},
		Bundle:        true,
		Write:         false,
		Format:        api.FormatESModule,
		LegalComments: api.LegalCommentsNone,
		LogLevel:      api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "udone-probe", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Namespace != probeNamespace {
					if module, ok := target(args.Path); ok {
						return api.OnResolveResult{Path: strconv.Itoa(stub(module)), Namespace: probeNamespace}, nil
					}
				}
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: probeNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				i, err := strconv.Atoi(args.Path)
				if err != nil {
					return api.OnLoadResult{}, err
				}
				mu.Lock()
				defer mu.Unlock()
				var imported, exported []string
				for j, name := range append(slices.Clone(names[i]), probeWhole) {
					local := probeName(i, j)
					imported = append(imported, exportName(name)+" as "+local)
					exported = append(exported, local+" as "+exportName(name))
				}
				contents := "import{" + strings.Join(imported, ",") + "}from" + quoteJS(probeExternal+args.Path) + ";\n" +
					"export{" + strings.Join(exported, ",") + "};\n"
				return api.OnLoadResult{Contents: &contents, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	taken := map[string]*uses{}
	for _, module := range order {
		taken[module] = &uses{whole: whole[module]}
	}
	for module := range whole {
		if taken[module] == nil {
			taken[module] = &uses{whole: true} // by its URL, which esbuild does not follow
		}
	}
	if len(result.Errors) > 0 || slices.ContainsFunc(result.Warnings, func(m api.Message) bool { return m.ID == "import-is-undefined" }) {
		for _, u := range taken {
			u.whole = true
		}
		return taken
	}
	// What the imports of the stand-ins hold is no use of their names.
	written := importClause.ReplaceAllStringFunc(string(result.OutputFiles[0].Contents), func(s string) string {
		return strings.Repeat(" ", len(s))
	})
	for i, module := range order {
		u := taken[module]
		for j, name := range names[i] {
			if members, value := reads(written, probeName(i, j)); value || len(members) > 0 || linked[module][name] {
				u.add(name, members, value)
			}
		}
		members, value := reads(written, probeName(i, len(names[i])))
		u.whole = u.whole || value || len(members) > 0
	}
	return taken
}

// probeWhole is the name of the mark a stand-in of importsOf exports beside
// the names the code imports: only the module's object names it.
const probeWhole = "__udone_whole"

// probeName is importsOf's name for the jth name of the ith module.
func probeName(i, j int) string {
	return fmt.Sprintf("__udone_probe_%d_%d", i, j)
}

// exportName is name as an import or export clause writes it.
func exportName(name string) string {
	for i := 0; i < len(name); i++ {
		if !identifierByte(name[i]) || i == 0 && '0' <= name[i] && name[i] <= '9' {
			return quoteJS(name)
		}
	}
	return name
}

// reads finds, in code that esbuild wrote without minifying, what is done
// with the name, which nothing else in the code is called: the members read
// of it, as string of z.string, or value if anything else is done with it.
func reads(code, name string) (members []string, value bool) {
	for i := 0; ; {
		j := strings.Index(code[i:], name)
		if j < 0 {
			return members, false
		}
		at, end := i+j, i+j+len(name)
		i = end
		if at > 0 && identifierByte(code[at-1]) || end < len(code) && identifierByte(code[end]) {
			continue // part of a longer name
		}
		if at > 0 && (code[at-1] == '#' || code[at-1] == '.' && !strings.HasSuffix(code[:at], "...")) {
			continue // a property of something else
		}
		rest := strings.TrimPrefix(code[end:], "?")
		if member, ok := strings.CutPrefix(rest, "."); ok {
			n := 0
			for n < len(member) && identifierByte(member[n]) && (n > 0 || member[n] < '0' || member[n] > '9') {
				n++
			}
			if n > 0 {
				members = append(members, member[:n])
				continue
			}
		}
		return nil, true
	}
}

// identifierByte reports whether c can be part of a JavaScript name.
func identifierByte(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// shaker writes the modules of packages that declare their side effects
// with only what their importers take.
type shaker struct {
	effects sideEffects
	// app is the app's scripts, which import packages by their specifiers.
	app [][]byte

	// made and published, each file's code before joinESModules joined any,
	// are set by joinESModules.
	made      *importmap.Map
	published map[string][]byte

	mu       sync.Mutex
	readable map[string]string // by module, of its code as published
	decided  shakeReport
}

// shakeReport is what build decided of each module it could shake, by the
// module: a package file, or a barrel's wrapper at importmap.BarrelPath. It
// is written into the output as shakeReportPath, for the user to read what
// a module kept and why.
type shakeReport map[string]shakeDecision

// shakeReportPath is where the output holds the shakeReport, below udone's
// own files.
const shakeReportPath = "shaken.json"

// shakeDecision is what a module kept: everything, and why, or the names it
// exports and, of each namespace among them, the members.
type shakeDecision struct {
	Everything string              `json:"everything,omitempty"`
	Names      []string            `json:"names,omitempty"`
	Members    map[string][]string `json:"members,omitempty"`
}

// Why a module keeps everything, as the shakeReport says.
const (
	keptWhole      = "an importer takes the module as a whole: import(), export * from, export * as, an import * as used as a value, or new URL(..., import.meta.url)"
	keptUnimported = "no module build reads imports it: it is loaded another way, as a worker by its URL"
	keptUnwritten  = "esbuild could not write it with only the names taken, as when one is not exported"
	keptCycle      = "it is in a cycle of imports with another module of a package that declares its side effects"
)

// decide notes what the module kept.
func (s *shaker) decide(module string, d shakeDecision) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.decided == nil {
		s.decided = shakeReport{}
	}
	s.decided[module] = d
}

// readableOf is the code of file, as published, as readable writes it.
func (s *shaker) readableOf(file string, code []byte) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if text, ok := s.readable[file]; ok {
		return text, nil
	}
	text, err := readable(code)
	if err != nil {
		return "", fmt.Errorf("reading the exports of %s: %w", file, err)
	}
	if s.readable == nil {
		s.readable = map[string]string{}
	}
	s.readable[file] = text
	return text, nil
}

// shakeable is a module joinESModules writes and a shaker shakes: its file,
// or the wrapper's name, and how to write it.
type shakeable struct {
	code  []byte            // as published, or the wrapper's as recorded
	files map[string]string // the specifiers by which a wrapper imports files
	// annotated is whether the module is still written as published,
	// minified but for its whitespace, for it joins no files.
	annotated bool
	write     func(code []byte)
	join      func(shape *shape) ([]byte, error)
}

// shape is the entry of a shaken module: it imports the module, for any side
// effects it has, and exports the names the module's importers take. A name
// they only read members of, and that the module exports as the namespace of
// a file, is a namespace of only those members, at namespacePrefix and its
// name, re-exported from that file.
type shape struct {
	entry      string
	namespaces map[string]string // the code of each, by name
	free       func(file string) bool
}

// run shakes, in modules, those of packages that declare their side effects,
// writing each with only what the modules that import it take, read from
// codeOf: the app's scripts and every module of the output, as written by
// then. A module is shaken after those of its importers that are shaken too,
// so that what they leave out it can leave out. A module in a cycle of such
// imports keeps what it has.
func (s *shaker) run(modules map[string]*shakeable, codeOf func() map[string][]byte, target func(importer, specifier string) (string, bool)) error {
	taken := map[string]map[string]*uses{} // by importer
	read := func(importer string, code []byte) {
		// An importer names a module by a relative URL, which outside its
		// package udone writes as the module's own, or by a specifier the
		// import map points at it.
		specifiers := map[string][]string{} // by module
		for specifier := range s.made.Imports {
			if module, ok := importedFile(s.made, "", specifier); ok && modules[module] != nil {
				specifiers[module] = append(specifiers[module], specifier)
			}
		}
		names := func(module string) bool {
			if module == importer {
				return false
			}
			if packageDir(module) == packageDir(importer) || bytes.Contains(code, []byte(quoteJS(relativeURL(path.Dir(importer), module)))) {
				return true
			}
			return slices.ContainsFunc(specifiers[module], func(specifier string) bool {
				return bytes.Contains(code, []byte(quoteJS(specifier)))
			})
		}
		if !slices.ContainsFunc(slices.Collect(maps.Keys(modules)), names) {
			taken[importer] = nil
			return
		}
		taken[importer] = importsOf(code, func(specifier string) (string, bool) {
			module, ok := target(importer, specifier)
			return module, ok && modules[module] != nil
		})
	}
	for i, code := range s.app {
		read(fmt.Sprintf("\x00app/%d", i), code)
	}
	codes := codeOf()
	for _, name := range slices.Sorted(maps.Keys(codes)) {
		read(name, codes[name])
	}
	after := map[string][]string{} // the shaken importers of each
	for module := range modules {
		for importer := range modules {
			if _, ok := taken[importer][module]; ok && importer != module {
				after[module] = append(after[module], importer)
			}
		}
	}
	done := map[string]bool{}
	pending := slices.Sorted(maps.Keys(modules))
	for len(pending) > 0 {
		var ready []string
		for _, module := range pending {
			if !slices.ContainsFunc(after[module], func(importer string) bool { return !done[importer] }) {
				ready = append(ready, module)
			}
		}
		if len(ready) == 0 {
			// A cycle: the first keeps what it has.
			done[pending[0]] = true
			s.decide(pending[0], shakeDecision{Everything: keptCycle})
			code, err := s.keep(modules[pending[0]])
			if err != nil {
				return err
			}
			if code != nil {
				modules[pending[0]].write(code)
			}
			pending = pending[1:]
			continue
		}
		// The modules ready now import none of each other, so esbuild
		// writes them at once.
		type written struct {
			code   []byte
			shaken bool
			err    error
		}
		results := make([]written, len(ready))
		var wg sync.WaitGroup
		for i, module := range ready {
			done[module] = true
			all := &uses{}
			for importer, imports := range taken {
				if u, ok := imports[module]; ok && importer != module {
					all.merge(u)
				}
			}
			wg.Go(func() {
				r := &results[i]
				if r.code, r.err = s.shake(module, modules[module], all); r.err == nil && r.code == nil {
					r.code, r.err = s.keep(modules[module])
				} else {
					r.shaken = r.err == nil
				}
			})
		}
		wg.Wait()
		for i, module := range ready {
			r := results[i]
			if r.err != nil {
				return r.err
			}
			if r.code != nil {
				modules[module].write(r.code)
			}
			if r.shaken {
				read(module, r.code)
			}
		}
		pending = slices.DeleteFunc(pending, func(m string) bool { return done[m] })
	}
	return nil
}

// keep is the module with all it has, minified, or nil if it is already.
func (s *shaker) keep(m *shakeable) ([]byte, error) {
	if !m.annotated {
		return nil, nil
	}
	return m.join(nil)
}

// shake writes the module with only what its importers take, or returns nil
// if it must keep what it has: when they take it whole, or esbuild cannot
// write what they take, as when one reads a member the module does not
// export.
func (s *shaker) shake(module string, m *shakeable, taken *uses) ([]byte, error) {
	switch {
	case !taken.imported:
		s.decide(module, shakeDecision{Everything: keptUnimported})
		return nil, nil
	case taken.whole:
		s.decide(module, shakeDecision{Everything: keptWhole})
		return nil, nil
	}
	quotedModule := quoteJS(module)
	var b strings.Builder
	b.WriteString("import" + quotedModule + ";\n")
	sh := &shape{namespaces: map[string]string{}, free: s.effects.free}
	decided := shakeDecision{Names: slices.Sorted(maps.Keys(taken.names)), Members: map[string][]string{}}
	for _, name := range decided.Names {
		// A name imported and never read keeps its code too: the module
		// exports what the package does, to importers udone cannot read
		// as well.
		if members := taken.names[name]; len(members) > 0 {
			file, err := s.namespaceOf(module, m, name)
			if err != nil {
				return nil, err
			}
			if file != "" {
				kept := slices.Sorted(maps.Keys(members))
				decided.Members[name] = kept
				sh.namespaces[name] = "export{" + strings.Join(kept, ",") + "}from" + quoteJS(file) + ";"
				b.WriteString("export*as " + exportName(name) + " from" + quoteJS(namespacePrefix+name) + ";\n")
				continue
			}
		}
		b.WriteString("export{" + exportName(name) + "}from" + quotedModule + ";\n")
	}
	sh.entry = b.String()
	code, err := m.join(sh)
	if err != nil {
		s.decide(module, shakeDecision{Everything: keptUnwritten})
		return nil, nil //nolint:nilerr // esbuild could not write it shaken: it keeps what it has
	}
	if len(decided.Members) == 0 {
		decided.Members = nil
	}
	s.decide(module, decided)
	return code, nil
}

// namespaceOf is the file whose namespace the module exports as name, as
// zod's index.js exports z, or "" if the name is anything else, or comes from
// another package.
func (s *shaker) namespaceOf(module string, m *shakeable, name string) (string, error) {
	fileOf := func(importer, specifier string) (string, bool) {
		if importer == module {
			if file, ok := m.files[specifier]; ok {
				return file, true
			}
		}
		return relativeFile(s.made, importer, specifier)
	}
	codeOf := func(file string) []byte {
		if file == module {
			return m.code
		}
		return s.published[file]
	}
	seen := map[string]bool{}
	var find func(file, name string) (ns string, found bool, err error)
	find = func(file, name string) (string, bool, error) {
		if seen[file+"\x00"+name] {
			return "", true, nil // a cycle of re-exports: no namespace known
		}
		seen[file+"\x00"+name] = true
		code := codeOf(file)
		if code == nil {
			return "", true, nil
		}
		text, err := s.readableOf(file, code)
		if err != nil {
			return "", false, err
		}
		if local, ok := importmap.ExportedNames(text)[name]; ok {
			for _, im := range importClause.FindAllStringSubmatch(text, -1) {
				taken, ok := importmap.ClauseBindings(im[1])[local]
				if !ok {
					continue
				}
				var specifier string
				if json.Unmarshal([]byte(im[2]), &specifier) != nil {
					return "", true, nil
				}
				from, ok := fileOf(file, specifier)
				if !ok {
					return "", true, nil // another package's
				}
				if taken == importmap.WholeModule {
					return from, true, nil
				}
				return find(from, taken)
			}
			return "", true, nil // the module's own
		}
		var nss []string
		for _, star := range exportStar.FindAllStringSubmatch(text, -1) {
			var specifier string
			if json.Unmarshal([]byte(star[1]), &specifier) != nil {
				return "", true, nil
			}
			from, ok := fileOf(file, specifier)
			if !ok {
				return "", true, nil // another package's names may be among them
			}
			ns, found, err := find(from, name)
			if err != nil {
				return "", false, err
			}
			if found {
				nss = append(nss, ns)
			}
		}
		switch len(nss) {
		case 0:
			return "", false, nil
		case 1:
			return nss[0], true, nil
		}
		return "", true, nil // ambiguous, which export * leaves out
	}
	ns, _, err := find(module, name)
	return ns, err
}

// quoteJS is s as a JavaScript string literal.
var quoteJS = importmap.Quote

// shakeables are the modules of modules, as joinESModules groups them, that
// a shaker may shake: the ES modules and wrappers of packages that declare
// their side effects. Each is written into codes, or into its wrapper in
// made, from the files' code as published.
func shakeables(modules map[string][]string, wrappers map[string]string, isES map[string]bool, codes, published map[string][]byte, recorded map[string]importmap.Barrel, made *importmap.Map, effects sideEffects) map[string]*shakeable {
	found := map[string]*shakeable{}
	var wrapping sync.Mutex // a wrapper's join adds to made.Imports
	for module, joined := range modules {
		if specifier, ok := wrappers[module]; ok {
			b := recorded[specifier]
			files := wrapperFiles(b, made)
			if slices.ContainsFunc(slices.Collect(maps.Values(files)), func(file string) bool { return !effects.declared(file) }) {
				continue
			}
			found[module] = &shakeable{
				code:  []byte(b.Module),
				files: files,
				write: func(code []byte) {
					written := made.Barrels[specifier]
					written.Module = string(code)
					made.Barrels[specifier] = written
				},
				join: func(sh *shape) ([]byte, error) {
					wrapping.Lock()
					defer wrapping.Unlock()
					return wrapperModule(specifier, b, joined, published, made, sh)
				},
			}
			continue
		}
		if !isES[module] || !effects.declared(module) {
			continue
		}
		found[module] = &shakeable{
			code:      published[module],
			annotated: len(joined) == 0,
			write:     func(code []byte) { codes[module] = code },
			join: func(sh *shape) ([]byte, error) {
				return esModule(module, joined, published, made, sh)
			},
		}
	}
	return found
}

// importedFile is the file, or the wrapper's name, that an import of the
// specifier in the module importer loads: a file of the record by a relative
// URL, or what the import map points a specifier at.
func importedFile(made *importmap.Map, importer, specifier string) (string, bool) {
	if strings.HasPrefix(specifier, "./") || strings.HasPrefix(specifier, "../") {
		return relativeFile(made, importer, specifier)
	}
	if _, ok := made.Barrels[specifier]; ok {
		return importmap.BarrelPath(specifier), true
	}
	file, ok := made.Imports[specifier]
	return file, ok
}

// checkInlineImports fails if a module script that page, index.html, holds
// itself imports a module that build may write with only what the modules
// it reads take: a module of a package that declares its side effects, or a
// barrel's wrapper. build does not read such a script, so the names it needs
// could be missing.
func checkInlineImports(page string, made *importmap.Map, effects sideEffects) error {
	for _, code := range importmap.InlineModules(page) {
		var imported []string
		var mu sync.Mutex
		result := api.Build(api.BuildOptions{
			Stdin:    &api.StdinOptions{Contents: code, Loader: api.LoaderJS},
			Bundle:   true,
			Write:    false,
			Format:   api.FormatESModule,
			LogLevel: api.LogLevelSilent,
			Plugins: []api.Plugin{{Name: "udone-inline", Setup: func(b api.PluginBuild) {
				b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
					mu.Lock()
					imported = append(imported, args.Path)
					mu.Unlock()
					return api.OnResolveResult{Path: args.Path, External: true}, nil
				})
			}}},
		})
		if len(result.Errors) > 0 {
			return fmt.Errorf("index.html: a <script type=\"module\">: %s", result.Errors[0].Text)
		}
		slices.Sort(imported)
		for _, specifier := range imported {
			file, ok := importedFile(made, "", specifier)
			if !ok {
				continue
			}
			if _, barrel := made.Barrels[specifier]; barrel || effects.declared(file) {
				return fmt.Errorf("index.html imports %q in a <script type=\"module\"> of its own, which build does not read: build writes %s with only what the modules it reads import from it; move that script into a module under src", specifier, specifier)
			}
		}
	}
	return nil
}

// writeShakeReport writes what build decided of the modules it could shake
// into outDir, below udone's own files, if there were any.
func writeShakeReport(outDir string, decided shakeReport) error {
	if len(decided) == 0 {
		return nil
	}
	report, err := json.MarshalIndent(decided, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(outDir, udone+"/"+shakeReportPath, string(report)+"\n")
}
