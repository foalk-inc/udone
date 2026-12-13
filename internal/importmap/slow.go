package importmap

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// slowFiles is how many files a barrel must load for loading it whole to be
// worth a warning.
const slowFiles = 100

// Slow is a barrel the page loads whole, every file of it, though it could
// load only those the app uses.
type Slow struct {
	Specifier string `json:"specifier"`
	Files     int    `json:"files"`
	// App is the app file that uses the specifier as a whole, or that
	// imports Name from it. Package is, instead, a package that imports it
	// too, which the app cannot change.
	App     string `json:"app,omitempty"`
	Package string `json:"package,omitempty"`
	// Name is a name the app imports that the entry defines itself rather
	// than re-export from a file, as lucide's createIcons: the page loads the
	// entry for it, which imports every file. Bytes are then what the files
	// weigh together.
	Name  string `json:"name,omitempty"`
	Bytes int    `json:"bytes,omitempty"`
}

// String says what makes the page slow, and what to write instead if the app
// can help it.
func (s Slow) String() string {
	switch {
	case s.Package != "":
		return fmt.Sprintf("the page loads all %d files of %s, because the package %s imports it too", s.Files, s.Specifier, s.Package)
	case s.Name != "":
		return fmt.Sprintf("%s imports %s from %q, which its entry defines itself, so the page loads all %d of its files (%d kB); import only names the entry re-exports from its files, which load alone, and do without %s",
			s.App, s.Name, s.Specifier, s.Files, (s.Bytes+500)/1000, s.Name)
	}
	return fmt.Sprintf("%s uses %s as a whole (import * as, export * or import()), so the page loads all %d of its files; import only the names you need: import { name } from %q",
		s.App, s.Specifier, s.Files, s.Specifier)
}

// slow lists the barrels among the app's imports that load whole and large.
// fromPackages names, by specifier, a package that imports it. sizes are the
// package files of the walk, with their bytes.
func slow(pkgDir string, app *App, fromPackages map[string]string, sizes map[string]int, conditions []string, define map[string]string) ([]Slow, error) {
	var found []Slow
	for _, specifier := range slices.Sorted(maps.Keys(app.Imports)) {
		s := Slow{Specifier: specifier, Package: fromPackages[specifier]}
		if s.Package == "" {
			s.App = app.Whole[specifier]
		}
		bytes := 0
		prefix := PackageName(specifier) + "/"
		for file, size := range sizes {
			if strings.HasPrefix(file, prefix) {
				s.Files++
				bytes += size
			}
		}
		if s.Files < slowFiles {
			continue
		}
		// Only a barrel could have loaded in part.
		output, _, err := reexports(pkgDir, specifier, "export * from "+quote(specifier)+";", conditions, define)
		if err != nil {
			return nil, err
		}
		if !fromFiles(output) {
			continue
		}
		if s.Package == "" && s.App == "" {
			// The app imports names alone: it loads whole only for one the
			// entry defines itself.
			own, err := ownNames(pkgDir, specifier, app.Names[specifier], conditions, define)
			if err != nil {
				return nil, err
			}
			if len(own) == 0 {
				continue
			}
			s.Name, s.App, s.Bytes = own[0], app.NamedIn[specifier][own[0]], bytes
		}
		found = append(found, s)
	}
	return found, nil
}

// ownNames lists, sorted, those of names that the specifier's entry defines
// itself rather than re-export from a file of its package.
func ownNames(pkgDir, specifier string, names []string, conditions []string, define map[string]string) ([]string, error) {
	if len(names) == 0 {
		return nil, nil
	}
	output, _, err := reexports(pkgDir, specifier, "export { "+strings.Join(names, ", ")+" } from "+quote(specifier)+";", conditions, define)
	if err != nil || output == "" {
		return nil, err
	}
	var own []string
	for name, o := range exportsOf(output) {
		if o.file == "" {
			own = append(own, name)
		}
	}
	slices.Sort(own)
	return own, nil
}

// Mended lists the specifiers that are slow because of how the app used them,
// and that it no longer uses as a whole, or whose name the entry defines
// itself it no longer imports.
func (r *Map) Mended(app *App) []string {
	var mended []string
	for _, s := range r.Slow {
		if s.App == "" || !app.Imports[s.Specifier] {
			continue
		}
		if s.Name != "" && !slices.Contains(app.Names[s.Specifier], s.Name) || s.Name == "" && app.Whole[s.Specifier] == "" {
			mended = append(mended, s.Specifier)
		}
	}
	return mended
}
