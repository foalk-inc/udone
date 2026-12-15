package dev

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// keptMapping is testMapping that keeps its walk in a cache of its own,
// with main.tsx as given and the other files of the app added.
func keptMapping(t *testing.T, main string, files map[string]string) *mapping {
	t.Helper()
	m, _ := testMapping(t, main)
	for name, content := range files {
		apptest.Write(t, filepath.Join(m.appDir, filepath.FromSlash(name)), content)
	}
	m.walks = walkCache{path: filepath.Join(t.TempDir(), "walk.json"), key: "udone 1"}
	return m
}

// age sets the times of dir and of all below it back by an hour, as for an
// app last edited well before dev starts.
func age(t *testing.T, dir string) {
	t.Helper()
	old := time.Now().Add(-time.Hour)
	require.NoError(t, filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return os.Chtimes(path, old, old)
	}))
}

// start is a start of dev with m's app, cache and record as m left them. It
// reports whether it walked the app.
func start(t *testing.T, ctx context.Context, m *mapping) bool {
	t.Helper()
	walked, err := startErr(ctx, m)
	require.NoError(t, err)
	return walked
}

func startErr(ctx context.Context, m *mapping) (bool, error) {
	counted := &fakeCompiler{c: m.c}
	next := &mapping{
		c: counted, production: m.production, fetcher: m.fetcher, log: m.log, appDir: m.appDir, lockID: m.lockID,
		packages: m.packages, declared: m.declared, walks: m.walks,
	}
	if err := next.load(); err != nil {
		return false, err
	}
	_, err := next.refresh(ctx)
	return counted.compiled.Load() > 0, err
}

// kept starts dev on m's app until it keeps its walk: the first start makes
// the record, the second walks the app again and keeps the walk.
func kept(t *testing.T, ctx context.Context, m *mapping) {
	t.Helper()
	age(t, m.appDir)
	require.True(t, start(t, ctx, m))
	age(t, m.appDir) // the record the first start wrote
	require.True(t, start(t, ctx, m))
	require.FileExists(t, m.walks.path, "the walk is kept")
}

func TestMapping_Refresh_KeptWalk(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	main := importsGreet + `import "./a";`
	files := map[string]string{"src/a.js": `export const a = 1;`, "src/other.ts": `export const o = 1;`}
	tests := map[string]struct {
		change func(t *testing.T, m *mapping)
		walks  bool
	}{
		"nothing changed": {change: func(*testing.T, *mapping) {}},
		"a file it read is edited": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, filepath.Join(m.appDir, "src", "a.js"), `export const a = 2;`)
		}, walks: true},
		"a file it read is edited, to the same size and an older time": {change: func(t *testing.T, m *mapping) {
			name := filepath.Join(m.appDir, "src", "a.js")
			apptest.Write(t, name, `export const b = 1;`)
			older := time.Now().Add(-2 * time.Hour)
			require.NoError(t, os.Chtimes(name, older, older))
		}, walks: true},
		"a file the import may now mean is added": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, filepath.Join(m.appDir, "src", "a.ts"), `export const a = 3;`)
		}, walks: true},
		"index.html is edited": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, filepath.Join(m.appDir, "index.html"), `<script type="module" src="/src/main.tsx"></script><p>edited</p>`)
		}, walks: true},
		"a package.json appears above the app": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, filepath.Join(filepath.Dir(m.appDir), "package.json"), `{"name":"above"}`)
		}, walks: true},
		"another udone": {change: func(_ *testing.T, m *mapping) {
			m.walks.key = "udone 2"
		}, walks: true},
		"a file is added beside the app's": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, filepath.Join(m.appDir, "README.md"), `# app`)
		}, walks: true},
		"a file it did not read is edited": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, filepath.Join(m.appDir, "src", "other.ts"), `export const o = 2;`)
		}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := keptMapping(t, main, files)
			kept(t, ctx, m)
			tt.change(t, m)

			walked := start(t, ctx, m)

			assert.Equal(t, tt.walks, walked, "whether the app was walked")
		})
	}
}

func TestMapping_Refresh_KeptWalk_ImportOfNothing(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m := keptMapping(t, importsGreet, map[string]string{"later/notes.txt": "x.js is to come"})
	require.True(t, start(t, ctx, m)) // makes the record
	// An import() that handles its own failure, of a folder no file of the
	// app is in.
	apptest.Write(t, filepath.Join(m.appDir, "src", "main.tsx"), importsGreet+`try { await import("../later/x.js"); } catch {}`)
	age(t, m.appDir)
	require.True(t, start(t, ctx, m))
	require.FileExists(t, m.walks.path, "the walk is kept")
	apptest.Write(t, filepath.Join(m.appDir, "later", "x.js"), `import "nope";`)

	walked, err := startErr(ctx, m)

	assert.True(t, walked, "the import now means a file, which only a walk reads")
	assert.ErrorContains(t, err, "nope is not in package.json", "as a walk finds it")
}

func TestMapping_Refresh_KeptWalk_Racy(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m := keptMapping(t, importsGreet, nil)
	require.True(t, start(t, ctx, m)) // makes the record
	age(t, m.appDir)
	apptest.Write(t, filepath.Join(m.appDir, "src", "main.tsx"), importsGreet+"\n") // just before dev starts

	require.True(t, start(t, ctx, m))
	walked := start(t, ctx, m)

	assert.True(t, walked, "a walk that may have read a file before its last change is not kept")
	assert.NoFileExists(t, m.walks.path)
}

func TestMapping_Refresh_KeptWalk_Imports(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m := keptMapping(t, importsGreet, nil)
	kept(t, ctx, m)

	next := &mapping{
		c: m.c, production: m.production, fetcher: m.fetcher, log: m.log, appDir: m.appDir, lockID: m.lockID,
		packages: m.packages, declared: m.declared, walks: m.walks,
	}
	require.NoError(t, next.load())
	updated, err := next.refresh(ctx)

	require.NoError(t, err)
	assert.False(t, updated)
	assert.Equal(t, map[string]bool{"src/main.tsx": true}, next.walked.files, "what the kept walk read, as a walk gives it")
	assert.Equal(t, map[string]string{"greet": "greet@1.0.0/dev.js"}, next.made.Imports)
}
