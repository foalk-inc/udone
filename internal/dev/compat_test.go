package dev

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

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
			s := &server{dir: app, app: os.DirFS(app), log: slog.New(slog.DiscardHandler)}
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
