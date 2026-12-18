package dev

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/viteenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_Source_ViteEnv(t *testing.T) {
	app := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.js"), []byte(`f(import.meta.env.VITE_API, import.meta.env.DEV);`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, ".env"), []byte("VITE_API=https://a.example\n"), 0o644))
	tests := map[string]struct {
		plugins []string
		status  int
		body    string
	}{
		"with the plugin": {plugins: []string{viteenv.Plugin}, status: http.StatusOK, body: `f("https://a.example", true);`},
		"without it":      {status: http.StatusInternalServerError, body: `add "vite-env" to udone.plugins`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{dir: app, app: os.DirFS(app), plugins: tt.plugins, log: slog.New(slog.DiscardHandler)}
			w := httptest.NewRecorder()

			s.source(w, httptest.NewRequest(http.MethodGet, "/src/main.js", nil))

			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.body)
		})
	}
}

// envStats counts the times the .env files of an app are looked at.
type envStats struct {
	fs.FS
	n atomic.Int64
}

func (e *envStats) Stat(name string) (fs.FileInfo, error) {
	if slices.Contains(viteenv.Files("development"), name) {
		e.n.Add(1)
	}
	return fs.Stat(e.FS, name)
}

func envApp(tb testing.TB) string {
	tb.Helper()
	app := tb.TempDir()
	require.NoError(tb, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(tb, os.WriteFile(filepath.Join(app, "src", "main.js"), []byte(`f(import.meta.env.VITE_API);`), 0o644))
	require.NoError(tb, os.WriteFile(filepath.Join(app, ".env"), []byte("VITE_API=https://a.example\n"), 0o644))
	return app
}

func getMain(tb testing.TB, s *server) string {
	tb.Helper()
	w := httptest.NewRecorder()
	s.source(w, httptest.NewRequest(http.MethodGet, "/src/main.js", nil))
	require.Equal(tb, http.StatusOK, w.Code, w.Body.String())
	return w.Body.String()
}

func TestServer_Env_WithoutPlugin(t *testing.T) {
	app := envApp(t)
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.js"), []byte(`f(1);`), 0o644))
	files := &envStats{FS: os.DirFS(app)}
	s := &server{dir: app, app: files, log: slog.New(slog.DiscardHandler)}

	getMain(t, s)

	assert.Zero(t, files.n.Load())
}

func TestServer_Env_Watched(t *testing.T) {
	app := envApp(t)
	files := &envStats{FS: os.DirFS(app)}
	log := slog.New(slog.DiscardHandler)
	s := &server{dir: app, app: files, plugins: []string{viteenv.Plugin}, log: log, checks: make(chan struct{}, 1), clients: &hub{log: log}}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.watch(ctx)
	}()
	defer func() { cancel(); <-done }()
	require.Eventually(t, s.envWatched.Load, 5*time.Second, time.Millisecond)
	assert.Contains(t, getMain(t, s), `f("https://a.example");`)
	files.n.Store(0)

	assert.Contains(t, getMain(t, s), `f("https://a.example");`)
	assert.Zero(t, files.n.Load(), "looked at the .env files with no notification of a change")

	require.NoError(t, os.WriteFile(filepath.Join(app, ".env"), []byte("VITE_API=https://b.example.org\n"), 0o644))
	assert.Eventually(t, func() bool {
		return strings.Contains(getMain(t, s), `f("https://b.example.org");`)
	}, 5*time.Second, time.Millisecond)
}

func TestServer_Env_NotWatched(t *testing.T) {
	app := envApp(t)
	files := &envStats{FS: os.DirFS(app)}
	s := &server{dir: app, app: files, plugins: []string{viteenv.Plugin}, log: slog.New(slog.DiscardHandler)}
	assert.Contains(t, getMain(t, s), `f("https://a.example");`)

	require.NoError(t, os.WriteFile(filepath.Join(app, ".env"), []byte("VITE_API=https://b.example.org\n"), 0o644))

	assert.Contains(t, getMain(t, s), `f("https://b.example.org");`)
}

// An edit of package.json drops the resolver, which keeps what its "exports"
// and "imports" gave.
func TestServer_Watch_PackageJSONDropsResolver(t *testing.T) {
	app := envApp(t)
	require.NoError(t, os.WriteFile(filepath.Join(app, "package.json"), []byte(`{"name": "app"}`), 0o644))
	log := slog.New(slog.DiscardHandler)
	s := &server{dir: app, app: os.DirFS(app), log: log, checks: make(chan struct{}, 1), clients: &hub{log: log}}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.watch(ctx)
	}()
	defer func() { cancel(); <-done }()
	require.Eventually(t, s.envWatched.Load, 5*time.Second, time.Millisecond)
	s.resolver()
	require.NotNil(t, s.files.Load())

	require.NoError(t, os.WriteFile(filepath.Join(app, "package.json"), []byte(`{"name": "app", "imports": {"#u": "./src/main.js"}}`), 0o644))

	assert.Eventually(t, func() bool { return s.files.Load() == nil }, 5*time.Second, time.Millisecond)
}
