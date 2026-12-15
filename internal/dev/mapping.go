package dev

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/tailwind"
)

// mapping keeps js.importmap.json covering what the app imports while dev runs.
// It never changes js.lock: only locked versions can appear in it.
type mapping struct {
	c          compiler
	production compiler // only for making the record
	fetcher    fetcher
	appDir     string
	cacheDir   string // empty: no cache
	pkgDir     string // empty: no cache
	lockID     string
	packages   []npm.Package
	declared   npm.Manifest
	tailwind   *tailwind.Pin
	log        *slog.Logger
	// walks keeps the walk at the start of dev, which the page waits for. A
	// walk after an edit is neither kept nor taken from it.
	walks walkCache

	mu        sync.Mutex
	refreshMu sync.Mutex
	made      importmap.Record
	// walked is what the last walk of the app saw, so that an edit that
	// imports nothing new need not walk it again. It is nil before the first
	// walk and after one that failed, when only a walk can tell.
	walked *walked
	// keeping writes the start's walk, for keep to call once dev is ready.
	keeping func() error
}

// walked is what a walk of the app saw.
type walked struct {
	entries []string
	files   map[string]bool // the files of the app it read, relative to it
}

func (m *mapping) path() string { return filepath.Join(m.appDir, "js.importmap.json") }

// load reads the record. A missing or outdated one, or one made before the
// production map existed, is left empty, so that the next refresh makes it
// again.
func (m *mapping) load() error {
	made, err := importmap.Read(m.path())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if made.Lock == m.lockID && slices.Equal(made.Plugins, m.declared.Udone.Plugins) && made.Production.Imports != nil {
		m.made = made
	}
	return nil
}

// size counts the specifiers and the hashed files of the record.
func (m *mapping) size() (imports, hashed int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.made.Imports), len(m.made.Integrity)
}

// head is what the page gets in place of <!-- importmap -->. It also warns in
// the browser console of what slows the page, since that is where one is
// looking when it is slow.
func (m *mapping) head(prefix, udone string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	head, err := m.made.Head(prefix, func(path string) string { return udone + path }, "development")
	if err != nil {
		return "", err
	}
	for _, slow := range m.made.Slow {
		message, err := json.Marshal("udone: slow import: " + slow.String()) // escapes <, so it stays inside the script
		if err != nil {
			return "", err
		}
		head += "<script>console.warn(" + string(message) + ")</script>"
	}
	return head, nil
}

func (m *mapping) loader(prefix string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.Loader(prefix, "development")
}

func (m *mapping) wrapper(specifier string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.Wrapper(specifier)
}

func (m *mapping) style(specifier string) (file, integrity string, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.Style(specifier)
}

func (m *mapping) barrel(specifier string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.BarrelModule(specifier)
}

// refresh remakes the record when the app imports something it does not cover,
// such as a name a barrel's wrapper does not export, and reports whether it did. Without a cache the packages are unpacked into a
// temporary directory that is removed again.
func (m *mapping) refresh(ctx context.Context) (updated bool, err error) {
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()
	return m.walk(ctx)
}

// edited is refresh after an edit of the app file named name, whose module,
// compiled, is code. It walks the app only if the edit can have changed
// what the record must cover.
func (m *mapping) edited(ctx context.Context, name, code string) (updated bool, err error) {
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()
	m.mu.Lock()
	made, w := m.made, m.walked
	m.mu.Unlock()
	if covers(m.appDir, &made, w, name, code) {
		return false, nil
	}
	return m.walk(ctx)
}

// covers reports whether the record still covers the app after an edit of
// the file named name, without a walk: the last walk read the file and
// succeeded, and the module imports no package, name of a barrel or file of
// the app that the record and that walk do not have. What the edit removed
// changes nothing then, unless it ends the use of a slow barrel as a whole
// (Mended), which only a walk can tell.
func covers(appDir string, made *importmap.Record, w *walked, name, code string) bool {
	if w == nil || !w.files[name] || slices.ContainsFunc(made.Slow, func(s importmap.Slow) bool { return s.App != "" }) {
		return false
	}
	entries, err := importmap.Entries(appDir)
	if err != nil || !slices.Equal(entries, w.entries) {
		return false
	}
	module, err := importmap.ReadModule(appDir, name, code)
	if err != nil || !made.Covers(module) {
		return false
	}
	for _, file := range module.Files {
		if !w.files[file] {
			return false
		}
	}
	return present(appDir, w.files)
}

// present reports whether the files, relative to appDir, are all still
// there, since the walk would fail at an import of one that is gone.
func present(appDir string, files map[string]bool) bool {
	listed := map[string]map[string]bool{} // the names in each directory
	for file := range files {
		dir, base := path.Split(file)
		names, ok := listed[dir]
		if !ok {
			entries, err := os.ReadDir(filepath.Join(appDir, filepath.FromSlash(dir)))
			if err != nil {
				return false
			}
			names = make(map[string]bool, len(entries))
			for _, e := range entries {
				names[e.Name()] = true
			}
			listed[dir] = names
		}
		if !names[base] {
			return false
		}
	}
	return true
}

// walk is refresh with refreshMu held (without holding mu across I/O).
func (m *mapping) walk(ctx context.Context) (updated bool, err error) {
	m.mu.Lock()
	m.walked = nil
	cur := m.made
	m.mu.Unlock()

	entries, err := importmap.Entries(m.appDir)
	if err != nil {
		return false, err
	}
	walks := m.walks
	m.walks = walkCache{}
	loading := time.Now()
	app, keep := walks.load(m.appDir, m.lockID, entries)
	if app != nil {
		m.log.Debug("walk taken from the last start", "took", time.Since(loading).Round(time.Microsecond))
	} else if app, err = importmap.WalkApp(ctx, m.c, m.appDir, entries); err != nil {
		return false, err
	}
	defer func() {
		if err == nil {
			m.mu.Lock()
			m.walked = &walked{entries: entries, files: app.Files}
			m.mu.Unlock()
			// Whether or not the record was made again: the next start checks
			// the walk against the record it finds.
			if keep != nil && walks.holds(m.appDir, app) {
				keep.App = app
				m.keeping = func() error { return walks.save(keep) }
			}
		}
	}()
	var missing []string
	for specifier := range app.Imports {
		if _, ok := cur.Imports[specifier]; !ok {
			if name := importmap.PackageName(specifier); !m.declared.Declares(name) && !importmap.Provided(m.declared.Udone.Plugins, specifier) {
				return false, fmt.Errorf("%q: %s is not in package.json; run tidy and restart dev", specifier, name)
			}
			missing = append(missing, specifier)
		}
	}
	missing = append(missing, cur.Stale(app)...)
	missing = append(missing, cur.Mended(app)...)
	if len(missing) == 0 {
		return false, nil
	}

	start := time.Now()
	cacheDir, pkgDir := m.cacheDir, m.pkgDir
	if cacheDir == "" {
		temp, err := os.MkdirTemp("", "udone-*")
		if err != nil {
			return false, err
		}
		defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
		cacheDir, pkgDir = temp, filepath.Join(temp, "tree")
	}
	if err := m.fetcher.Fetch(ctx, cacheDir, pkgDir, m.packages); err != nil {
		return false, err
	}
	made, err := importmap.Make(ctx, m.c, m.production, m.appDir, pkgDir, m.packages, m.declared.Udone.Plugins)
	if err != nil {
		return false, err
	}
	made.Lock, made.Tailwind = m.lockID, m.tailwind
	if _, err := importmap.Write(m.path(), made); err != nil {
		return false, err
	}
	m.mu.Lock()
	m.made = *made
	m.mu.Unlock()
	m.log.Info("import map updated", "for", strings.Join(missing, ", "), "took", time.Since(start).Round(time.Millisecond))
	m.warnMade(made)
	return true, nil
}

// keep writes the walk at the start of dev for the next start, if it may be
// kept. It is not called while the start's refresh runs.
func (m *mapping) keep() {
	if m.keeping == nil {
		return
	}
	start := time.Now()
	if err := m.keeping(); err != nil {
		m.log.Debug("walk not kept", "err", err)
	} else {
		m.log.Debug("walk kept for the next start", "took", time.Since(start).Round(time.Microsecond))
	}
}

// warn logs what in the record makes the page slow.
func (m *mapping) warn() {
	m.mu.Lock()
	made := m.made
	m.mu.Unlock()
	m.warnMade(&made)
}

func (m *mapping) warnMade(made *importmap.Record) {
	for _, slow := range made.Slow {
		m.log.Warn("slow import: " + slow.String())
	}
}
