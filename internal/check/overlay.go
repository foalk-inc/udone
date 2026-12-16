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
// app's node_modules served from the package tree, and with files that exist
// only in memory. It writes nothing.
type overlay struct {
	vfs.FS
	app, tree string
	files     map[string]string // by path
}

var _ vfs.FS = (*overlay)(nil)

var errReadOnly = errors.New("udone check writes nothing")

// real is the path that path stands for, or ("", false) when path is under
// the app's node_modules and there is no package tree.
func (o *overlay) real(path string) (string, bool) {
	prefix := o.app + "/node_modules"
	if o.same(path, prefix) {
		if o.tree == "" {
			return "", false
		}
		return o.tree, true
	}
	if len(path) > len(prefix) && path[len(prefix)] == '/' && o.same(path[:len(prefix)], prefix) {
		if o.tree == "" {
			return "", false
		}
		return o.tree + path[len(prefix):], true
	}
	return path, true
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
	p, ok := o.real(path)
	if !ok {
		return false
	}
	return o.FS.FileExists(p)
}

func (o *overlay) ReadFile(path string) (string, bool) {
	if content, ok := o.memory(path); ok {
		return content, true
	}
	p, ok := o.real(path)
	if !ok {
		return "", false
	}
	return o.FS.ReadFile(p)
}

func (o *overlay) DirectoryExists(path string) bool {
	p, ok := o.real(path)
	if !ok {
		return false
	}
	return o.FS.DirectoryExists(p)
}

func (o *overlay) Stat(path string) vfs.FileInfo {
	if content, ok := o.memory(path); ok {
		return memoryFileInfo{name: stdpath.Base(path), size: int64(len(content))}
	}
	p, ok := o.real(path)
	if !ok {
		return nil
	}
	return o.FS.Stat(p)
}

func (o *overlay) GetAccessibleEntries(path string) vfs.Entries {
	p, ok := o.real(path)
	if !ok {
		return vfs.Entries{}
	}
	entries := o.FS.GetAccessibleEntries(p)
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
		if o.tree != "" && o.FS.DirectoryExists(o.tree) && !slices.Contains(entries.Directories, "node_modules") {
			entries.Directories = append(entries.Directories, "node_modules")
		}
	}
	return entries
}

func (o *overlay) WalkDir(root string, walkFn vfs.WalkDirFunc) error {
	realRoot, ok := o.real(root)
	if !ok {
		if err := walkFn(root, nil, &fs.PathError{Op: "open", Path: root, Err: fs.ErrNotExist}); err != fs.SkipDir && err != fs.SkipAll {
			return err
		}
		return nil
	}
	if realRoot == root {
		return o.FS.WalkDir(root, walkFn)
	}
	return o.FS.WalkDir(realRoot, func(p string, d vfs.DirEntry, err error) error {
		if o.same(p, o.tree) {
			p = o.app + "/node_modules"
		} else if len(p) > len(o.tree) && p[len(o.tree)] == '/' && o.same(p[:len(o.tree)], o.tree) {
			p = o.app + "/node_modules" + p[len(o.tree):]
		}
		return walkFn(p, d, err)
	})
}

type memoryFileInfo struct {
	name string
	size int64
}

var _ vfs.FileInfo = memoryFileInfo{}

func (m memoryFileInfo) Name() string       { return m.name }
func (m memoryFileInfo) Size() int64        { return m.size }
func (m memoryFileInfo) Mode() fs.FileMode  { return 0o444 }
func (m memoryFileInfo) ModTime() time.Time { return time.Time{} }
func (m memoryFileInfo) IsDir() bool        { return false }
func (m memoryFileInfo) Sys() any           { return nil }

// Realpath leaves a path below the app's node_modules as it is. Were the app
// to have a node_modules of its own, such as pnpm's of links, the real one
// would lead out of the package tree.
func (o *overlay) Realpath(path string) string {
	if p, ok := o.real(path); !ok || p != path {
		return path
	}
	return o.FS.Realpath(path)
}

func (o *overlay) WriteFile(string, string) error             { return errReadOnly }
func (o *overlay) AppendFile(string, string) error            { return errReadOnly }
func (o *overlay) Remove(string) error                        { return errReadOnly }
func (o *overlay) Chtimes(string, time.Time, time.Time) error { return errReadOnly }
