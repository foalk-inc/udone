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

// real is the path that path stands for.
func (o *overlay) real(path string) string {
	prefix := o.modules(path)
	if prefix == "" {
		return path
	}
	if len(path) == len(prefix) {
		return o.tree
	}
	rest := path[len(prefix)+1:]
	for name, inTree := range o.jsr {
		if o.same(rest, name) || len(rest) > len(name) && rest[len(name)] == '/' && o.same(rest[:len(name)], name) {
			return o.tree + "/" + inTree + rest[len(name):]
		}
	}
	return o.tree + "/" + rest
}

// modules is the node_modules of the app or a local package that path is,
// or is in, or empty.
func (o *overlay) modules(path string) string {
	for _, root := range o.roots() {
		prefix := root + "/node_modules"
		if o.same(path, prefix) || len(path) > len(prefix) && path[len(prefix)] == '/' && o.same(path[:len(prefix)], prefix) {
			return prefix
		}
	}
	return ""
}

// roots are the app's directory and its local packages'.
func (o *overlay) roots() []string {
	return append([]string{o.app}, o.locals...)
}

func (o *overlay) same(a, b string) bool {
	if o.UseCaseSensitiveFileNames() {
		return a == b
	}
	return strings.EqualFold(a, b)
}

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
	prefix := o.modules(root)
	if prefix == "" {
		return o.FS.WalkDir(root, walkFn)
	}
	return o.FS.WalkDir(o.real(root), func(p string, d vfs.DirEntry, err error) error {
		if o.same(p, o.tree) {
			p = prefix
		} else if len(p) > len(o.tree) && p[len(o.tree)] == '/' && o.same(p[:len(o.tree)], o.tree) {
			p = prefix + p[len(o.tree):]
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
