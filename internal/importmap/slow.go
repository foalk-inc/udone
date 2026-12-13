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
	// App is the app file that uses the specifier as a whole. Package is,
	// instead, a package that imports it too, which the app cannot change.
	App     string `json:"app,omitempty"`
	Package string `json:"package,omitempty"`
}

// String says what makes the page slow, and what to write instead if the app
// can help it.
func (s Slow) String() string {
	if s.Package != "" {
		return fmt.Sprintf("the page loads all %d files of %s, because the package %s imports it too", s.Files, s.Specifier, s.Package)
	}
	return fmt.Sprintf("%s uses %s as a whole (import * as, export * or import()), so the page loads all %d of its files; import only the names you need: import { name } from %q",
		s.App, s.Specifier, s.Files, s.Specifier)
}

// slow lists the barrels among the app's imports that load whole and large.
// fromPackages names, by specifier, a package that imports it. inputs are the
// package files of the walk. jsr is as for Make.
func slow(pkgDir string, app *App, fromPackages map[string]string, inputs []string, jsr map[string]string, conditions []string, define map[string]string) ([]Slow, error) {
	var found []Slow
	for _, specifier := range slices.Sorted(maps.Keys(app.Imports)) {
		s := Slow{Specifier: specifier, Package: fromPackages[specifier]}
		if s.Package == "" {
			if s.App = app.Whole[specifier]; s.App == "" {
				continue
			}
		}
		inTree := inTree(jsr, specifier)
		prefix := PackageName(inTree) + "/"
		for _, file := range inputs {
			if strings.HasPrefix(file, prefix) {
				s.Files++
			}
		}
		if s.Files < slowFiles {
			continue
		}
		// Only a barrel could have loaded in part.
		output, _, err := reexports(pkgDir, inTree, "export * from "+quote(inTree)+";", conditions, define)
		if err != nil {
			return nil, err
		}
		if fromFiles(output) {
			found = append(found, s)
		}
	}
	return found, nil
}

// Mended lists the specifiers that are slow because of how the app used them,
// and that it no longer uses as a whole.
func (r *Map) Mended(app *App) []string {
	var mended []string
	for _, s := range r.Slow {
		if s.App != "" && app.Imports[s.Specifier] && app.Whole[s.Specifier] == "" {
			mended = append(mended, s.Specifier)
		}
	}
	return mended
}
