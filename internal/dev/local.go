package dev

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/localpkg"
)

// appFS is the app's files, and below localpkg.Prefix those of its local
// packages, by the names compat.Name gives them, as the page's URLs have
// them. Of a local package, what compat.HiddenAppPath hides of the app is
// not there, such as its package.json, nor anything in a node_modules.
type appFS struct {
	app    fs.FS
	locals map[string]fs.FS // each package's files, by its name
}

var _ fs.FS = appFS{}

func (a appFS) Open(name string) (fs.File, error) {
	fsys, rel, ok := a.which(name)
	if !ok {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return fsys.Open(rel)
}

// which is the file system that holds the file named name, and its name
// there.
func (a appFS) which(name string) (fs.FS, string, bool) {
	rest, ok := strings.CutPrefix(name, localpkg.Prefix)
	if !ok || !fs.ValidPath(name) {
		return a.app, name, true
	}
	for pkg, fsys := range a.locals {
		if rest == pkg {
			return fsys, ".", true
		}
		if rel, ok := strings.CutPrefix(rest, pkg+"/"); ok && !compat.HiddenAppPath(rel) && !slices.Contains(strings.Split(rel, "/"), "node_modules") {
			return fsys, rel, true
		}
	}
	return nil, "", false
}

// isLocal reports whether the file named name is a local package's.
func isLocal(name string) bool {
	return strings.HasPrefix(name, localpkg.Prefix)
}
