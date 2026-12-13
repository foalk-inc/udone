package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/wasm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompilerFor(t *testing.T) {
	h := &wasm.Helper{}
	tests := map[string]struct {
		deps       map[string]string
		plugins    []string
		production bool
		want       compiler
		wantErr    string
	}{
		"solid":             {plugins: []string{"solid"}, want: h},
		"solid, production": {plugins: []string{"solid"}, production: true, want: h.Production()},
		"react":             {plugins: []string{"react"}, want: jsx.Compiler{ImportSource: "react"}},
		"react, production": {plugins: []string{"react"}, production: true, want: jsx.Compiler{ImportSource: "react", Production: true}},
		"preact":            {plugins: []string{"preact", "preact-compat"}, want: jsx.Compiler{ImportSource: "preact"}},
		"hono":              {plugins: []string{"hono"}, want: jsx.Compiler{ImportSource: "hono/jsx/dom"}},
		"none":              {want: jsx.Compiler{}},
		"none, production":  {production: true, want: jsx.Compiler{Production: true}},
		"declared, not a plugin": {
			deps: map[string]string{"react": "^19", "hono": "^5"}, want: jsx.Compiler{},
		},
		"react-refresh": {
			plugins: []string{"commonjs", "react", "react-refresh"},
			want:    jsx.Compiler{ImportSource: "react", Refresh: true},
		},
		"react-refresh, production": {
			plugins: []string{"commonjs", "react", "react-refresh"}, production: true,
			want: jsx.Compiler{ImportSource: "react", Production: true},
		},
		"two runtimes": {plugins: []string{"react", "solid"}, wantErr: "more than one runtime"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := npm.Manifest{Dependencies: tt.deps}
			m.Udone.Plugins = tt.plugins
			got, err := compilerFor(m, h, tt.production)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParse(t *testing.T) {
	t.Setenv("UDONE_CACHE", "/cache")
	t.Setenv("UDONE_WASM", "")
	tests := map[string]struct {
		args    []string
		want    config
		wantErr string
	}{
		"no command":   {args: nil, wantErr: "Usage:"},
		"help":         {args: []string{"--help"}, want: config{command: "help"}},
		"version":      {args: []string{"version"}, want: config{command: "version"}},
		"upgrade":      {args: []string{"upgrade"}, want: config{command: "upgrade"}},
		"version flag": {args: []string{"-version"}, want: config{command: "version"}},
		"unknown":      {args: []string{"install"}, wantErr: `unknown command "install"`},
		"check with a baseline": {
			args: []string{"check", "-baseline", "widely", "-browsers", "app"},
			want: config{command: "check", app: "app", cache: "/cache", minAge: 24 * time.Hour, baseline: "widely", browsers: true},
		},
		"dev here": {
			args: []string{"dev"},
			want: config{command: "dev", app: ".", cache: "/cache", cdn: "https://cdn.jsdelivr.net/npm/", addr: "127.0.0.1:5199", minAge: 24 * time.Hour, check: true},
		},
		"dev with flags and a directory": {
			args: []string{"dev", "-addr", ":3000", "-cache", "/c", "my-app"},
			want: config{command: "dev", app: "my-app", cache: "/c", cdn: "https://cdn.jsdelivr.net/npm/", addr: ":3000", minAge: 24 * time.Hour, check: true},
		},
		"dev without checking": {
			args: []string{"dev", "-check=false"},
			want: config{command: "dev", app: ".", cache: "/cache", cdn: "https://cdn.jsdelivr.net/npm/", addr: "127.0.0.1:5199", minAge: 24 * time.Hour},
		},
		"new": {
			args: []string{"new", "-template", "solid", "my-app"},
			want: config{command: "new", app: "my-app", cache: "/cache", template: "solid", minAge: 24 * time.Hour},
		},
		"check": {
			args: []string{"check", "my-app"},
			want: config{command: "check", app: "my-app", cache: "/cache", minAge: 24 * time.Hour},
		},
		"new without a directory":  {args: []string{"new"}, wantErr: "usage: udone new"},
		"flag after the directory": {args: []string{"build", "my-app", "-out", "x"}, wantErr: "flags before it"},
		"flag of another command":  {args: []string{"build", "-addr", ":1"}, wantErr: "-addr"},
		"cdn, which only dev uses": {args: []string{"build", "-cdn", "https://cdn.test/"}, wantErr: "-cdn"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parse(tt.args, io.Discard)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSolidCompiler_Flag(t *testing.T) {
	path := t.TempDir() + "/udone-solid.wasm"
	assert.NoError(t, os.WriteFile(path, []byte("wasm"), 0o644))

	got, err := solidCompiler(path)

	assert.NoError(t, err)
	assert.Equal(t, []byte("wasm"), got)
}

func TestParse_TidyUpdate(t *testing.T) {
	cfg, err := parse([]string{"tidy", "-u"}, io.Discard)

	require.NoError(t, err)
	assert.True(t, cfg.update)
}

// update may mean udone or the app's packages: it points at both.
func TestParse_Update(t *testing.T) {
	_, err := parse([]string{"update"}, io.Discard)

	assert.ErrorContains(t, err, "udone upgrade")
	assert.ErrorContains(t, err, "udone tidy -u")
}

func TestMissingRuntime(t *testing.T) {
	tests := map[string]struct {
		runtime      string
		dependencies map[string]string
		want         string
	}{
		"a framework without its plugin": {
			dependencies: map[string]string{"react": "^19", "lodash": "^4"},
			want:         `note: package.json declares react, but no runtime plugin: JSX compiles for a framework only with its plugin, "udone": { "plugins": ["react"] }`,
		},
		"with its plugin":  {runtime: importmap.ReactPlugin, dependencies: map[string]string{"react": "^19"}},
		"no framework":     {dependencies: map[string]string{"lodash": "^4"}},
		"hono for its RPC": {dependencies: map[string]string{"hono": "^4"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, missingRuntime(tt.runtime, npm.Manifest{Dependencies: tt.dependencies}))
		})
	}
}

func TestCheckedLock(t *testing.T) {
	lock := []byte(`{"version": "5"}`)
	reqs := []string{"react@^19"}
	made := importmap.Record{Lock: importmap.LockID(lock), Reqs: importmap.ReqsID(reqs)}
	tests := map[string]struct {
		locked  []byte
		record  *importmap.Record // nil: no js.importmap.json
		plugins []string
		noTree  bool
		want    bool
	}{
		"made by tidy from this lock and package.json": {locked: lock, record: &made, want: true},
		"no js.lock":             {record: &importmap.Record{Lock: importmap.LockID(nil), Reqs: made.Reqs}},
		"no js.importmap.json":   {locked: lock},
		"made from another lock": {locked: lock, record: &importmap.Record{Lock: "other", Reqs: made.Reqs}},
		"package.json changed since": {
			locked: lock, record: &importmap.Record{Lock: made.Lock, Reqs: importmap.ReqsID([]string{"react@^18"})},
		},
		"made before records kept the requirements": {locked: lock, record: &importmap.Record{Lock: made.Lock}},
		"packages not unpacked":                     {locked: lock, record: &made, noTree: true},
		"tailwind, which needs the packages":        {locked: lock, record: &made, plugins: []string{tailwind.Plugin}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			appDir, cacheDir := t.TempDir(), t.TempDir()
			if tt.record != nil {
				_, err := importmap.Write(filepath.Join(appDir, "js.importmap.json"), tt.record)
				require.NoError(t, err)
			}
			if !tt.noTree {
				require.NoError(t, os.MkdirAll(treeDir(cacheDir, importmap.LockID(tt.locked)), 0o755))
			}
			declared := npm.Manifest{Dependencies: map[string]string{"react": "^19"}}
			declared.Udone.Plugins = tt.plugins

			id, ok := checkedLock(appDir, cacheDir, tt.locked, declared)

			assert.Equal(t, tt.want, ok)
			if tt.want {
				assert.Equal(t, made.Lock, id)
			}
		})
	}
}
