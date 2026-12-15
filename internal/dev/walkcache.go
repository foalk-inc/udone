package dev

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/foalk-inc/udone/internal/files"
	"github.com/foalk-inc/udone/internal/importmap"
)

// walkCache keeps the last walk of the app in a file, with what it depended
// on as it was then, so that dev can start without walking the app again
// when none of it has changed. Key says what else the walk depends on, as
// the compiler that compiled the modules; a walk kept with another key is
// not used. A zero walkCache keeps nothing.
type walkCache struct {
	path string
	key  string
}

// walkFormat is the version of the file's format.
const walkFormat = 1

// racyWindow is how close to the start of a walk a change may be for the walk
// not to be kept: a file written that soon may have changed after the walk
// read it, with a time that does not tell, as on a file system that keeps
// whole seconds, or even seconds as FAT does.
const racyWindow = 3 * time.Second

// configNames are the files of a folder that the walk reads by name: esbuild
// looks for package.json and tsconfig.json in the folder of each module and
// above, and udone reads the app's own files.
var configNames = []string{"package.json", "tsconfig.json", "jsconfig.json", "node_modules", "index.html", "js.lock", "js.importmap.json"}

type keptWalk struct {
	Format  int
	Key     string
	AppDir  string
	Entries []string
	App     *importmap.App
	Folders []folder
}

// folder is a folder as the walk's result depends on it: its entries, each
// with its kind, and the size and modification time of the files the walk
// read. Of a folder above all the app's (partial), only what esbuild reads by
// name, and the next folder down.
type folder struct {
	Path    string
	Partial bool    `json:",omitempty"`
	Missing bool    `json:",omitempty"` // it could not be listed, as one that does not exist
	Entries []entry `json:",omitempty"`
}

type entry struct {
	Name string
	Type fs.FileMode
	Link string `json:",omitempty"` // where a link points
	Size int64  `json:",omitempty"`
	Mod  int64  `json:",omitempty"` // in nanoseconds since 1970
}

// load returns the kept walk of the app at appDir with entries, if nothing
// it depended on has changed since, or nil.
func (c walkCache) load(appDir string, entries []string) *importmap.App {
	if c.path == "" {
		return nil
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil
	}
	var kept keptWalk
	if err := json.Unmarshal(data, &kept); err != nil || kept.Format != walkFormat || kept.Key != c.key ||
		kept.AppDir != appDir || !slices.Equal(kept.Entries, entries) || kept.App == nil {
		return nil
	}
	tracked, paths := trackedFiles(kept.App), folderPaths(kept.Folders)
	for _, f := range kept.Folders {
		now, err := listFolder(f.Path, f.Partial, tracked, paths)
		if err != nil || !now.equal(f) {
			return nil
		}
	}
	return kept.App
}

// above lists the folders above appDir as a walk that starts now keeps
// them, unless they hold a folder of the walk beside the app's: they
// change for many reasons besides the app, and so are checked against this
// listing rather than by their time.
func (c walkCache) above(appDir string) map[string]folder {
	if c.path == "" {
		return nil
	}
	appDir = filepath.Clean(appDir)
	paths := map[string]bool{appDir: true}
	for dir := appDir; filepath.Dir(dir) != dir; {
		dir = filepath.Dir(dir)
		paths[dir] = true
	}
	listed := make(map[string]folder, len(paths))
	for dir := range paths {
		if dir != appDir {
			if f, err := listFolder(dir, true, nil, paths); err == nil {
				listed[dir] = f
			}
		}
	}
	return listed
}

// save keeps app, the walk of the app at appDir from entries that started
// at start, unless a file or folder it depends on may have changed after it
// read it: a folder above the app's, unless it is listed as before, of
// above; another, unless the times of the folder and of the files it keeps
// are before start, by racyWindow.
func (c walkCache) save(appDir string, entries []string, app *importmap.App, start time.Time, above map[string]folder) (bool, error) {
	if c.path == "" || app.Opaque {
		return false, nil
	}
	tracked := trackedFiles(app)
	folders := walkFolders(appDir, app)
	paths := folderPaths(folders)
	racy := start.Add(-racyWindow)
	for i, f := range folders {
		before, listedBefore := above[f.Path]
		// A folder's time moves when an entry is added, removed or renamed.
		if !f.Partial || !listedBefore {
			if info, err := os.Stat(f.Path); err == nil && !info.ModTime().Before(racy) {
				return false, nil
			}
		}
		listed, err := listFolder(f.Path, f.Partial, tracked, paths)
		if err != nil {
			return false, err
		}
		if f.Partial && listedBefore {
			if !listed.equal(before) {
				return false, nil
			}
		} else {
			for _, e := range listed.Entries {
				if e.Mod != 0 && !time.Unix(0, e.Mod).Before(racy) {
					return false, nil
				}
			}
		}
		folders[i] = listed
	}
	for _, file := range app.Read {
		// Each must be a plain file that the listing of its folder has, by
		// its name exactly.
		if !tracked[file].found {
			return false, nil
		}
	}
	data, err := json.Marshal(keptWalk{Format: walkFormat, Key: c.key, AppDir: appDir, Entries: entries, App: app, Folders: folders})
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return false, err
	}
	_, err = files.Replace(c.path, data)
	return err == nil, err
}

type trackedFile struct{ found bool }

// trackedFiles are the files the walk read, by full path.
func trackedFiles(app *importmap.App) map[string]*trackedFile {
	tracked := make(map[string]*trackedFile, len(app.Read))
	for _, file := range app.Read {
		tracked[file] = &trackedFile{}
	}
	return tracked
}

// walkFolders are the folders the walk of app depends on: those of its files
// and the folders its imports name, and the folders above them. Those above
// the lowest folder that holds all of them and the app are partial.
func walkFolders(appDir string, app *importmap.App) []folder {
	appDir = filepath.Clean(appDir)
	paths := map[string]bool{}
	low := appDir
	add := func(dir string) {
		low = common(low, dir)
		for {
			if paths[dir] {
				return
			}
			paths[dir] = true
			parent := filepath.Dir(dir)
			if parent == dir {
				return
			}
			dir = parent
		}
	}
	add(appDir)
	for _, file := range app.Read {
		add(filepath.Dir(file))
	}
	for _, dir := range app.Looked {
		add(dir)
	}
	folders := make([]folder, 0, len(paths))
	for _, dir := range slices.Sorted(func(yield func(string) bool) {
		for dir := range paths {
			if !yield(dir) {
				return
			}
		}
	}) {
		folders = append(folders, folder{Path: dir, Partial: !within(low, dir)})
	}
	return folders
}

// common is the lowest folder that holds both a and b.
func common(a, b string) string {
	for !within(a, b) {
		parent := filepath.Dir(a)
		if parent == a {
			return a
		}
		a = parent
	}
	return a
}

// within reports whether dir is base or below it.
func within(base, dir string) bool {
	rel, err := filepath.Rel(base, dir)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

func folderPaths(folders []folder) map[string]bool {
	paths := make(map[string]bool, len(folders))
	for _, f := range folders {
		paths[f.Path] = true
	}
	return paths
}

// listFolder lists dir as folder keeps it. The files of tracked it holds are
// marked found. Of a partial folder, it keeps only the names esbuild reads and
// the folders of paths.
func listFolder(dir string, partial bool, tracked map[string]*trackedFile, paths map[string]bool) (folder, error) {
	f := folder{Path: dir, Partial: partial}
	listed, err := os.ReadDir(dir)
	if err != nil {
		f.Missing = true // as a folder that is not there, or a file
		return f, nil
	}
	for _, d := range listed {
		name := d.Name()
		path := filepath.Join(dir, name)
		t, track := tracked[path]
		if partial && !slices.Contains(configNames, name) && !paths[path] {
			continue
		}
		e := entry{Name: name, Type: d.Type()}
		switch {
		case d.Type()&fs.ModeSymlink != 0 || d.Type()&fs.ModeIrregular != 0:
			// A link, or a Windows junction: where it points.
			if e.Link, err = os.Readlink(path); err != nil {
				return f, err
			}
		case d.Type().IsRegular() && (track || slices.Contains(configNames, name)):
			info, err := d.Info()
			if err != nil {
				return f, err
			}
			e.Size, e.Mod = info.Size(), info.ModTime().UnixNano()
			if track {
				t.found = true
			}
		}
		f.Entries = append(f.Entries, e)
	}
	return f, nil
}

func (f folder) equal(g folder) bool {
	return f.Path == g.Path && f.Partial == g.Partial && f.Missing == g.Missing && slices.Equal(f.Entries, g.Entries)
}
