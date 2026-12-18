package importmap

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/localpkg"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/tailwind"
)

// PlainSheet reports whether name, slash-separated from the app's root, is a
// style sheet of the app that the browser loads as it is written: neither a
// CSS module, which compat.CSSModule compiles, nor one Tailwind compiles,
// which resolves its @imports itself.
func PlainSheet(app fs.FS, name string) bool {
	return !compat.IsCSSModule(name) && PointedSheet(app, name)
}

// PointedSheet reports whether name, slash-separated from the app's root, is
// a style sheet of the app whose @imports of packages' sheets dev and build
// point at their files, as Map.Sheet does: a plain sheet, or a CSS module,
// which keeps its @imports as written. Either way the package's sheet loads
// as a sheet of its own, so a CSS module scopes none of its class names: the
// package's markup uses them as published. Not one Tailwind compiles, which
// resolves its @imports itself.
func PointedSheet(app fs.FS, name string) bool {
	if path.Ext(name) != ".css" {
		return false
	}
	uses, err := tailwind.UsesFile(app, name)
	return err == nil && !uses
}

// PackageImport reports whether url, which the style sheet name of app
// @imports, names a style sheet of a package, as bundlers read it: a bare
// specifier, such as "@fontsource/inter/700.css", that names no file beside
// the sheet, where the browser would look for it. A sheet of a local
// package, which the app's package.json declares with "file:", is not: see
// LocalImport.
func PackageImport(app fs.FS, name, url string) bool {
	if url == "" || strings.HasPrefix(url, ".") || strings.HasPrefix(url, "/") || strings.ContainsAny(url, ":?#") || LocalImport(app, url) {
		return false
	}
	local := path.Join(path.Dir(name), url)
	if info, err := fs.Stat(app, local); err == nil && !info.IsDir() {
		return false
	}
	return true
}

// LocalImport reports whether url, which a style sheet of app @imports,
// names a file of a local package that the app's package.json declares with
// "file:": the sheet is the app's own, as its modules are, and not one of
// js.importmap.json.
func LocalImport(app fs.FS, url string) bool {
	content, err := fs.ReadFile(app, "package.json")
	if err != nil {
		return false
	}
	m, err := npm.ParseManifest(content)
	if err != nil {
		return false
	}
	name := PackageName(url)
	return localpkg.Local(m.Dependencies[name]) || localpkg.Local(m.DevDependencies[name])
}

// sheetEntries are the style sheets under src that PointedSheet takes, as
// entries of esbuild,
// so that a walk sees the packages' sheets they @import also when the page
// links them and no module imports them. Each has an output path of its own,
// as a sheet and a module may share a name.
func sheetEntries(appDir string) ([]api.EntryPoint, error) {
	app := os.DirFS(appDir)
	var entries []api.EntryPoint
	err := tailwind.WalkSheets(app, func(name string) error {
		if PointedSheet(app, name) {
			entries = append(entries, api.EntryPoint{
				InputPath:  filepath.Join(appDir, filepath.FromSlash(name)),
				OutputPath: fmt.Sprintf("udone-sheet-%d", len(entries)),
			})
		}
		return nil
	})
	return entries, err
}

// sheetImport resolves an @import in a style sheet of the app, the importer,
// for a walk: a sheet of a package that a bare specifier names, and a plain
// sheet of the app beside it, are followed, so that the walk sees the
// packages' sheets the app's sheets, plain or CSS modules, reach. What else
// it imports, and all a sheet Tailwind compiles imports, is left to the
// browser or Tailwind. ok is false for an importer outside appDir. With pkgDir, the
// package tree, a package that is not in it is an error.
func sheetImport(appDir, pkgDir string, packages []npm.Package, args api.OnResolveArgs) (result api.OnResolveResult, ok bool, err error) {
	rel, err := filepath.Rel(appDir, args.Importer)
	if err != nil || !filepath.IsLocal(rel) {
		return api.OnResolveResult{}, false, nil
	}
	app, name := os.DirFS(appDir), filepath.ToSlash(rel)
	external := api.OnResolveResult{Path: args.Path, External: true}
	if !PointedSheet(app, name) {
		return external, true, nil
	}
	if PackageImport(app, name, args.Path) {
		if pkgDir != "" {
			if info, err := os.Stat(filepath.Join(pkgDir, filepath.FromSlash(packageOf(args.Path, packages)))); err != nil || !info.IsDir() {
				return external, true, fmt.Errorf("%s imports %q, which is neither a file beside it nor a sheet of a locked package", name, args.Path)
			}
		}
		return api.OnResolveResult{}, true, nil // resolved as a package
	}
	if strings.HasPrefix(args.Path, ".") && !strings.ContainsAny(args.Path, "?#") {
		if local := path.Join(path.Dir(name), args.Path); fs.ValidPath(local) && PlainSheet(app, local) {
			return api.OnResolveResult{Path: filepath.Join(appDir, filepath.FromSlash(local))}, true, nil
		}
	}
	return external, true, nil
}

// Sheet points each @import in css, the style sheet name of the app, plain or
// a CSS module as compat.CSSModule compiles it,
// of a package's style sheet at url of the sheet's file, as r has it in
// Styles: a browser takes a bare specifier as a file beside the sheet. The
// sheet is otherwise as written. The error names an @import of a package's
// sheet that r does not have, which css keeps as it is.
func (r *Map) Sheet(app fs.FS, name string, css []byte, url func(file string) string) ([]byte, error) {
	var out []byte
	var errs []error
	last := 0
	for _, at := range tailwind.ImportURLs(css) {
		start, end := at[0], at[1]
		specifier := string(css[start:end])
		if !PackageImport(app, name, specifier) {
			continue
		}
		file, _, ok := r.Style(specifier)
		if !ok {
			errs = append(errs, fmt.Errorf("%s imports %q, which is neither a file beside it nor a style sheet in js.importmap.json; if it is a package's, run udone tidy", name, specifier))
			continue
		}
		out = append(append(out, css[last:start]...), url(file)...)
		last = end
	}
	return append(out, css[last:]...), errors.Join(errs...)
}
