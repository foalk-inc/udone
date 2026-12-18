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
	m.walks = walkCache{path: filepath.Join(t.TempDir(), "walks", "walk.json"), key: "udone 1"}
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

// start is a start of dev with m's app, cache and record as m left them,
// until dev is ready and has kept its walk. It reports whether it walked the
// app.
func start(t *testing.T, ctx context.Context, m *mapping) bool {
	t.Helper()
	counted := &fakeCompiler{c: m.c}
	next := &mapping{
		c: counted, production: m.production, fetcher: m.fetcher, log: m.log, appDir: m.appDir, lockID: m.lockID,
		packages: m.packages, declared: m.declared, walks: m.walks,
	}
	require.NoError(t, next.load())
	_, err := next.refresh(ctx)
	require.NoError(t, err)
	next.keep()
	return counted.compiled.Load() > 0
}

// kept starts dev on m's app, last edited well before, so that it keeps its
// walk.
func kept(t *testing.T, ctx context.Context, m *mapping) {
	t.Helper()
	age(t, m.appDir)
	require.True(t, start(t, ctx, m))
	require.FileExists(t, m.walks.path, "the walk is kept")
}

func TestMapping_Refresh_KeptWalk(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	main := importsGreet + `import "./a";`
	files := map[string]string{"src/a.js": `export const a = 1;`, "src/other.ts": `export const o = 1;`}
	at := func(m *mapping, name string) string { return filepath.Join(m.appDir, filepath.FromSlash(name)) }
	tests := map[string]struct {
		change func(t *testing.T, m *mapping)
		walks  bool
	}{
		"nothing changed": {change: func(*testing.T, *mapping) {}},
		"a file is edited": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "src/a.js"), `export const a = 2;`)
		}, walks: true},
		"a file is edited, to the same size and an older time": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "src/a.js"), `export const b = 1;`)
			older := time.Now().Add(-2 * time.Hour)
			require.NoError(t, os.Chtimes(at(m, "src/a.js"), older, older))
		}, walks: true},
		"a file it did not read is edited": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "src/other.ts"), `export const o = 2;`)
		}, walks: true},
		"a file is added": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "src/a.ts"), `export const a = 3;`)
		}, walks: true},
		"a file is removed": {change: func(t *testing.T, m *mapping) {
			require.NoError(t, os.Remove(at(m, "src/other.ts")))
		}, walks: true},
		"a file is renamed": {change: func(t *testing.T, m *mapping) {
			require.NoError(t, os.Rename(at(m, "src/other.ts"), at(m, "src/renamed.ts")))
		}, walks: true},
		"a folder is added": {change: func(t *testing.T, m *mapping) {
			require.NoError(t, os.Mkdir(at(m, "src/later"), 0o755))
		}, walks: true},
		"package.json is edited": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "package.json"), `{"name":"app"}`)
		}, walks: true},
		"another udone": {change: func(_ *testing.T, m *mapping) {
			m.walks.key = "udone 2"
		}, walks: true},
		"index.html is edited, not its scripts": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "index.html"), `<script type="module" src="/src/main.tsx"></script><p>edited</p>`)
		}},
		"js.lock is written": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "js.lock"), `{}`)
		}},
		"a file in node_modules is added": {change: func(t *testing.T, m *mapping) {
			apptest.Write(t, at(m, "node_modules/x/index.js"), `export {};`)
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

func TestMapping_Refresh_KeptWalk_Racy(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m := keptMapping(t, importsGreet, map[string]string{"src/other.ts": `export const o = 1;`})
	age(t, m.appDir)
	apptest.Write(t, filepath.Join(m.appDir, "src", "other.ts"), `export const o = 2;`) // just before dev starts

	require.True(t, start(t, ctx, m))

	assert.NoFileExists(t, m.walks.path, "a walk that may have missed a change is not kept")
}

func TestMapping_Refresh_KeptWalk_OutsideApp(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m := keptMapping(t, importsGreet+`import "../../outside.js";`, nil)
	apptest.Write(t, filepath.Join(filepath.Dir(m.appDir), "outside.js"), `export const o = 1;`)
	age(t, filepath.Dir(m.appDir))

	require.True(t, start(t, ctx, m))

	assert.NoFileExists(t, m.walks.path, "a walk that read a file outside the app is not kept")
}

func TestMapping_Refresh_KeptWalk_LocalPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		change func(t *testing.T, client string)
		walks  bool
	}{
		"nothing changed": {change: func(*testing.T, string) {}},
		"a file of the package is edited": {change: func(t *testing.T, client string) {
			apptest.Write(t, filepath.Join(client, "mark.ts"), `export const mark = "?";`)
		}, walks: true},
		"its package.json is edited": {change: func(t *testing.T, client string) {
			apptest.Write(t, filepath.Join(client, "package.json"), `{"exports": {".": "./mod.ts", "./mark": "./mark.ts"}}`)
		}, walks: true},
		"a file in its node_modules is added": {change: func(t *testing.T, client string) {
			apptest.Write(t, filepath.Join(client, "node_modules", "y", "i.js"), ``)
		}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := keptMapping(t, importsGreet, nil)
			m.appDir = localRepo(t)
			m.declared.Dependencies["@acme/client"] = "file:../client"
			client := filepath.Join(filepath.Dir(m.appDir), "client")
			age(t, client)
			kept(t, ctx, m)
			tt.change(t, client)

			walked := start(t, ctx, m)

			assert.Equal(t, tt.walks, walked, "whether the app was walked")
		})
	}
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
