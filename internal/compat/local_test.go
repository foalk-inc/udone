package compat

import (
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/localpkg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// localApp writes a repository with the app in app/ and two local packages
// beside it, client depending on api, and returns the app's directory.
func localApp(t *testing.T) string {
	t.Helper()
	repo := apptest.App(t, map[string]string{
		"app/package.json":             `{"dependencies": {"@acme/client": "file:../packages/client", "solid-js": "^2.0.0"}}`,
		"app/src/main.tsx":             "",
		"app/src/logo.svg":             "<svg/>",
		"packages/client/package.json": `{"exports": {".": "./mod.ts", "./http": "./http.ts"}, "dependencies": {"@acme/api": "file:../api"}}`,
		"packages/client/mod.ts":       "",
		"packages/client/http.ts":      "",
		"packages/client/state/a.ts":   "",
		"packages/client/style.css":    "",
		"packages/client/logo.svg":     "<svg/>",
		"packages/api/package.json":    `{"exports": {".": {"types": "./mod.ts"}}}`,
		"packages/api/mod.ts":          "",
		"packages/other/x.ts":          "",
	})
	return filepath.Join(repo, "app")
}

// An import of a local package is rewritten to its file below udone's prefix,
// as dev serves it, and so is one between local packages.
func TestRewrite_LocalPackage(t *testing.T) {
	app := localApp(t)
	tests := map[string]struct {
		file string
		code string
		want string
	}{
		"by its name":                        {file: "src/main.tsx", code: `import "@acme/client";`, want: `import "../@udone/local/@acme/client/mod.ts";`},
		"a subpath it exports":               {file: "src/main.tsx", code: `import "@acme/client/http";`, want: `import "../@udone/local/@acme/client/http.ts";`},
		"one it depends on":                  {file: "src/main.tsx", code: `import "@acme/api";`, want: `import "../@udone/local/@acme/api/mod.ts";`},
		"its own file":                       {file: "@udone/local/@acme/client/mod.ts", code: `import "./state/a";`, want: `import "./state/a.ts";`},
		"another local package, by its name": {file: "@udone/local/@acme/client/state/a.ts", code: `import "@acme/api";`, want: `import "../../api/mod.ts";`},
		"a package of npm":                   {file: "@udone/local/@acme/client/mod.ts", code: `import "solid-js";`, want: `import "solid-js";`},
		"its own style sheet":                {file: "@udone/local/@acme/client/mod.ts", code: `import "./style.css";`, want: `import "./style.css.js";`},
		"its own asset":                      {file: "@udone/local/@acme/client/mod.ts", code: `import logo from "./logo.svg"; console.log(logo);`, want: `new URL("./logo.svg", import.meta.url).href`},
		"a style sheet of it, by its path":   {file: "src/main.tsx", code: `import "../../packages/client/style.css";`, want: `import "../@udone/local/@acme/client/style.css.js";`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Rewrite(app, tt.file, tt.code, false)

			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
		})
	}
}

// A local package reaches only its own files, and other local packages by
// their names; nothing else beside the app is reachable.
func TestRewrite_LocalPackage_Refused(t *testing.T) {
	app := localApp(t)
	tests := map[string]struct {
		file string
		code string
		want string
	}{
		"a file outside it":                  {file: "@udone/local/@acme/client/mod.ts", code: `import "../other/x.ts";`, want: "outside its package"},
		"another local package, by its path": {file: "@udone/local/@acme/client/mod.ts", code: `import "../api/mod.ts";`, want: "outside its package"},
		"a file of the app":                  {file: "@udone/local/@acme/client/mod.ts", code: `import "../../app/src/logo.svg";`, want: "outside its package"},
		"a directory not declared":           {file: "src/main.tsx", code: `import "../../packages/other/x.ts";`, want: "outside src"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Rewrite(app, tt.file, tt.code, false)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestName(t *testing.T) {
	app := localApp(t)
	names := []string{"src/main.tsx", "@udone/local/@acme/client/state/a.ts", "@udone/local/@acme/api/mod.ts"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			packages := mustRead(t, app)

			got, ok := Name(app, packages, File(app, packages, name))

			assert.True(t, ok)
			assert.Equal(t, name, got)
		})
	}
}

func mustRead(t *testing.T, app string) []localpkg.Package {
	t.Helper()
	packages, err := localpkg.Read(app)
	require.NoError(t, err)
	return packages
}
