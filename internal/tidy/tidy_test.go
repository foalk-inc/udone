package tidy

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testApp(tb testing.TB, files map[string]string) string {
	tb.Helper()
	inSrc := map[string]string{}
	for name, content := range files {
		inSrc["src/"+name] = content
	}
	return apptest.App(tb, inSrc)
}

func TestTidy_Add(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	deps := map[string]map[string]string{"parent@1.0.0": {"held": "^1.0.0"}}
	before := npmtest.Registry(t, map[string][]string{"parent": {"1.0.0"}, "held": {"1.0.0"}}, deps)
	_, lock, err := npmtest.Client(t, before).Resolve(ctx, []string{"parent@^1.0.0"}, nil, false)
	require.NoError(t, err)
	// A newer "held" appears after the lock was written.
	after := npmtest.Registry(t, map[string][]string{
		"parent": {"1.0.0"}, "held": {"1.0.0", "1.5.0"}, "fresh": {"2.0.0", "2.3.0"},
	}, deps)
	app := testApp(t, map[string]string{
		"main.tsx": `import "parent"; import "held"; import "fresh/sub";`,
	})
	content := []byte(`{"name":"app","dependencies":{"parent":"^1.0.0"},"private":true}`)

	client := npmtest.Client(t, after)
	got, err := Tidy(ctx, wasmtest.Helper(t), client, app, content, lock)

	require.NoError(t, err)
	assert.Equal(t, []string{"fresh@^2.3.0", "held@^1.0.0"}, got.Added)
	assert.Empty(t, got.Removed)
	m, err := npm.ParseManifest(got.Manifest)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"parent": "^1.0.0", "held": "^1.0.0", "fresh": "^2.3.0"}, m.Dependencies,
		"a locked package keeps its version; another one takes the newest")
	packages, _, err := client.Resolve(ctx, m.Reqs(), got.Lock, false)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"parent": "1.0.0", "held": "1.0.0", "fresh": "2.3.0"}, versionsByName(packages),
		"installing the result must give the declared versions")
}

// A JSR package keeps its declaration, and a package added beside it resolves
// with it from JSR's registry, by the name it publishes it under.
func TestTidy_JSR(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	registry := npmtest.Registry(t, map[string][]string{"@jsr/qumo__moq": {"0.31.0"}, "fresh": {"1.0.0"}}, nil)
	app := testApp(t, map[string]string{"main.tsx": `import "@qumo/moq"; import "fresh";`})
	content := []byte(`{"dependencies":{"@qumo/moq":"jsr:^0.31.0"}}`)
	client := npmtest.Client(t, registry)

	got, err := Tidy(ctx, wasmtest.Helper(t), client, app, content, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"fresh@^1.0.0"}, got.Added)
	assert.Empty(t, got.Removed)
	m, err := npm.ParseManifest(got.Manifest)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"@qumo/moq": "jsr:^0.31.0", "fresh": "^1.0.0"}, m.Dependencies)
	packages, _, err := client.Resolve(ctx, m.Reqs(), got.Lock, false)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"@jsr/qumo__moq": "0.31.0", "fresh": "1.0.0"}, versionsByName(packages))
}

func TestTidy_PreactCompat(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testApp(t, map[string]string{"main.tsx": `import "preact"; import { useState } from "react"; import "react-dom/client"; console.log(useState);`})
	content := []byte(`{"dependencies":{"preact":"1"},"udone":{"plugins":["preact-compat"]}}`)

	got, err := Tidy(ctx, wasmtest.Helper(t), npmtest.Client(t, npmtest.Registry(t, nil, nil)), app, content, nil)

	require.NoError(t, err)
	assert.Empty(t, got.Added, "preact/compat provides react and react-dom")
	assert.Empty(t, got.Removed)
}

func TestTidy_Remove(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testApp(t, map[string]string{
		"main.tsx":  `import "used";`,
		"other.ts":  `import "elsewhere"; export const a = 1;`, // not reached from main.tsx
		"types.ts":  `import type { T } from "typed-only"; export type U = T;`,
		"style.css": `@import "styles/base.css";`, // relative in CSS, but named
	})
	content := []byte(`{"dependencies":{"used":"1","elsewhere":"1","typed-only":"1","styles":"1","unused":"1"},
		"devDependencies":{"tool":"1"}}`)

	got, err := Tidy(ctx, wasmtest.Helper(t), npmtest.Client(t, npmtest.Registry(t, nil, nil)), app, content, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"unused"}, got.Removed)
	m, err := npm.ParseManifest(got.Manifest)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"used": "1", "elsewhere": "1", "typed-only": "1", "styles": "1"}, m.Dependencies)
	assert.Equal(t, map[string]string{"tool": "1"}, m.DevDependencies)
}

// Tests are run by another tool, from packages it may find elsewhere, as Deno
// finds @std/assert on JSR: what only they import is not the app's.
func TestTidy_Tests(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testApp(t, map[string]string{
		"main.tsx":          `import "solid-js";`,
		"a_test.ts":         `import "@std/assert"; import "solid-js"; import "@solidjs/testing-library";`,
		"ui/b.test.tsx":     `import "vitest"; import "./c.spec.ts";`,
		"ui/c.spec.ts":      `import "only-here";`,
		"ui/test.ts":        `import "not-a-test";`, // only the suffixes name a test
		"ui/latest.ts":      ``,
		"ui/b.test.d.ts":    ``,
		"ui/snap.test.json": `{}`,
	})
	content := []byte(`{"dependencies":{"solid-js":"1","@solidjs/testing-library":"1","vitest":"1","not-a-test":"1"},
		"devDependencies":{"vitest":"2"}}`)

	got, err := Tidy(ctx, wasmtest.Helper(t), npmtest.Client(t, npmtest.Registry(t, nil, nil)), app, content, nil)

	require.NoError(t, err, "nothing a test imports is resolved")
	assert.Empty(t, got.Added)
	assert.Equal(t, []string{"vitest"}, got.Removed, "declared as a devDependency already")
	assert.Equal(t, []string{"@solidjs/testing-library"}, got.Moved)
	m, err := npm.ParseManifest(got.Manifest)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"solid-js": "1", "not-a-test": "1"}, m.Dependencies)
	assert.Equal(t, map[string]string{"vitest": "2", "@solidjs/testing-library": "1"}, m.DevDependencies)
}

func TestTidy_AppImportsTest(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testApp(t, map[string]string{
		"main.tsx":  `import { a } from "./a_test.ts"; console.log(a);`,
		"a_test.ts": `export const a = 1;`,
	})

	_, err := Tidy(ctx, wasmtest.Helper(t), npmtest.Client(t, npmtest.Registry(t, nil, nil)), app, []byte(`{}`), nil)

	assert.ErrorContains(t, err, `src/main.tsx imports "./a_test.ts", which is a test`)
}

func TestTidy_NothingToDo(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	// URLs, node: and paths in CSS are not packages.
	app := testApp(t, map[string]string{
		"main.tsx": `import "used"; import "https://example.test/x.js"; import "node:fs"; import "./a.css";`,
		"a.css":    `@import "b.css"; p { background: url(c.png) }`,
		"b.css":    ``,
		"c.png":    ``,
	})
	content := []byte(`{ "dependencies": { "used": "1" } }`)

	got, err := Tidy(ctx, wasmtest.Helper(t), npmtest.Client(t, npmtest.Registry(t, nil, nil)), app, content, nil)

	require.NoError(t, err)
	assert.Equal(t, string(content), string(got.Manifest), "an unchanged file must not be reformatted")
}

func TestTidy_UnknownPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testApp(t, map[string]string{"main.tsx": `import "nope";`})
	client := npmtest.Client(t, npmtest.Registry(t, nil, nil))

	_, err := Tidy(ctx, wasmtest.Helper(t), client, app, []byte(`{}`), nil)

	assert.ErrorContains(t, err, "nope")
}

func TestTidy_ViteTool(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testApp(t, map[string]string{"main.tsx": `import { ViteSSG } from "vite-ssg"; console.log(ViteSSG);`})
	client := npmtest.Client(t, npmtest.Registry(t, nil, nil))

	_, err := Tidy(ctx, wasmtest.Helper(t), client, app, []byte(`{ "dependencies": { "vite-ssg": "^28" } }`), nil)

	assert.ErrorContains(t, err, `the app imports "vite-ssg", a Vite package udone does not run`)
}

func TestWithDependencies(t *testing.T) {
	deps := map[string]string{"b": ">=1 <2"}
	tests := map[string]struct {
		content  string
		replaced map[string]map[string]string
		want     string
	}{
		"keeps order": {
			content: "{\"name\":\"a\",\"dependencies\":{},\"private\":true}",
			want:    "{\n  \"name\": \"a\",\n  \"dependencies\": {\n    \"b\": \">=1 <2\"\n  },\n  \"private\": true\n}\n",
		},
		"adds the field": {
			content: "{}",
			want:    "{\n  \"dependencies\": {\n    \"b\": \">=1 <2\"\n  }\n}\n",
		},
		"keeps CRLF": {
			content: "{\r\n}\r\n",
			want:    "{\r\n  \"dependencies\": {\r\n    \"b\": \">=1 <2\"\r\n  }\r\n}\r\n",
		},
		"devDependencies too": {
			content:  "{\"devDependencies\":{},\"name\":\"a\"}",
			replaced: map[string]map[string]string{"dependencies": {}, "devDependencies": deps},
			want:     "{\n  \"devDependencies\": {\n    \"b\": \">=1 <2\"\n  },\n  \"name\": \"a\",\n  \"dependencies\": {}\n}\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.replaced == nil {
				tt.replaced = map[string]map[string]string{"dependencies": deps}
			}

			got, err := withDependencies([]byte(tt.content), tt.replaced)

			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

// A local package is the app's own: its name asks nothing of npm, and what
// it imports is added at the newest version in the range it gives. Its
// declaration is the author's, kept though nothing imports it any more.
func TestTidy_LocalPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	registry := npmtest.Registry(t, map[string][]string{"solid-js": {"2.0.4", "2.1.0", "3.0.0"}}, nil)
	content := `{"dependencies":{"@acme/client":"file:../packages/client","@acme/old":"file:../packages/old"}}`
	repo := apptest.App(t, map[string]string{
		"app/package.json":             content,
		"app/src/main.tsx":             `import { client } from "@acme/client"; console.log(client);`,
		"packages/client/package.json": `{"exports": {".": "./mod.ts"}, "dependencies": {"@acme/api": "file:../api"}, "peerDependencies": {"solid-js": "^2.0.4"}}`,
		"packages/client/mod.ts":       `import { createSignal } from "solid-js"; import type { Id } from "@acme/api"; export const client = createSignal<Id>("");`,
		"packages/api/package.json":    `{"exports": {".": {"types": "./mod.ts"}}}`,
		"packages/api/mod.ts":          `export type Id = string;`,
		"packages/old/package.json":    `{"main": "mod.js"}`,
	})

	got, err := Tidy(ctx, wasmtest.Helper(t), npmtest.Client(t, registry), filepath.Join(repo, "app"), []byte(content), nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"solid-js@^2.1.0"}, got.Added)
	assert.Empty(t, got.Removed)
	m, err := npm.ParseManifest(got.Manifest)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"@acme/client": "file:../packages/client", "@acme/old": "file:../packages/old", "solid-js": "^2.1.0"}, m.Dependencies)
}

// A JSR package a local package declares, and imports, becomes one of the
// app's: added with "jsr:", resolved from JSR's registry within the local
// package's range.
func TestTidy_LocalPackage_JSR(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	registry := npmtest.Registry(t, map[string][]string{"@jsr/qumo__moq": {"0.30.0", "0.31.0", "0.31.2", "0.32.0"}}, nil)
	content := `{"dependencies":{"@acme/client":"file:../packages/client"}}`
	repo := apptest.App(t, map[string]string{
		"app/package.json":             content,
		"app/src/main.tsx":             `import { client } from "@acme/client"; console.log(client);`,
		"packages/client/package.json": `{"exports": {".": "./mod.ts"}, "dependencies": {"@qumo/moq": "jsr:^0.31.0"}}`,
		"packages/client/mod.ts":       `import { connect } from "@qumo/moq"; export const client = connect;`,
	})
	client := npmtest.Client(t, registry)

	got, err := Tidy(ctx, wasmtest.Helper(t), client, filepath.Join(repo, "app"), []byte(content), nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"@qumo/moq@jsr:^0.31.2"}, got.Added)
	m, err := npm.ParseManifest(got.Manifest)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"@acme/client": "file:../packages/client", "@qumo/moq": "jsr:^0.31.2"}, m.Dependencies)
	packages, _, err := client.Resolve(ctx, m.Reqs(), got.Lock, false)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"@jsr/qumo__moq": "0.31.2"}, versionsByName(packages),
		"installing the result must give the declared version, from JSR's registry")
}
