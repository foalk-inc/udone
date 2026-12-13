package check_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// kit is a package with types, which re-exports a type of its own
// dependency, as many do.
var kit = map[string]string{
	"kit/package.json": `{"name":"kit","type":"module","exports":{".":{"types":"./index.d.ts","default":"./index.js"}}}`,
	"kit/index.d.ts":   `export { type Value } from "dep"; export declare function add(a: number, b: number): number;`,
	"dep/package.json": `{"name":"dep","types":"./index.d.ts"}`,
	"dep/index.d.ts":   `export type Value = { n: number };`,
}

func TestCheck(t *testing.T) {
	tests := map[string]struct {
		main string
		want []string
	}{
		"clean": {
			main: `import { add, type Value } from "kit"; const v: Value = { n: add(1, 2) }; console.log(v);`,
		},
		"type error": {
			main: "import { add } from \"kit\";\nconst n: string = add(1, 2);\nconsole.log(n);",
			want: []string{"src/main.ts:2:7: Type 'number' is not assignable to type 'string'."},
		},
		"type of a package's dependency": {
			main: `import type { Value } from "kit"; const v: Value = { n: "one" }; console.log(v);`,
			want: []string{"src/main.ts:1:54: Type 'string' is not assignable to type 'number'."},
		},
		"an error with its reasons, on one line": {
			main: `import type { Value } from "kit"; const o = { n: "one" }; const v: Value = o; console.log(v);`,
			want: []string{"src/main.ts:1:65: Type '{ n: string; }' is not assignable to type 'Value'. Types of property 'n' are incompatible. Type 'string' is not assignable to type 'number'."},
		},
		"no such package": {
			main: `import { x } from "nope"; console.log(x);`,
			want: []string{"src/main.ts:1:19: Cannot find module 'nope' or its corresponding type declarations."},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tree := apptest.App(t, kit)
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Errors)
		})
	}
}

func TestCheck_WritesNothing(t *testing.T) {
	tree := apptest.App(t, kit)
	app := apptest.App(t, map[string]string{"src/main.ts": `import { add } from "kit"; add(1, 2);`})

	_, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree})

	require.NoError(t, err)
	entries, err := os.ReadDir(app)
	require.NoError(t, err)
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	assert.Equal(t, []string{"src"}, names, "no tsconfig.json, node_modules or .udone")
}

func TestCheck_JSX(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"ui/package.json": `{"name":"ui","exports":{"./jsx-runtime":{"types":"./jsx-runtime.d.ts"},"./jsx-dev-runtime":{"types":"./jsx-runtime.d.ts"}}}`,
		"ui/jsx-runtime.d.ts": `export namespace JSX { interface IntrinsicElements { div: { id?: string } } type Element = unknown }
export declare function jsx(type: unknown, props: unknown): JSX.Element;
export declare function jsxs(type: unknown, props: unknown): JSX.Element;`,
	})
	tests := map[string]struct {
		main string
		want []string
	}{
		"right props": {main: `export const page = <div id="a" />;`},
		"wrong props": {
			main: `export const page = <div id={1} />;`,
			want: []string{"src/main.tsx:1:26: Type 'number' is not assignable to type 'string'."},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.tsx": tt.main})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui"})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Errors)
		})
	}
}

func TestCheck_Aliases(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"src/main.ts":    `import { two } from "@/lib/two"; const s: string = two; console.log(s);`,
		"src/lib/two.ts": `export const two = 2;`,
	})

	got, err := check.Check(t.Context(), check.Config{
		AppDir: app, PkgDir: t.TempDir(),
		Aliases: map[string][]string{"@/*": {filepath.ToSlash(filepath.Join(app, "src")) + "/*"}},
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"src/main.ts:1:40: Type 'number' is not assignable to type 'string'."}, got.Errors,
		"the alias leads to the file, whose type is checked")
}

// A local package's modules are checked with the app, through the alias of
// its name, and import packages from the tree as the app's do.
func TestCheck_LocalPackage(t *testing.T) {
	tree := apptest.App(t, kit)
	repo := apptest.App(t, map[string]string{
		"app/src/main.ts": `import { total } from "@acme/client"; import "@acme/client/bad"; const s: string = total; console.log(s);`,
		"client/mod.ts":   `import { add, type Value } from "kit"; const v: Value = { n: add(1, 2) }; export const total = v.n;`,
		"client/bad.ts":   `export const s: string = 1;`,
	})
	client := filepath.ToSlash(filepath.Join(repo, "client"))

	got, err := check.Check(t.Context(), check.Config{
		AppDir: filepath.Join(repo, "app"), PkgDir: tree,
		Aliases: map[string][]string{"@acme/client": {client + "/mod.ts"}, "@acme/client/bad": {client + "/bad.ts"}},
		Locals:  []string{client},
	})

	require.NoError(t, err)
	assert.Equal(t, []string{
		"src/main.ts:1:72: Type 'number' is not assignable to type 'string'.",
		"../client/bad.ts:1:14: Type 'number' is not assignable to type 'string'.",
	}, got.Errors, "the local package finds kit, its type reaches the app, and its own errors are named relative to the app")
}

// The app imports a JSR package by its own name, and its types import another
// by the name JSR's registry gives it.
func TestCheck_JSR(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"@jsr/x__kit/package.json": `{"name":"@jsr/x__kit","type":"module","exports":{".":{"types":"./mod.d.ts","default":"./mod.js"}}}`,
		"@jsr/x__kit/mod.d.ts":     `export { type Value } from "@jsr/x__dep"; export declare function add(a: number, b: number): number;`,
		"@jsr/x__dep/package.json": `{"name":"@jsr/x__dep","types":"./mod.d.ts"}`,
		"@jsr/x__dep/mod.d.ts":     `export type Value = { n: number };`,
	})
	app := apptest.App(t, map[string]string{
		"src/main.ts": `import { add, type Value } from "@x/kit"; const v: Value = { n: String(add(1, 2)) }; console.log(v);`,
	})

	got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, JSR: map[string]string{"@x/kit": "@jsr/x__kit"}})

	require.NoError(t, err)
	assert.Equal(t, []string{"src/main.ts:1:62: Type 'string' is not assignable to type 'number'."}, got.Errors,
		"the types come from the package in the tree")
}

// A local package imports a JSR package by its own name, from the tree, as
// the app would.
func TestCheck_LocalPackage_JSR(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"@jsr/x__kit/package.json": `{"name":"@jsr/x__kit","type":"module","exports":{".":{"types":"./mod.d.ts","default":"./mod.js"}}}`,
		"@jsr/x__kit/mod.d.ts":     `export declare function add(a: number, b: number): number;`,
	})
	repo := apptest.App(t, map[string]string{
		"app/src/main.ts": `import { total } from "@acme/client"; console.log(total);`,
		"client/mod.ts":   `import { add } from "@x/kit"; export const total: string = add(1, 2);`,
	})
	client := filepath.ToSlash(filepath.Join(repo, "client"))

	got, err := check.Check(t.Context(), check.Config{
		AppDir: filepath.Join(repo, "app"), PkgDir: tree,
		Aliases: map[string][]string{"@acme/client": {client + "/mod.ts"}},
		Locals:  []string{client},
		JSR:     map[string]string{"@x/kit": "@jsr/x__kit"},
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"../client/mod.ts:1:44: Type 'number' is not assignable to type 'string'."}, got.Errors,
		"the local package's node_modules maps the JSR name to the package in the tree")
}

func TestCheck_Sources(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"tsk/package.json": `{"name":"tsk","exports":"./index.ts"}`,
		"tsk/index.ts":     `export const n: number = "not a number";`,
	})
	tests := map[string]struct {
		files map[string]string
		want  []string
	}{
		"javascript only": {files: map[string]string{"src/main.js": `console.log(1);`}},
		"no src":          {files: map[string]string{"index.html": `<p>hi</p>`}},
		"typescript importing javascript": {
			files: map[string]string{
				"src/main.ts": `import { two } from "./two.js"; const s: string = two; console.log(s);`,
				"src/two.js":  `export const two = 2;`,
			},
			want: []string{"src/main.ts:1:39: Type 'number' is not assignable to type 'string'."},
		},
		"a package's own errors are not the app's": {
			files: map[string]string{"src/main.ts": `import { n } from "tsk"; console.log(n);`},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, tt.files)

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Errors)
		})
	}
}

func TestCheck_ClassicJSX(t *testing.T) {
	app := apptest.App(t, map[string]string{"src/main.tsx": `/** @jsx h */
declare global { namespace JSX { interface IntrinsicElements { div: { id?: string } } } }
function h(type: unknown, props: unknown, ...children: unknown[]) { return { type, props, children }; }
export const page = <div id={1} />;`})

	got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir()})

	require.NoError(t, err)
	assert.Equal(t, []string{"src/main.tsx:4:26: Type 'number' is not assignable to type 'string'."}, got.Errors,
		"with no framework, JSX calls the pragma's function, as in dev and build")
}

// preact is preact's package as it lays out preact/compat: the types of some
// entries are outside compat.
var preact = map[string]string{
	"preact/package.json": `{"name":"preact","exports":{
		".":{"types":"./src/index.d.ts","import":"./dist/preact.mjs"},
		"./compat":{"types":"./compat/src/index.d.ts","import":"./compat/dist/compat.mjs"},
		"./compat/client":{"types":"./compat/client.d.ts","import":"./compat/client.mjs"},
		"./compat/jsx-runtime":{"types":"./jsx-runtime/src/index.d.ts","import":"./jsx-runtime/dist/jsxRuntime.mjs"}}}`,
	"preact/src/index.d.ts":             `export declare const h: unknown;`,
	"preact/compat/src/index.d.ts":      `export declare function useState<T>(v: T): [T, (v: T) => void];`,
	"preact/compat/client.d.ts":         `export declare function createRoot(e: Element): { render(v: unknown): void };`,
	"preact/jsx-runtime/src/index.d.ts": `export declare function jsx(type: unknown, props: unknown): unknown;`,
}

func TestCheck_PreactCompat(t *testing.T) {
	tree := apptest.App(t, preact)
	app := apptest.App(t, map[string]string{"src/main.ts": `import { useState } from "react";
import { createRoot } from "react-dom/client";
import { jsx } from "react/jsx-runtime";
import { useState as useShim } from "use-sync-external-store/shim";
console.log(useState(0), createRoot, jsx, useShim);`})
	tests := map[string]struct {
		plugins []string
		want    []string
	}{
		"with the plugin": {plugins: []string{importmap.PreactCompatPlugin}},
		"without it": {
			want: []string{
				"src/main.ts:1:26: Cannot find module 'react' or its corresponding type declarations.",
				"src/main.ts:2:28: Cannot find module 'react-dom/client' or its corresponding type declarations.",
				"src/main.ts:3:21: Cannot find module 'react/jsx-runtime' or its corresponding type declarations.",
				"src/main.ts:4:37: Cannot find module 'use-sync-external-store/shim' or its corresponding type declarations.",
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, Plugins: tt.plugins})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Errors)
		})
	}
}

func TestCheck_BuiltinCSSAssetAndViteEnv(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"src/style.css":       "body { color: red; }\n",
		"src/logo.svg":        "<svg/>\n",
		"src/card.module.css": ".title { color: red; }\n",
		"src/main.ts": `import "./style.css";
import logo from "./logo.svg";
import styles from "./card.module.css";
export const x: string = logo + import.meta.env.MODE + styles.title;
`,
	})
	got, err := check.Check(t.Context(), check.Config{
		AppDir:  filepath.ToSlash(app),
		PkgDir:  filepath.ToSlash(t.TempDir()),
		Plugins: []string{"vite-env"},
	})
	require.NoError(t, err)
	assert.Empty(t, got.Errors)
}
