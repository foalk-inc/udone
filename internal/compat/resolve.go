package compat

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
)

// probe marks a resolution that Resolver asked esbuild for, so that the
// OnResolve handlers it passes through leave it to esbuild.
type probe struct{}

// Probing reports whether args are of a resolution that Resolver asked
// esbuild for.
func Probing(args api.OnResolveArgs) bool {
	_, ok := args.PluginData.(probe)
	return ok
}

// extensionOrder is the order in which an import without its extension
// finds a file, as esbuild's and TypeScript's "bundler" resolution have it:
// ./App finds App.tsx before App.ts.
var extensionOrder = []string{".tsx", ".ts", ".jsx", ".js", ".css", ".json"}

// rewrittenExts are what an import of the file a module builds to finds,
// when that file is not there: ./utils.js finds utils.ts, as TypeScript
// has it.
var rewrittenExts = map[string][]string{
	".js":  {".ts", ".tsx"},
	".jsx": {".ts", ".tsx"},
	".mjs": {".mts"},
	".cjs": {".cts"},
}

// Resolver finds the file of the app an import of the app's modules means:
// one relative to the module, or one Paths maps, such as from the app's root
// (/src/...) or from src (@/...), as TypeScript's "bundler" resolution does: the file as named,
// then with each of the extensions, then the .ts that a .js stands for, then
// a folder's index file. It reports false for a package, a URL, and what
// resolves to nothing, or to a file outside the app or in node_modules.
//
// The name of a file must match its listing exactly, case included, as a
// browser asks a host that tells cases apart.
//
// A link is the file it links to, which must be in the app, and so is a
// file below a linked folder: Resolver returns where it really is, below
// the app's directory, as esbuild does.
//
// Resolver lists each folder once, and reads the kind of each entry from
// the listing, without asking the file system about each one. A Resolver
// is for one build: what it knows of the disk is not seen to change.
//
// What it does not resolve itself it leaves to esbuild: imports from style
// sheets, "imports" of package.json (#name), a package's own name through
// its "exports", and a folder with a package.json, which may name its main
// file.
type Resolver struct {
	appDir, realApp string
	paths           map[string][]string // Paths
	// readDir is os.ReadDir.
	readDir func(string) ([]fs.DirEntry, error)

	mu     sync.Mutex
	dirs   map[string]*listing
	reals  map[string]string   // the real path of a folder, by its path
	selves map[string]selfName // by folder
	asked  map[esbuildKey]resolved
}

// listing is what a folder holds: the kind of each entry, by its name.
type listing struct {
	once    sync.Once
	entries map[string]fs.FileMode // nil when it cannot be listed
}

type esbuildKey struct {
	path, dir, namespace string
	kind                 api.ResolveKind
}

type resolved struct {
	file string
	ok   bool
}

// NewResolver makes a Resolver for the app at appDir.
func NewResolver(appDir string) *Resolver {
	appDir = filepath.Clean(appDir)
	realApp, err := filepath.EvalSymlinks(appDir)
	if err != nil {
		realApp = appDir
	}
	return &Resolver{
		appDir: appDir, realApp: realApp, paths: Paths(appDir), readDir: os.ReadDir,
		dirs: map[string]*listing{}, reals: map[string]string{}, selves: map[string]selfName{}, asked: map[esbuildKey]resolved{},
	}
}

// AppDir is the directory of the app r resolves the imports of.
func (r *Resolver) AppDir() string {
	return r.appDir
}

// For is the function a plugin of the esbuild build b resolves the app's
// imports with. b resolves what Resolver leaves to esbuild.
func (r *Resolver) For(b api.PluginBuild) func(api.OnResolveArgs) (string, bool) {
	return func(args api.OnResolveArgs) (string, bool) {
		return r.resolve(b, args)
	}
}

func (r *Resolver) resolve(b api.PluginBuild, args api.OnResolveArgs) (string, bool) {
	file, ok, _ := r.lookup(&b, args)
	return file, ok
}

// resolveAlone is what resolve finds without an esbuild build, and known
// is false where it would need one: an import that only esbuild resolves,
// unless it has been asked of esbuild before.
func (r *Resolver) resolveAlone(args api.OnResolveArgs) (file string, ok, known bool) {
	return r.lookup(nil, args)
}

// lookup resolves args, through b where esbuild must; with no b, known is
// false where it must.
func (r *Resolver) lookup(b *api.PluginBuild, args api.OnResolveArgs) (file string, ok, known bool) {
	p := args.Path
	switch args.Kind {
	case api.ResolveCSSImportRule, api.ResolveCSSURLToken, api.ResolveCSSComposesFrom:
		return r.esbuild(b, args)
	}
	if args.ResolveDir == "" {
		return r.esbuild(b, args)
	}
	if p == "." || p == ".." || strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../") {
		return r.load(b, args, filepath.Join(args.ResolveDir, filepath.FromSlash(p)))
	}
	if targets, ok := r.match(p); ok {
		for _, target := range targets {
			file, ok, known := r.load(b, args, target)
			if ok || !known {
				return file, ok, known
			}
		}
		if strings.HasPrefix(p, "/") {
			return "", false, true
		}
	}
	if strings.HasPrefix(p, "#") || bare(p) && r.selfReferencing(args.ResolveDir, p) {
		return r.esbuild(b, args)
	}
	return "", false, true // a package, or a URL
}

// match is where p leads through Paths, as tsconfig.json's paths: a pattern
// without * that is p, or else the one whose part before * is longest.
func (r *Resolver) match(p string) ([]string, bool) {
	if targets, ok := r.paths[p]; ok && !strings.Contains(p, "*") {
		return targets, true
	}
	var star string
	for pattern := range r.paths {
		prefix, suffix, ok := strings.Cut(pattern, "*")
		if !ok || !strings.HasPrefix(p, prefix) || !strings.HasSuffix(p[len(prefix):], suffix) {
			continue
		}
		best, _, _ := strings.Cut(star, "*")
		if star == "" || len(prefix) > len(best) || len(prefix) == len(best) && pattern < star {
			star = pattern
		}
	}
	if star == "" {
		return nil, false
	}
	prefix, suffix, _ := strings.Cut(star, "*")
	matched := strings.TrimSuffix(p[len(prefix):], suffix)
	targets := make([]string, len(r.paths[star]))
	for i, target := range r.paths[star] {
		targets[i] = filepath.Clean(filepath.FromSlash(strings.Replace(target, "*", matched, 1)))
	}
	return targets, true
}

// load finds the file or folder base names, for the import of args.
func (r *Resolver) load(b *api.PluginBuild, args api.OnResolveArgs, base string) (file string, ok, known bool) {
	// An import that ends in a folder's name and a slash means the folder,
	// though a file of the same name is there.
	p := args.Path
	folder := p == "." || p == ".." || strings.HasSuffix(p, "/") || strings.HasSuffix(p, "/.") || strings.HasSuffix(p, "/..")
	if !folder {
		if file, ok := r.loadFile(base); ok {
			file, ok = r.inApp(file)
			return file, ok, true
		}
	}
	entries := r.list(base)
	if entries == nil {
		return "", false, true
	}
	if mode, ok := entries["package.json"]; ok && mode.IsRegular() {
		return r.esbuild(b, args)
	}
	for _, ext := range extensionOrder {
		if r.isFile(base, "index"+ext) {
			file, ok = r.inApp(filepath.Join(base, "index"+ext))
			return file, ok, true
		}
	}
	return "", false, true
}

// loadFile finds the file base names, as written, with an extension, or as
// the .ts a .js stands for.
func (r *Resolver) loadFile(base string) (string, bool) {
	dir, name := filepath.Dir(base), filepath.Base(base)
	if r.isFile(dir, name) {
		return base, true
	}
	for _, ext := range extensionOrder {
		if r.isFile(dir, name+ext) {
			return base + ext, true
		}
	}
	ext := filepath.Ext(name)
	for _, to := range rewrittenExts[ext] {
		if rewritten := strings.TrimSuffix(name, ext) + to; r.isFile(dir, rewritten) {
			return filepath.Join(dir, rewritten), true
		}
	}
	return "", false
}

// list is what dir holds, listed once; nil when it cannot be listed, as
// when it is not a folder.
func (r *Resolver) list(dir string) map[string]fs.FileMode {
	r.mu.Lock()
	l, ok := r.dirs[dir]
	if !ok {
		l = &listing{}
		r.dirs[dir] = l
	}
	r.mu.Unlock()
	l.once.Do(func() {
		entries, err := r.readDir(dir)
		if err != nil {
			return
		}
		l.entries = make(map[string]fs.FileMode, len(entries))
		for _, e := range entries {
			l.entries[e.Name()] = e.Type()
		}
	})
	return l.entries
}

// isFile reports whether name in dir is a file, or links to one.
func (r *Resolver) isFile(dir, name string) bool {
	mode, ok := r.list(dir)[name]
	switch {
	case !ok || mode.IsDir():
		return false
	case mode.IsRegular():
		return true
	}
	info, err := os.Stat(filepath.Join(dir, name)) // a link, or what Windows does not say
	return err == nil && info.Mode().IsRegular()
}

// inApp is file, where it really is, if that is in the app, not in
// node_modules, and file's path does not leave the app either.
func (r *Resolver) inApp(file string) (string, bool) {
	rel, err := filepath.Rel(r.appDir, file)
	if err != nil || !filepath.IsLocal(rel) || inNodeModules(rel) {
		return "", false
	}
	dir, name := filepath.Dir(file), filepath.Base(file)
	var realFile string
	if mode, ok := r.list(dir)[name]; ok && mode.IsRegular() {
		realDir, err := r.realDir(dir)
		if err != nil {
			return "", false
		}
		realFile = filepath.Join(realDir, name)
	} else if realFile, err = filepath.EvalSymlinks(file); err != nil {
		return "", false
	}
	realRel, err := filepath.Rel(r.realApp, realFile)
	if err != nil || !filepath.IsLocal(realRel) || inNodeModules(realRel) {
		return "", false
	}
	return filepath.Join(r.appDir, realRel), true
}

// realDir is where dir really is. A folder of the app that its parent's
// listing has as a folder, not a link, is where its parent really is, so
// that only links cost the file system a look.
func (r *Resolver) realDir(dir string) (string, error) {
	if dir == r.appDir {
		return r.realApp, nil
	}
	r.mu.Lock()
	real, ok := r.reals[dir]
	r.mu.Unlock()
	if ok {
		return real, nil
	}
	parent, name := filepath.Dir(dir), filepath.Base(dir)
	var err error
	if rel, relErr := filepath.Rel(r.appDir, parent); relErr == nil && (rel == "." || filepath.IsLocal(rel)) && r.list(parent)[name].IsDir() {
		real, err = r.realDir(parent)
		real = filepath.Join(real, name)
	} else {
		real, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		return "", err
	}
	r.mu.Lock()
	r.reals[dir] = real
	r.mu.Unlock()
	return real, nil
}

// selfReferencing reports whether specifier, a bare one, starts with the
// name of the package.json nearest dir, up to the app, and that has
// "exports", through which its own name maps to its files.
func (r *Resolver) selfReferencing(dir, specifier string) bool {
	self := r.self(dir)
	if self.unread {
		return true // esbuild says what is wrong with it
	}
	return self.name != "" && (specifier == self.name || strings.HasPrefix(specifier, self.name+"/"))
}

// self is, once for each folder, the name of the package.json nearest dir
// that has "exports".
func (r *Resolver) self(dir string) selfName {
	r.mu.Lock()
	self, ok := r.selves[dir]
	r.mu.Unlock()
	if ok {
		return self
	}
	if mode, ok := r.list(dir)["package.json"]; ok && !mode.IsDir() {
		var manifest struct {
			Name    string          `json:"name"`
			Exports json.RawMessage `json:"exports"`
		}
		content, err := os.ReadFile(filepath.Join(dir, "package.json"))
		switch {
		case err != nil || json.Unmarshal(content, &manifest) != nil:
			self.unread = true
		case manifest.Exports != nil:
			self.name = manifest.Name
		}
	} else if parent := filepath.Dir(dir); dir != r.appDir && parent != dir {
		self = r.self(parent)
	}
	r.mu.Lock()
	r.selves[dir] = self
	r.mu.Unlock()
	return self
}

// selfName is what Resolver.self finds.
type selfName struct {
	name   string // "" when the package.json has no "exports", or there is none
	unread bool   // it does not parse
}

// esbuild resolves args through b, once for each specifier, folder and kind
// of import: each resolution esbuild does for a plugin starts with nothing
// cached, and lists every folder from the importer's up. With no b, known
// is false unless esbuild has been asked before.
func (r *Resolver) esbuild(b *api.PluginBuild, args api.OnResolveArgs) (file string, ok, known bool) {
	k := esbuildKey{args.Path, args.ResolveDir, args.Namespace, args.Kind}
	r.mu.Lock()
	f, asked := r.asked[k]
	r.mu.Unlock()
	if asked {
		return f.file, f.ok, true
	}
	if b == nil {
		return "", false, false
	}
	found := b.Resolve(args.Path, api.ResolveOptions{
		Kind: args.Kind, Importer: args.Importer, Namespace: args.Namespace, ResolveDir: args.ResolveDir, PluginData: probe{},
	})
	if len(found.Errors) == 0 && !found.External {
		f.file, f.ok = r.inApp(found.Path)
	}
	r.mu.Lock()
	r.asked[k] = f
	r.mu.Unlock()
	return f.file, f.ok, true
}

func inNodeModules(rel string) bool {
	return slices.Contains(strings.Split(filepath.ToSlash(rel), "/"), "node_modules")
}
