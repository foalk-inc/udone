package dev

import (
	"context"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/localpkg"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// localRepo writes a repository with the app in app/, which imports the
// local package client, beside it, and returns the app's directory.
func localRepo(tb testing.TB) string {
	tb.Helper()
	repo := apptest.App(tb, map[string]string{
		"app/package.json":           `{"dependencies": {"greet": "^1.0.0", "@acme/client": "file:../client"}}`,
		"app/index.html":             `<html><!-- importmap --><script type="module" src="/src/main.tsx"></script></html>`,
		"app/src/main.tsx":           `import { greeting } from "@acme/client"; console.log(greeting);`,
		"client/package.json":        `{"exports": {".": "./mod.ts"}}`,
		"client/mod.ts":              `import { hello } from "greet"; import { mark } from "./mark.ts"; export const greeting: string = hello() + mark;`,
		"client/mark.ts":             `export const mark = "!";`,
		"client/style.css":           `p { color: red }`,
		"client/node_modules/x/i.js": ``,
		"client/.secret":             ``,
	})
	return filepath.Join(repo, "app")
}

// dev serves a local package's modules below udone's prefix, compiled and
// rewritten as the app's are, and nothing else of it.
func TestServe_LocalPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	greet, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{
		"package.json": `{"name":"greet","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export const hello = () => "hi";`,
	})
	app := localRepo(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		_ = Serve(ctx, ln, Options{
			Compiler: wasmtest.Helper(t), Production: wasmtest.Helper(t).Production(), Fetcher: npmtest.Client(t, ""), AppDir: app, LockID: "lock-1",
			Packages: []npm.Package{greet}, Declared: npm.Manifest{Dependencies: map[string]string{"greet": "^1.0.0", "@acme/client": "file:../client"}},
			CDN: "https://cdn.test/npm/", Log: slog.New(slog.DiscardHandler),
		})
	}()
	base := "http://" + ln.Addr().String()
	tests := map[string]struct {
		path       string
		wantStatus int
		want       string
	}{
		"the app's import of it":        {path: "/src/main.tsx", wantStatus: http.StatusOK, want: `from "../@udone/local/@acme/client/mod.ts"`},
		"its entry, compiled":           {path: "/@udone/local/@acme/client/mod.ts", wantStatus: http.StatusOK, want: `from "./mark.ts"`},
		"its import of a package":       {path: "/@udone/local/@acme/client/mod.ts", wantStatus: http.StatusOK, want: `from "greet"`},
		"its package.json":              {path: "/@udone/local/@acme/client/package.json", wantStatus: http.StatusNotFound},
		"its style sheet":               {path: "/@udone/local/@acme/client/style.css", wantStatus: http.StatusNotFound},
		"its node_modules":              {path: "/@udone/local/@acme/client/node_modules/x/i.js", wantStatus: http.StatusNotFound},
		"a hidden file":                 {path: "/@udone/local/@acme/client/.secret", wantStatus: http.StatusNotFound},
		"a package it does not declare": {path: "/@udone/local/@acme/other/mod.ts", wantStatus: http.StatusNotFound},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, _, body := testGet(t, ctx, base+tt.path)

			assert.Equal(t, tt.wantStatus, status, body)
			assert.Contains(t, body, tt.want)
		})
	}
}

// An edit of a local package's module is reported by its name below udone's
// prefix, which is the module's URL on the page.
func TestSources_LocalPackage(t *testing.T) {
	app := localRepo(t)
	locals, err := localpkg.Read(app)
	require.NoError(t, err)
	fsys := appFS{app: os.DirFS(app), locals: map[string]fs.FS{"@acme/client": os.DirFS(locals[0].Dir)}}
	s := newSources(app, locals, fsys, slog.New(slog.DiscardHandler))
	defer func() { assert.NoError(t, s.Close()) }()

	got, _ := runFor(t, s, func() {
		write(t, filepath.Join(locals[0].Dir, "mark.ts"), `export const mark = "?";`)
	})

	assert.Equal(t, "@udone/local/@acme/client/mark.ts", got)
}
