// Package localpkg reads the local packages of an app: packages that live
// beside it, in the same repository, rather than on npm, such as code a web
// app shares with a mobile app. The app declares each by a file: dependency
// in package.json, as npm, pnpm and Deno read it:
//
//	"dependencies": { "@acme/client": "file:../packages/client" }
//
// A local package's files are the app's own: compiled, rewritten and served
// by dev, bundled by build, and type-checked. The npm packages they import
// resolve with the app's, one version of each. Its own package.json gives its
// entries, by "exports", and the local packages it depends on, by file:
// dependencies of its own. Nothing outside the declared directories is
// reachable.
package localpkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Prefix is where a local package's files are below the app's URL, and in
// the names udone gives the app's files: the file mod.ts of @acme/client is
// @udone/local/@acme/client/mod.ts. A name of udone's own, so that it never
// meets a file of the app.
const Prefix = "@udone/local/"

// filePrefix starts a dependency's range that names a directory.
const filePrefix = "file:"

// Package is a local package, as the app imports it.
type Package struct {
	Name string // as the app imports it: its key in "dependencies"
	Dir  string // absolute
	// Aliases map what the app may import of the package, its name and the
	// subpaths it exports, to the files they mean, absolute and with
	// slashes, as the paths of tsconfig.json do: a "*" in one stands for
	// the same text in the other.
	Aliases map[string][]string
	// Ranges are the version ranges it gives the npm packages it depends
	// on, by "dependencies" or "peerDependencies".
	Ranges map[string]string
}

// manifest is what Read reads of a package.json.
type manifest struct {
	Dependencies     map[string]string `json:"dependencies"`
	DevDependencies  map[string]string `json:"devDependencies"`
	PeerDependencies map[string]string `json:"peerDependencies"`
	Exports          json.RawMessage   `json:"exports"`
	Module           string            `json:"module"`
	Main             string            `json:"main"`
	Types            string            `json:"types"`
}

// Read reads the local packages that the app at appDir declares, and those
// they declare in turn, sorted by name. An app that declares none has none.
func Read(appDir string) ([]Package, error) {
	content, err := os.ReadFile(filepath.Join(appDir, "package.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(content, &m); err != nil {
		return nil, fmt.Errorf("package.json: %w", err)
	}
	for _, name := range slices.Sorted(maps.Keys(m.DevDependencies)) {
		if Local(m.DevDependencies[name]) {
			return nil, fmt.Errorf("package.json: %s is %s in devDependencies: declare a local package in dependencies", name, m.DevDependencies[name])
		}
	}
	found := map[string]Package{}
	if err := add(found, appDir, appDir, "package.json", m.Dependencies); err != nil {
		return nil, err
	}
	packages := make([]Package, 0, len(found))
	for _, name := range slices.Sorted(maps.Keys(found)) {
		packages = append(packages, found[name])
	}
	return packages, nil
}

// Local reports whether version, a dependency's range, names a local package.
func Local(version string) bool {
	return strings.HasPrefix(version, filePrefix)
}

// add reads into found each local package that deps, of the package.json
// named by in the directory dir, declares, and what they declare in turn.
func add(found map[string]Package, appDir, dir, by string, deps map[string]string) error {
	for _, name := range slices.Sorted(maps.Keys(deps)) {
		version := deps[name]
		if !Local(version) {
			continue
		}
		pkgDir := filepath.Clean(filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(version, filePrefix))))
		if prior, ok := found[name]; ok {
			if prior.Dir != pkgDir {
				return fmt.Errorf("%s: %s is %s, but another package.json has it at %s: a name is one local package", by, name, pkgDir, prior.Dir)
			}
			continue
		}
		for _, other := range slices.Sorted(maps.Keys(found)) {
			if overlap(pkgDir, found[other].Dir) {
				return fmt.Errorf("%s: %s is %s, and %s is %s: the directories of two local packages are apart", by, name, pkgDir, other, found[other].Dir)
			}
		}
		if rel, err := filepath.Rel(pkgDir, appDir); err == nil && (rel == "." || filepath.IsLocal(rel)) {
			return fmt.Errorf("%s: %s is %s, which holds the app: a local package is beside the app", by, name, version)
		}
		if rel, err := filepath.Rel(appDir, pkgDir); err == nil && filepath.IsLocal(rel) {
			return fmt.Errorf("%s: %s is %s, inside the app: import the app's own files by their path", by, name, version)
		}
		ownName := filepath.ToSlash(filepath.Join(pkgDir, "package.json"))
		content, err := os.ReadFile(filepath.Join(pkgDir, "package.json"))
		if err != nil {
			return fmt.Errorf("%s: %s is %s, which has no package.json: %w", by, name, version, err)
		}
		var m manifest
		if err := json.Unmarshal(content, &m); err != nil {
			return fmt.Errorf("%s: %w", ownName, err)
		}
		aliases, err := aliasesOf(name, pkgDir, m)
		if err != nil {
			return fmt.Errorf("%s: %w", ownName, err)
		}
		p := Package{Name: name, Dir: pkgDir, Aliases: aliases, Ranges: map[string]string{}}
		for _, deps := range []map[string]string{m.PeerDependencies, m.Dependencies} {
			for dep, version := range deps {
				if !Local(version) {
					p.Ranges[dep] = version
				}
			}
		}
		found[name] = p
		if err := add(found, appDir, pkgDir, ownName, m.Dependencies); err != nil {
			return err
		}
	}
	return nil
}

// overlap reports whether one of the directories a and b is, or holds, the
// other.
func overlap(a, b string) bool {
	for _, pair := range [][2]string{{a, b}, {b, a}} {
		if rel, err := filepath.Rel(pair[0], pair[1]); err == nil && (rel == "." || filepath.IsLocal(rel)) {
			return true
		}
	}
	return false
}

// conditions are those an entry of a local package is picked by, in order.
// A local package is source, which udone compiles, so its "types" may name
// the module itself, as in a package of TypeScript that is not published.
var conditions = []string{"browser", "import", "module", "default", "types"}

// aliasesOf maps the name of the package in dir, and the subpaths it
// exports, to their files: by "exports", or else by "module", "main" or
// "types".
func aliasesOf(name, dir string, m manifest) (map[string][]string, error) {
	aliases := map[string][]string{}
	add := func(subpath, target string) error {
		if !strings.HasPrefix(target, "./") {
			return fmt.Errorf("%q exports %q, which is not a path below the package, starting with ./", subpath, target)
		}
		file := filepath.Join(dir, filepath.FromSlash(target))
		if rel, err := filepath.Rel(dir, file); err != nil || !filepath.IsLocal(rel) {
			return fmt.Errorf("%q exports %q, which is outside the package", subpath, target)
		}
		aliases[path.Join(name, subpath)] = []string{filepath.ToSlash(file)}
		return nil
	}
	if len(m.Exports) == 0 || string(m.Exports) == "null" {
		for _, entry := range []string{m.Module, m.Main, m.Types} {
			if entry != "" && !strings.HasSuffix(entry, ".d.ts") {
				return aliases, add(".", "./"+strings.TrimPrefix(entry, "./"))
			}
		}
		return nil, errors.New(`no "exports", "module" or "main" names the file to import the package by`)
	}
	var subpaths map[string]json.RawMessage
	dotted := 0
	if json.Unmarshal(m.Exports, &subpaths) == nil {
		for subpath := range subpaths {
			if strings.HasPrefix(subpath, ".") {
				dotted++
			}
		}
	}
	switch {
	case dotted == 0:
		subpaths = map[string]json.RawMessage{".": m.Exports} // one entry, by conditions or by itself
	case dotted < len(subpaths):
		return nil, errors.New(`"exports" mixes subpaths, which start with ".", and conditions`)
	}
	for _, subpath := range slices.Sorted(maps.Keys(subpaths)) {
		target, ok := entry(subpaths[subpath])
		if !ok {
			continue // none for the browser, as a null target says
		}
		if err := add(subpath, target); err != nil {
			return nil, err
		}
	}
	if len(aliases) == 0 {
		return nil, errors.New(`"exports" names no module a browser can import`)
	}
	return aliases, nil
}

// entry is the file a target of "exports" names: itself, if a string, or
// the first that conditions pick of it. A .d.ts file is types only, never a
// module.
func entry(target json.RawMessage) (string, bool) {
	var file *string
	if json.Unmarshal(target, &file) == nil {
		if file == nil {
			return "", false // null: none
		}
		return *file, !strings.HasSuffix(*file, ".d.ts")
	}
	var list []json.RawMessage
	if json.Unmarshal(target, &list) == nil {
		for _, t := range list {
			if file, ok := entry(t); ok {
				return file, true
			}
		}
		return "", false
	}
	var by map[string]json.RawMessage
	if json.Unmarshal(target, &by) != nil {
		return "", false
	}
	for _, condition := range conditions {
		if t, ok := by[condition]; ok {
			if file, ok := entry(t); ok {
				return file, true
			}
		}
	}
	return "", false
}

// Holding is the local package whose directory holds file, a path on disk,
// and the file's path in it, with slashes. A package's own node_modules
// holds no file of it.
func Holding(packages []Package, file string) (Package, string, bool) {
	for _, p := range packages {
		rel, err := filepath.Rel(p.Dir, file)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		rel = filepath.ToSlash(rel)
		if slices.Contains(strings.Split(rel, "/"), "node_modules") {
			return Package{}, "", false
		}
		return p, rel, true
	}
	return Package{}, "", false
}

// Name is the name udone gives file, a path on disk, if a local package
// holds it: below Prefix, by the package's name.
func Name(packages []Package, file string) (string, bool) {
	p, rel, ok := Holding(packages, file)
	if !ok {
		return "", false
	}
	return Prefix + p.Name + "/" + rel, true
}

// File is the path on disk of the file that name, below Prefix, names, if
// it is of one of the packages, or of the package's directory. A name that
// leads out of the package is of none.
func File(packages []Package, name string) (string, bool) {
	rest, ok := strings.CutPrefix(name, Prefix)
	if !ok {
		return "", false
	}
	for _, p := range packages {
		if rest == p.Name {
			return p.Dir, true
		}
		rel, ok := strings.CutPrefix(rest, p.Name+"/")
		if !ok || !filepath.IsLocal(filepath.FromSlash(rel)) {
			continue
		}
		return filepath.Join(p.Dir, filepath.FromSlash(rel)), true
	}
	return "", false
}

// Resolve is the file, a path on disk, that specifier means if it names a
// local package or a subpath of one, as its aliases map them: a "*" in an
// alias stands for any text, the same in its file. ok is false for a
// specifier of no local package. A local package's specifier that names
// nothing the package exports is an error.
func Resolve(packages []Package, specifier string) (file string, ok bool, err error) {
	for _, p := range packages {
		if specifier != p.Name && !strings.HasPrefix(specifier, p.Name+"/") {
			continue
		}
		if files, ok := p.Aliases[specifier]; ok {
			return filepath.FromSlash(files[0]), true, nil
		}
		for _, alias := range slices.Sorted(maps.Keys(p.Aliases)) {
			before, after, pattern := strings.Cut(alias, "*")
			if !pattern || len(specifier) < len(before)+len(after) || !strings.HasPrefix(specifier, before) || !strings.HasSuffix(specifier, after) {
				continue
			}
			matched := specifier[len(before) : len(specifier)-len(after)]
			file := filepath.FromSlash(strings.Replace(p.Aliases[alias][0], "*", matched, 1))
			if rel, err := filepath.Rel(p.Dir, file); err != nil || !filepath.IsLocal(rel) {
				return "", true, fmt.Errorf("%q names a file outside %s", specifier, p.Name)
			}
			return file, true, nil
		}
		return "", true, fmt.Errorf("%q is not one of the paths %s exports: add it to the \"exports\" of its package.json", specifier, p.Name)
	}
	return "", false, nil
}
