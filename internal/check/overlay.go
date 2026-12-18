package check

import (
	"errors"
	"io/fs"
	stdpath "path"
	"slices"
	"strings"
	"time"

	"github.com/foalk-inc/udone/internal/tsgo/vfs"
)

// overlay is the file system the compiler sees: the real one, but with the
// app's node_modules, and those of its local packages, served from the
// package tree, and with files that exist only in memory. It writes nothing.
type overlay struct {
	vfs.FS
	app, tree string
	// locals are the directories of the app's local packages, whose modules
	// import packages as the app's do.
	locals []string
	// jsr maps the name a JSR package is imported by to that of its package
	// in the tree, which node_modules has under both.
	jsr   map[string]string
	files map[string]string // by path
}

var _ vfs.FS = (*overlay)(nil)

var errReadOnly = errors.New("udone check writes nothing")

// real is the path that path stands for: in the package tree, for a path in
// the app's node_modules, or path itself. Without a package tree, the app's
// node_modules is its own.
func (o *overlay) real(path string) string {
	if o.tree == "" {
		return path
	}
	prefix := o.modules(path)
	if prefix == "" {
		return path
	}
	rest, _ := o.within(path, prefix)
	for name, inTree := range o.jsr {
		if r, ok := o.within(strings.TrimPrefix(rest, "/"), name); ok {
			return o.tree + "/" + inTree + r
		}
	}
	return o.tree + rest
}

// modules is the node_modules of the app or a local package that path is,
// or is in, or empty.
func (o *overlay) modules(path string) string {
	for _, root := range o.roots() {
		if _, ok := o.within(path, root+"/node_modules"); ok {
			return root + "/node_modules"
		}
	}
	return ""
}

// roots are the app's directory and its local packages'.
func (o *overlay) roots() []string {
	return append([]string{o.app}, o.locals...)
}

// virtual is the path in the app's node_modules that path in the package
// tree stands in for, the reverse of real, or path itself. A JSR package's
// file is under the name the app imports it by.
func (o *overlay) virtual(path string) string {
	if o.tree == "" {
		return path
	}
	rest, ok := o.within(path, o.tree)
	if !ok {
		return path
	}
	for name, inTree := range o.jsr {
		if r, ok := o.within(strings.TrimPrefix(rest, "/"), inTree); ok {
			return o.app + "/node_modules/" + name + r
		}
	}
	return o.app + "/node_modules" + rest
}

// within is what follows dir in path, from its slash on, or empty for dir
// itself, if path is dir or below it.
func (o *overlay) within(path, dir string) (string, bool) {
	if len(path) < len(dir) || !o.same(path[:len(dir)], dir) {
		return "", false
	}
	if rest := path[len(dir):]; rest == "" || rest[0] == '/' {
		return rest, true
	}
	return "", false
}

// same reports whether a and b name the same file, as the file system
// compares names.
func (o *overlay) same(a, b string) bool {
	if o.UseCaseSensitiveFileNames() {
		return a == b
	}
	return strings.EqualFold(a, b)
}

// memory is the content of the file at path, if it is one in memory.
func (o *overlay) memory(path string) (string, bool) {
	for name, content := range o.files {
		if o.same(name, path) {
			return content, true
		}
	}
	return "", false
}

func (o *overlay) FileExists(path string) bool {
	if _, ok := o.memory(path); ok {
		return true
	}
	return o.FS.FileExists(o.real(path))
}

func (o *overlay) ReadFile(path string) (string, bool) {
	if content, ok := o.memory(path); ok {
		return content, true
	}
	return o.FS.ReadFile(o.real(path))
}

func (o *overlay) DirectoryExists(path string) bool { return o.FS.DirectoryExists(o.real(path)) }

func (o *overlay) Stat(path string) vfs.FileInfo {
	if content, ok := o.memory(path); ok {
		return memoryFileInfo{name: stdpath.Base(path), size: int64(len(content))}
	}
	return o.FS.Stat(o.real(path))
}

func (o *overlay) GetAccessibleEntries(path string) vfs.Entries {
	entries := o.FS.GetAccessibleEntries(o.real(path))
	if o.same(path, o.app) {
		for name := range o.files {
			dir := stdpath.Dir(name)
			if o.same(dir, o.app) {
				base := stdpath.Base(name)
				if !slices.Contains(entries.Files, base) {
					entries.Files = append(entries.Files, base)
				}
			}
		}
	}
	if slices.ContainsFunc(o.roots(), func(root string) bool { return o.same(path, root) }) &&
		o.tree != "" && o.FS.DirectoryExists(o.tree) && !slices.Contains(entries.Directories, "node_modules") {
		entries.Directories = append(entries.Directories, "node_modules")
	}
	return entries
}

func (o *overlay) WalkDir(root string, walkFn vfs.WalkDirFunc) error {
	realRoot := o.real(root)
	if realRoot == root {
		return o.FS.WalkDir(root, walkFn)
	}
	prefix := o.modules(root)
	return o.FS.WalkDir(realRoot, func(p string, d vfs.DirEntry, err error) error {
		if rest, ok := o.within(p, o.tree); ok {
			p = prefix + rest
		}
		return walkFn(p, d, err)
	})
}

type memoryFileInfo struct {
	name string
	size int64
}

func (m memoryFileInfo) Name() string       { return m.name }
func (m memoryFileInfo) Size() int64        { return m.size }
func (m memoryFileInfo) Mode() fs.FileMode  { return 0o444 }
func (m memoryFileInfo) ModTime() time.Time { return time.Time{} }
func (m memoryFileInfo) IsDir() bool        { return false }
func (m memoryFileInfo) Sys() any           { return nil }

// Realpath leaves a path below the app's node_modules, or a local
// package's, as it is. Were the app
// to have a node_modules of its own, such as pnpm's of links, the real one
// would lead out of the package tree.
func (o *overlay) Realpath(path string) string {
	if o.real(path) != path {
		return path
	}
	return o.FS.Realpath(path)
}

func (o *overlay) WriteFile(string, string) error             { return errReadOnly }
func (o *overlay) AppendFile(string, string) error            { return errReadOnly }
func (o *overlay) Remove(string) error                        { return errReadOnly }
func (o *overlay) Chtimes(string, time.Time, time.Time) error { return errReadOnly }
