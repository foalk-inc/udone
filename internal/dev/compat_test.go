package dev

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_Source_Compat(t *testing.T) {
	app := t.TempDir()
	for name, content := range map[string]string{
		"src/main.js":   `import "./other"; import "./style.css";`,
		"src/other.js":  ``,
		"src/plain.js":  `import "./other";`,
		"src/style.css": `p {}`,
		"src/icon.js":   `import logo from "./logo.svg"; console.log(logo);`,
		"src/logo.svg":  `<svg/>`,
		"src/other.svg": `<svg/>`,
	} {
		file := filepath.Join(app, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	tests := map[string]struct {
		first  string // served before path, as the page would load it
		path   string
		status int
		body   []string
	}{
		"imports rewritten":        {path: "/src/main.js", status: http.StatusOK, body: []string{`"./other.js"`, `"./style.css.js"`}},
		"the style sheet's module": {path: "/src/style.css.js", status: http.StatusOK, body: []string{`new URL("./style.css"`}},
		"no such sheet":            {path: "/src/missing.css.js", status: http.StatusNotFound},
		"a link to the sheet":      {first: "/src/style.css.js", path: "/src/style.css", status: http.StatusOK, body: []string{"p {}"}},
		"the sheet, not imported":  {path: "/src/style.css", status: http.StatusNotFound, body: []string{"build leaves it out"}},
		"as is":                    {path: "/src/other.js", status: http.StatusOK},
		"an asset":                 {path: "/src/icon.js", status: http.StatusOK, body: []string{`new URL("./logo.svg", import.meta.url).href`}},
		"the asset":                {first: "/src/icon.js", path: "/src/logo.svg", status: http.StatusOK, body: []string{"<svg/>"}},
		"an asset nothing imports": {first: "/src/icon.js", path: "/src/other.svg", status: http.StatusNotFound, body: []string{`new URL("./other.svg", import.meta.url)`}},
		"resolved":                 {path: "/src/plain.js", status: http.StatusOK, body: []string{`"./other.js"`}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{dir: app, app: os.DirFS(app), imports: &mapping{}, log: slog.New(slog.DiscardHandler)}
			if tt.first != "" {
				first := httptest.NewRecorder()
				s.source(first, httptest.NewRequest(http.MethodGet, tt.first, nil))
				require.Equal(t, http.StatusOK, first.Code, first.Body.String())
			}
			r := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()

			s.source(w, r)

			assert.Equal(t, tt.status, w.Code)
			for _, want := range tt.body {
				assert.Contains(t, w.Body.String(), want)
			}
		})
	}
}

// A CSS module that @imports a package's sheet by its specifier gets the URL
// of the package's file too, in its compiled sheet; the package's class names
// stay as published, for the sheet loads on its own.
func TestServer_Source_CSSModulePackageSheet(t *testing.T) {
	app := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "card.module.css"), []byte(`@import "greet/style.css"; .card { color: red }`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "index.html"), []byte(`<link rel="stylesheet" href="/src/card.module.css">`), 0o644))
	imports := &mapping{made: importmap.Record{Map: importmap.Map{
		Imports: map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
		Styles:  []string{"greet/style.css"},
	}}}
	s := &server{dir: app, app: os.DirFS(app), imports: imports, prefix: "/@udone/npm/", log: slog.New(slog.DiscardHandler)}
	w := httptest.NewRecorder()

	s.source(w, httptest.NewRequest(http.MethodGet, "/src/card.module.css", nil))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/css; charset=utf-8", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Body.String(), `@import "/@udone/npm/greet@1.0.0/style.css";`)
	assert.Regexp(t, `\.card_[0-9a-f]{8}_card \{`, w.Body.String(), "the module's own classes are still its own")
}

// A style sheet that @imports a package's sheet by its specifier, as bundlers
// let it, gets the URL of the package's file, where the browser would look
// beside the sheet; so does a sheet it @imports in turn.
func TestServer_Source_PackageSheet(t *testing.T) {
	app := fstest.MapFS{
		"index.html":         {Data: []byte(`<link rel="stylesheet" href="/src/style.css"><link rel="stylesheet" href="/src/other.css">`)},
		"src/style.css":      {Data: []byte(`@import "./base/fonts.css"; @import "greet/style.css"; p { color: red }`)},
		"src/base/fonts.css": {Data: []byte(`@import url(greet/style.css);`)},
		"src/other.css":      {Data: []byte(`@import "other/style.css";`)},
	}
	imports := &mapping{made: importmap.Record{Map: importmap.Map{
		Imports: map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
		Styles:  []string{"greet/style.css"},
	}}}
	tests := map[string]struct {
		path, prefix, body string
	}{
		"below udone's own files": {
			path: "/src/style.css", prefix: "/@udone/npm/",
			body: `@import "./base/fonts.css"; @import "/@udone/npm/greet@1.0.0/style.css"; p { color: red }`,
		},
		"from the CDN": {
			path: "/src/style.css", prefix: "https://cdn.example/npm/",
			body: `@import "./base/fonts.css"; @import "https://cdn.example/npm/greet@1.0.0/style.css"; p { color: red }`,
		},
		"in a sheet it imports": {
			path: "/src/base/fonts.css", prefix: "/@udone/npm/",
			body: `@import url(/@udone/npm/greet@1.0.0/style.css);`,
		},
		"one the record does not have, as it is": {
			path: "/src/other.css", prefix: "/@udone/npm/",
			body: `@import "other/style.css";`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{app: app, imports: imports, prefix: tt.prefix, log: slog.New(slog.DiscardHandler)}
			w := httptest.NewRecorder()

			s.source(w, httptest.NewRequest(http.MethodGet, tt.path, nil))

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "text/css; charset=utf-8", w.Header().Get("Content-Type"))
			assert.Equal(t, tt.body, w.Body.String())
		})
	}
}

// The modules served share what is known of the app's folders, until a
// change to a source: a file added since is found after it.
func TestServer_Source_ResolverUntilChange(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.js"), []byte(`import "./later";`), 0o644))
	s := &server{c: wasmtest.Helper(t), dir: app, app: os.DirFS(app), imports: &mapping{}, log: slog.New(slog.DiscardHandler)}
	serve := func() string {
		w := httptest.NewRecorder()
		s.source(w, httptest.NewRequest(http.MethodGet, "/src/main.js", nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		return w.Body.String()
	}
	require.Contains(t, serve(), `"./later"`)
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "later.ts"), []byte(`export const a = 1;`), 0o644))

	before := serve()
	s.change(ctx, "src/later.ts")
	after := serve()

	assert.Contains(t, before, `"./later"`, "the folder is listed once, before the file was there")
	assert.Contains(t, after, `"./later.ts"`)
}
