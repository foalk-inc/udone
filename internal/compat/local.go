package compat

import (
	"path/filepath"

	"github.com/foalk-inc/udone/internal/localpkg"
)

// Name is the name udone gives file, a path on disk, if it is of the app at
// appDir or of one of its local packages: relative to the app, with
// slashes, or below localpkg.Prefix. It is the file's path in dev's URLs.
func Name(appDir string, packages []localpkg.Package, file string) (string, bool) {
	if name, ok := localpkg.Name(packages, file); ok {
		return name, true
	}
	rel, err := filepath.Rel(appDir, file)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// File is the path on disk of the file that name, as Name gives it, names.
func File(appDir string, packages []localpkg.Package, name string) string {
	if file, ok := localpkg.File(packages, name); ok {
		return file
	}
	return filepath.Join(appDir, filepath.FromSlash(name))
}
