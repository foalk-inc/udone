package compat

import (
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sheetApp writes a repository with the app in app/ and a local package of
// style sheets, design, beside it, as foalk's design tokens are, and returns
// the app's directory.
func sheetApp(t *testing.T) string {
	t.Helper()
	repo := apptest.App(t, map[string]string{
		"app/package.json":                  `{"dependencies": {"@acme/design": "file:../packages/design", "@acme/ui": "file:../packages/ui"}}`,
		"app/src/index.css":                 "",
		"app/src/local.css":                 "",
		"packages/design/package.json":      `{"exports": {".": "./tokens.ts", "./web.css": "./generated/web.css", "./themes/*": "./themes/*.css"}}`,
		"packages/design/tokens.ts":         "",
		"packages/design/generated/web.css": `:root { --brand: red }`,
		"packages/design/themes/dark.css":   "",
		"packages/design/logo.svg":          "<svg/>",
		"packages/design/README.md":         "",
		"packages/ui/package.json":          `{"exports": "./mod.ts"}`,
		"packages/ui/mod.ts":                "",
		"packages/ui/card.css":              "",
		"packages/ui/icons/x.svg":           "<svg/>",
		"packages/other/x.css":              "",
	})
	return filepath.Join(repo, "app")
}

// LocalSheet points what a style sheet refers to of a local package at its
// file as dev serves it: by the package's name, through its exports, or by a
// path into its directory; and a local package's sheet at its own files.
func TestLocalSheet(t *testing.T) {
	app := sheetApp(t)
	tests := map[string]struct {
		name string
		css  string
		want string
	}{
		"by name":                   {name: "src/index.css", css: `@import "@acme/design/web.css";`, want: `@import "../@udone/local/@acme/design/generated/web.css";`},
		"by name, through *":        {name: "src/index.css", css: `@import url('@acme/design/themes/dark');`, want: `@import url('../@udone/local/@acme/design/themes/dark.css');`},
		"by a path into it":         {name: "src/index.css", css: `@import "../../packages/design/generated/web.css" layer(base);`, want: `@import "../@udone/local/@acme/design/generated/web.css" layer(base);`},
		"an asset by a path":        {name: "src/index.css", css: `a { background: url(../../packages/design/logo.svg#a) }`, want: `a { background: url(../@udone/local/@acme/design/logo.svg#a) }`},
		"its own file":              {name: "@udone/local/@acme/ui/card.css", css: `a { mask: url("./icons/x.svg?v=1") }`, want: `a { mask: url("./icons/x.svg?v=1") }`},
		"another's sheet, by name":  {name: "@udone/local/@acme/ui/card.css", css: `@import "@acme/design/web.css";`, want: `@import "../design/generated/web.css";`},
		"a sheet of the app":        {name: "src/index.css", css: `@import "./local.css";`, want: `@import "./local.css";`},
		"a sheet of npm":            {name: "src/index.css", css: `@import "@fontsource/inter/700.css";`, want: `@import "@fontsource/inter/700.css";`},
		"a URL of its own":          {name: "src/index.css", css: `a { background: url(data:image/png;base64,AA==) url(/x.png) url(https://e.test/x.png) }`, want: `url(data:image/png;base64,AA==) url(/x.png) url(https://e.test/x.png)`},
		"in a comment":              {name: "src/index.css", css: `/* @import "@acme/design/web.css"; */`, want: `/* @import "@acme/design/web.css"; */`},
		"a file beside of the name": {name: "src/index.css", css: `@import "local.css";`, want: `@import "local.css";`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := LocalSheet(app, mustRead(t, app), tt.name, []byte(tt.css), LocalSheetURL(tt.name))

			require.NoError(t, err)
			assert.Contains(t, string(got), tt.want)
		})
	}
}

// What a style sheet refers to of a local package must be there, and a local
// package's sheet reaches only its own files and other packages by name.
func TestLocalSheet_Refused(t *testing.T) {
	app := sheetApp(t)
	tests := map[string]struct {
		name string
		css  string
		want string
	}{
		"a path it does not export":   {name: "src/index.css", css: `@import "@acme/design/generated/web.css";`, want: `src/index.css imports "@acme/design/generated/web.css" is not one of the paths @acme/design exports`},
		"a file that is not there":    {name: "src/index.css", css: `@import "../../packages/design/gone.css";`, want: `src/index.css imports "../../packages/design/gone.css", which is not a file`},
		"an @import of an asset":      {name: "src/index.css", css: `@import "../../packages/design/logo.svg";`, want: "which is not a style sheet"},
		"another's sheet by path":     {name: "@udone/local/@acme/ui/card.css", css: `@import "../design/generated/web.css";`, want: "outside its package"},
		"a file outside the packages": {name: "@udone/local/@acme/ui/card.css", css: `a { background: url(../other/x.css) }`, want: `@udone/local/@acme/ui/card.css refers to "../other/x.css", which is outside its package`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := LocalSheet(app, mustRead(t, app), tt.name, []byte(tt.css), LocalSheetURL(tt.name))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

// A sheet that refers to nothing of a local package is the same bytes.
func TestLocalSheet_Unchanged(t *testing.T) {
	app := sheetApp(t)
	css := []byte(`@import "./local.css"; a { background: url(./x.png) }`)

	got, err := LocalSheet(app, mustRead(t, app), "src/index.css", css, LocalSheetURL("src/index.css"))

	require.NoError(t, err)
	assert.Equal(t, css, got)
}
