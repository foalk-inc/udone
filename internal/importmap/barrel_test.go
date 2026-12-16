package importmap_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const barrelEntry = `export { default as A, default as AIcon } from "./a.js";
export { default as B } from "./b";
export { helper } from "./helper.js";`

// makeIcons records an app that imports the package "icons", published with
// the manifest and entry given.
func makeIcons(t *testing.T, manifest, entry, main string) *importmap.Record {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	t.Cleanup(cancel)
	p, _ := npmtest.Package(t, "icons", "1.0.0", map[string]string{
		"package.json": manifest,
		"index.js":     entry,
		"a.js":         `export default "a";`,
		"b.js":         `export default "b";`,
		"helper.js":    `export const helper = 1;`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": main})

	made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, []npm.Package{p}, nil, nil)

	require.NoError(t, err)
	return made
}

func TestMake_Barrel(t *testing.T) {
	manifest := `{"name":"icons","version":"1.0.0","type":"module","main":"index.js","sideEffects":false}`

	made := makeIcons(t, manifest, barrelEntry, `import { AIcon, helper as h } from "icons"; console.log(AIcon, h);`)

	require.Contains(t, made.Barrels, "icons")
	assert.Equal(t, []string{"AIcon", "helper"}, made.Barrels["icons"].Names)
	assert.Contains(t, made.Barrels["icons"].Module, `"udone:icons/a.js"`)
	assert.Equal(t, "icons@1.0.0/a.js", made.Imports["udone:icons/a.js"])
	assert.Contains(t, made.Integrity, "icons@1.0.0/a.js")
	assert.NotContains(t, made.Integrity, "icons@1.0.0/b.js", "the app does not use B")
	assert.NotContains(t, made.Integrity, "icons@1.0.0/index.js", "the wrapper replaces the entry")
	assert.ElementsMatch(t, []string{"icons@1.0.0/a.js", "icons@1.0.0/helper.js"}, made.Production.Preload)

	head, err := made.Head(below("https://cdn.test/npm/"), below("/@udone/"), "development")
	require.NoError(t, err)
	assert.Contains(t, head, `"icons":"/@udone/barrel/icons.js"`)
	assert.Contains(t, head, `"udone:icons/a.js":"https://cdn.test/npm/icons@1.0.0/a.js"`)
}

// An entry may leave out the extension, as bundlers allow.
func TestMake_Barrel_NoExtension(t *testing.T) {
	manifest := `{"name":"icons","version":"1.0.0","type":"module","main":"index.js","sideEffects":false}`

	made := makeIcons(t, manifest, barrelEntry, `import { B } from "icons"; console.log(B);`)

	assert.Equal(t, "icons@1.0.0/b.js", made.Imports["udone:icons/b"])
	assert.NotContains(t, made.Integrity, "icons@1.0.0/a.js")
}

// Without the marker, or when a wrapper could behave differently from the
// entry, the package loads as published.
func TestMake_NotABarrel(t *testing.T) {
	marked := `{"name":"icons","version":"1.0.0","type":"module","main":"index.js","sideEffects":false}`
	named := `import { A } from "icons"; console.log(A);`
	tests := map[string]struct {
		manifest, entry, main string
	}{
		"not marked free of side effects": {
			manifest: `{"name":"icons","version":"1.0.0","type":"module","main":"index.js"}`,
			entry:    barrelEntry,
			main:     named,
		},
		"imported as a namespace": {
			manifest: marked, entry: barrelEntry,
			main: `import * as icons from "icons"; console.log(icons);`,
		},
		"also imported with import()": {
			manifest: marked, entry: barrelEntry,
			main: `import { A } from "icons"; console.log(A, import("icons"));`,
		},
		"entry with code of its own": {
			manifest: marked,
			entry:    barrelEntry + `export const own = [1].map(String);`,
			main:     `import { A, own } from "icons"; console.log(A, own);`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			made := makeIcons(t, tt.manifest, tt.entry, tt.main)

			assert.Empty(t, made.Barrels)
			assert.Equal(t, "icons@1.0.0/index.js", made.Imports["icons"])
			assert.Contains(t, made.Integrity, "icons@1.0.0/b.js")
		})
	}
}

func TestMap_Stale(t *testing.T) {
	made := importmap.Map{Barrels: map[string]importmap.Barrel{"icons": {Names: []string{"A", "B"}}}}
	tests := map[string]struct {
		names []string
		want  []string
	}{
		"a name fewer":        {names: []string{"A"}},
		"a new name":          {names: []string{"A", "C"}, want: []string{"icons"}},
		"now used as a whole": {names: []string{"*"}, want: []string{"icons"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := made.Stale(&importmap.App{Names: map[string][]string{"icons": tt.names}})

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestWalkApp_Names(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	app := apptest.App(t, map[string]string{
		"index.html": mainPage,
		"src/main.tsx": `import D, { a as b, c } from "one";
import { a } from "one";
import * as two from "two";
export * from "three";
export { d } from "four";
import "five";
console.log(D, a, b, c, two, import("six"));`,
	})
	entries, err := importmap.Entries(app)
	require.NoError(t, err)

	got, err := importmap.WalkApp(ctx, wasmtest.Helper(t), app, entries)

	require.NoError(t, err)
	assert.Equal(t, []string{"a", "c", "default"}, got.Names["one"])
	assert.Equal(t, []string{"*"}, got.Names["two"])
	assert.Equal(t, []string{"*"}, got.Names["three"])
	assert.Equal(t, []string{"d"}, got.Names["four"])
	assert.Empty(t, got.Names["five"])
	assert.Equal(t, []string{"*"}, got.Names["six"])
	assert.Equal(t, map[string]string{"two": "src/main.tsx", "three": "src/main.tsx", "six": "src/main.tsx"}, got.Whole)
}

// The browser requires every name a module imports, used or not.
func TestWalkApp_Names_Unused(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	app := apptest.App(t, map[string]string{
		"index.html":   mainPage,
		"src/main.tsx": `import "./other.js";`,
		"src/other.js": `import { used, unused } from "one"; import { never } from "two"; console.log(used);`,
	})
	entries, err := importmap.Entries(app)
	require.NoError(t, err)

	got, err := importmap.WalkApp(ctx, wasmtest.Helper(t), app, entries)

	require.NoError(t, err)
	assert.Equal(t, []string{"unused", "used"}, got.Names["one"])
	assert.Equal(t, []string{"never"}, got.Names["two"])
}

// A package's name as a string, such as a class name, is not an import: only
// the forms that load the module as a whole count as using it whole.
func TestWalkApp_Names_String(t *testing.T) {
	tests := map[string]struct {
		main  string
		want  []string
		whole bool
	}{
		"a JSX attribute": {
			main: `import { A } from "one";
export const Icon = () => <svg class="one"><A class="one" /></svg>;`,
			want: []string{"A"},
		},
		"a plain string": {
			main: `import { A } from "one";
console.log(A, "one", ["one"], { one: "one" });`,
			want: []string{"A"},
		},
		"a string and import * as": {
			main: `import { A } from "one";
import * as all from "one";
console.log(A, all, "one");`,
			want: []string{"*", "A"}, whole: true,
		},
		"a string and export * from": {
			main: `import { A } from "one";
export * from "one";
console.log(A, "one");`,
			want: []string{"*", "A"}, whole: true,
		},
		"a string and export * as": {
			main: `import { A } from "one";
export * as all from "one";
console.log(A, "one");`,
			want: []string{"*", "A"}, whole: true,
		},
		"a string and import()": {
			main: `import { A } from "one";
console.log(A, "one", import("one"));`,
			want: []string{"*", "A"}, whole: true,
		},
		"a string and require": {
			main: `import { A } from "one";
console.log(A, "one", require("one"));`,
			want: []string{"*", "A"}, whole: true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
			defer cancel()
			app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": tt.main})
			entries, err := importmap.Entries(app)
			require.NoError(t, err)

			got, err := importmap.WalkApp(ctx, wasmtest.Helper(t), app, entries)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Names["one"])
			if tt.whole {
				assert.Equal(t, map[string]string{"one": "src/main.tsx"}, got.Whole)
			} else {
				assert.Empty(t, got.Whole)
			}
		})
	}
}

// An import map is for the whole page: a barrel that a package imports too
// must stay as published, or the package would find names missing.
func TestMake_Barrel_ImportedByAPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	icons, _ := npmtest.Package(t, "icons", "1.0.0", map[string]string{
		"package.json": `{"name":"icons","version":"1.0.0","type":"module","main":"index.js","sideEffects":false}`,
		"index.js":     barrelEntry,
		"a.js":         `export default "a";`,
		"b.js":         `export default "b";`,
		"helper.js":    `export const helper = 1;`,
	})
	widget, _ := npmtest.Package(t, "widget", "1.0.0", map[string]string{
		"package.json": `{"name":"widget","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `import { B } from "icons"; export const widget = B;`,
	})
	packages := []npm.Package{icons, widget}
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, packages))
	app := apptest.App(t, map[string]string{
		"index.html":   mainPage,
		"src/main.tsx": `import { A } from "icons"; import { widget } from "widget"; console.log(A, widget);`,
	})

	made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, packages, nil, nil)

	require.NoError(t, err)
	assert.Empty(t, made.Barrels)
	assert.Empty(t, made.Production.Barrels)
	assert.Equal(t, "icons@1.0.0/index.js", made.Imports["icons"])
}

// A JSR package that is a barrel gets its wrapper under the name the app
// imports it by.
func TestMake_Barrel_JSR(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	p, _ := npmtest.Package(t, "@jsr/x__icons", "1.0.0", map[string]string{
		"package.json": `{"name":"@jsr/x__icons","type":"module","exports":"./index.js","sideEffects":false}`,
		"index.js":     barrelEntry,
		"a.js":         `export default "a";`,
		"b.js":         `export default "b";`,
		"helper.js":    `export const helper = 1;`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": `import { A } from "@x/icons"; console.log(A);`})
	jsr := map[string]string{"@x/icons": "@jsr/x__icons"}

	made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, []npm.Package{p}, jsr, nil)

	require.NoError(t, err)
	require.Contains(t, made.Barrels, "@x/icons")
	assert.Equal(t, "@jsr/x__icons@1.0.0/a.js", made.Imports["udone:@jsr/x__icons/a.js"])
	assert.NotContains(t, made.Integrity, "@jsr/x__icons@1.0.0/b.js", "the app does not use B")
}
