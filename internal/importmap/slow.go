package importmap

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/npm"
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
	// Names are the names the app imports that the entry defines itself
	// rather than re-export from a file, as lucide's createIcons, or that its
	// code changes, as by Menu.Item = MenuItem: the entry defines or changes
	// them itself, so the page loads it for them, which imports every file.
	// App is then the file that imports the first. Bytes are what the files
	// weigh together.
	Names []string `json:"names,omitempty"`
	Bytes int      `json:"bytes,omitempty"`
}

// String says what makes the page slow, and what to write instead if the app
// can help it.
func (s Slow) String() string {
	switch {
	case s.Package != "":
		return fmt.Sprintf("the page loads all %d files of %s, because the package %s imports it too", s.Files, s.Specifier, s.Package)
	case len(s.Names) > 0:
		names := strings.Join(s.Names, ", ")
		return fmt.Sprintf("%s imports %s from %q, which its entry defines or changes itself, so the page loads all %d of its files (%d kB); import only names the entry re-exports from its files, which load alone, and do without %s",
			s.App, names, s.Specifier, s.Files, (s.Bytes+500)/1000, names)
	}
	return fmt.Sprintf("%s uses %s as a whole (import * as, export * or import()), so the page loads all %d of its files; import only the names you need: import { name } from %q",
		s.App, s.Specifier, s.Files, s.Specifier)
}

// slow lists the barrels among the app's imports that load whole and large.
// fromPackages names, by specifier, a package that imports it, and own the
// names the app imports that its entry defines or changes itself. sizes are
// the package files of the walk, with their bytes. jsr is as for Make.
func slow(pkgDir string, packages []npm.Package, app *App, fromPackages map[string]string, own map[string][]string, sizes map[string]int, jsr map[string]string, conditions []string, define map[string]string) ([]Slow, error) {
	var found []Slow
	for _, specifier := range slices.Sorted(maps.Keys(app.Imports)) {
		s := Slow{Specifier: specifier, Package: fromPackages[specifier]}
		if s.Package == "" {
			s.App = app.Whole[specifier]
		}
		inTree := inTree(jsr, specifier)
		bytes := 0
		prefix := packageOf(inTree, packages) + "/"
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
		output, _, err := reexports(pkgDir, packages, inTree, "export * from "+Quote(inTree)+";", conditions, define)
		if err != nil {
			return nil, err
		}
		if !fromFiles(output) {
			continue
		}
		if s.Package == "" && s.App == "" {
			// The app imports names alone: it loads whole only for one the
			// entry defines or changes itself.
			if len(own[specifier]) == 0 {
				continue
			}
			s.Names, s.App, s.Bytes = own[specifier], app.NamedIn[specifier][own[specifier][0]], bytes
		}
		found = append(found, s)
	}
	return found, nil
}

// Mended lists the specifiers that are slow because of how the app used them,
// and that it no longer uses as a whole, or whose name the entry defines or
// changes itself it no longer imports.
func (r *Map) Mended(app *App) []string {
	var mended []string
	for _, s := range r.Slow {
		if s.App == "" || !app.Imports[s.Specifier] {
			continue
		}
		if len(s.Names) > 0 && !slices.ContainsFunc(s.Names, func(name string) bool { return slices.Contains(app.Names[s.Specifier], name) }) ||
			len(s.Names) == 0 && app.Whole[s.Specifier] == "" {
			mended = append(mended, s.Specifier)
		}
	}
	return mended
}
