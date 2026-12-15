package build

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrict(t *testing.T) {
	tests := map[string]struct {
		source string
		want   bool
	}{
		"directive":              {source: `"use strict"; exports.a = 1;`, want: true},
		"single quotes":          {source: `'use strict'`, want: true},
		"after a license header": {source: "/**\n * @license x\n */\n\"use strict\";", want: true},
		"after line comments":    {source: "// a\n// b\n\"use strict\";", want: true},
		"after a hashbang":       {source: "#!/usr/bin/env node\n'use strict';", want: true},
		"none":                   {source: `exports.a = 1; "use strict";`, want: false},
		"empty":                  {source: ``, want: false},
		"unclosed comment":       {source: `/* "use strict"`, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, strict([]byte(tt.source)))
		})
	}
}

func TestJoinedFiles(t *testing.T) {
	tests := map[string]struct {
		made importmap.Map
		want map[string][]string
	}{
		"what only the entry reaches joins it": {
			made: importmap.Map{
				Imports:  map[string]string{"a": "a@1.0.0/index.js"},
				CommonJS: []string{"a"},
				Requires: map[string]map[string]string{
					"a@1.0.0/index.js": {"./x.js": "a@1.0.0/x.js", "./y.js": "a@1.0.0/y.js"},
					"a@1.0.0/x.js":     {"./y.js": "a@1.0.0/y.js"},
					"a@1.0.0/y.js":     {"./data.json": "a@1.0.0/data.json"},
				},
			},
			want: map[string][]string{"a@1.0.0/index.js": {"a@1.0.0/x.js", "a@1.0.0/y.js"}},
		},
		"what two entries reach keeps its own": {
			made: importmap.Map{
				Imports:  map[string]string{"a": "a@1.0.0/index.js", "a/b": "a@1.0.0/b.js"},
				CommonJS: []string{"a", "a/b"},
				Requires: map[string]map[string]string{
					"a@1.0.0/index.js":  {"./shared.js": "a@1.0.0/shared.js"},
					"a@1.0.0/b.js":      {"./shared.js": "a@1.0.0/shared.js"},
					"a@1.0.0/shared.js": {"./deep.js": "a@1.0.0/deep.js"},
					"a@1.0.0/deep.js":   {},
				},
			},
			want: map[string][]string{
				"a@1.0.0/index.js":  nil,
				"a@1.0.0/b.js":      nil,
				"a@1.0.0/shared.js": {"a@1.0.0/deep.js"},
			},
		},
		"a file another package requires keeps its own": {
			made: importmap.Map{
				Imports:  map[string]string{"@s/a": "@s/a@1.0.0/index.js"},
				CommonJS: []string{"@s/a"},
				Requires: map[string]map[string]string{
					"@s/a@1.0.0/index.js": {"b": "b@2.0.0/index.js", "./x.js": "@s/a@1.0.0/x.js"},
					"@s/a@1.0.0/x.js":     {},
					"b@2.0.0/index.js":    {"./y.js": "b@2.0.0/y.js"},
					"b@2.0.0/y.js":        {},
				},
			},
			want: map[string][]string{
				"@s/a@1.0.0/index.js": {"@s/a@1.0.0/x.js"},
				"b@2.0.0/index.js":    {"b@2.0.0/y.js"},
			},
		},
		"a file an ES module imports keeps its own": {
			made: importmap.Map{
				Imports:  map[string]string{"ee": "ee@1.0.0/index.mjs"},
				Relative: []string{"ee@1.0.0/index.js"},
				Requires: map[string]map[string]string{
					"ee@1.0.0/index.js": {"./impl.js": "ee@1.0.0/impl.js"},
					"ee@1.0.0/impl.js":  {},
				},
			},
			want: map[string][]string{"ee@1.0.0/index.js": {"ee@1.0.0/impl.js"}},
		},
		"a file nothing reaches keeps its own": {
			made: importmap.Map{
				Requires: map[string]map[string]string{"a@1.0.0/lone.js": {}},
			},
			want: map[string][]string{"a@1.0.0/lone.js": nil},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, joinedFiles(&tt.made))
		})
	}
}

func TestJoinESModules(t *testing.T) {
	tests := map[string]struct {
		codes   map[string]string
		imports map[string]string
		want    []string // the files joined to another's module
		entry   string   // what the module of a's entry holds
	}{
		"what only the entry imports joins it": {
			codes: map[string]string{
				"a@1.0.0/index.js": `import{x}from"./x.js";export const a=x;`,
				"a@1.0.0/x.js":     `export const x=1;`,
			},
			imports: map[string]string{"a": "a@1.0.0/index.js"},
			want:    []string{"a@1.0.0/x.js"},
			entry:   "export",
		},
		"an import of a file outside the module is relative to the module": {
			codes: map[string]string{
				"a@1.0.0/index.js":  `import{x}from"./lib/x.js";export const a=x;`,
				"a@1.0.0/lib/x.js":  `import d from"../data.json"with{type:"json"};export const x=d;`,
				"a@1.0.0/data.json": `{}`,
			},
			imports: map[string]string{"a": "a@1.0.0/index.js"},
			want:    []string{"a@1.0.0/lib/x.js"},
			entry:   `from"./data.json"with{type:"json"}`,
		},
		"a module in a cycle with another keeps its files apart": {
			codes: map[string]string{
				"a@1.0.0/index.js": `import{x}from"./x.js";export const a=x;`,
				"a@1.0.0/x.js":     `import{b}from"./b.js";export const x=b;`,
				"a@1.0.0/b.js":     `import{a}from"./index.js";export const b=1;export const c=()=>a;`,
			},
			imports: map[string]string{"a": "a@1.0.0/index.js", "a/b": "a@1.0.0/b.js"},
		},
		"a file that reads import.meta keeps its own": {
			codes: map[string]string{
				"a@1.0.0/index.js":  `import{w}from"./wasm.js";export const a=w;`,
				"a@1.0.0/wasm.js":   `export const w=new URL("./a.wasm",import.meta.url);`,
				"a@1.0.0/other.js":  `export const o=1;`,
				"a@1.0.0/entry2.js": `import{o}from"./other.js";export const e=o;`,
			},
			imports: map[string]string{"a": "a@1.0.0/index.js", "a/2": "a@1.0.0/entry2.js"},
			want:    []string{"a@1.0.0/other.js"},
		},
		"a file with an import of no known file keeps its own": {
			codes: map[string]string{
				"a@1.0.0/index.js":     `import{x}from"./lib/x.js";export const a=x;`,
				"a@1.0.0/lib/x.js":     `import"./missing.js";export const x=1;`,
				"a@1.0.0/lib/other.js": `export const y=1;`,
			},
			imports: map[string]string{"a": "a@1.0.0/index.js"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			codes := map[string][]byte{}
			made := &importmap.Map{Imports: tt.imports, Integrity: map[string]string{}}
			for file, code := range tt.codes {
				codes[file] = []byte(code)
				made.Integrity[file] = ""
			}

			removed, err := joinESModules(codes, made, nil)

			require.NoError(t, err)
			assert.Equal(t, tt.want, removed)
			for _, f := range removed {
				assert.NotContains(t, codes, f)
			}
			assert.Contains(t, string(codes["a@1.0.0/index.js"]), tt.entry)
		})
	}
}

// A barrel's wrapper holds the files only it reaches, so the page loads one
// module for the names it imports. The entry it replaces is not loaded.
func TestJoinESModules_Barrel(t *testing.T) {
	codes := map[string]string{
		"icons@1.0.0/a.js":      `import{make}from"./make.js";export default make("a");`,
		"icons@1.0.0/b.js":      `import{make}from"./make.js";export default make("b");`,
		"icons@1.0.0/make.js":   `import{shared}from"./shared.js";export const make=n=>n+shared;`,
		"icons@1.0.0/shared.js": `export const shared=1;`,
		"icons@1.0.0/other.js":  `import{shared}from"./shared.js";export const other=shared;`,
	}
	tests := map[string]struct {
		module  string
		imports map[string]string
		want    []string // the files joined to the wrapper
		holds   []string // what the wrapper holds
		names   map[string]string
	}{
		"the files only it reaches": {
			module:  `export{default as A}from"udone:icons/a.js";`,
			imports: map[string]string{"icons": "icons@1.0.0/index.js", "udone:icons/a.js": "icons@1.0.0/a.js"},
			want:    []string{"icons@1.0.0/a.js", "icons@1.0.0/make.js", "icons@1.0.0/shared.js"},
			holds:   []string{`"a"`},
			names:   map[string]string{"icons": "icons@1.0.0/index.js"},
		},
		"a file another module reaches by a specifier": {
			module: `export{default as A}from"udone:icons/a.js";`,
			imports: map[string]string{
				"icons": "icons@1.0.0/index.js", "udone:icons/a.js": "icons@1.0.0/a.js", "icons/other": "icons@1.0.0/other.js",
			},
			want:  []string{"icons@1.0.0/a.js", "icons@1.0.0/make.js"},
			holds: []string{`"a"`, `from"udone:icons/shared.js"`},
			names: map[string]string{
				"icons": "icons@1.0.0/index.js", "icons/other": "icons@1.0.0/other.js", "udone:icons/shared.js": "icons@1.0.0/shared.js",
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			files := map[string][]byte{}
			made := &importmap.Map{
				Imports:   maps.Clone(tt.imports),
				Integrity: map[string]string{},
				Barrels:   map[string]importmap.Barrel{"icons": {Names: []string{"A"}, Module: tt.module}},
			}
			for file, code := range codes {
				files[file] = []byte(code)
				made.Integrity[file] = ""
			}

			removed, err := joinESModules(files, made, nil)

			require.NoError(t, err)
			assert.Equal(t, tt.want, removed)
			for _, want := range tt.holds {
				assert.Contains(t, made.Barrels["icons"].Module, want)
			}
			assert.NotContains(t, made.Barrels["icons"].Module, `"b"`, "the app does not import B")
			assert.Equal(t, tt.names, made.Imports)
		})
	}
}

// The wrapper of a package that declares its side effects is joined once,
// shaken, after the map names its joined files no more: it still finds them.
func TestJoinESModules_ShakenBarrel(t *testing.T) {
	codes := map[string]string{
		"icons@1.0.0/a.js":    `import{make}from"./make.js";export default make("a");`,
		"icons@1.0.0/b.js":    `import{make}from"./make.js";export default make("b");`,
		"icons@1.0.0/make.js": `export const make=n=>n+"-mark";`,
	}
	files := map[string][]byte{}
	made := &importmap.Map{
		Imports:   map[string]string{"icons": "icons@1.0.0/index.js", "udone:icons/a.js": "icons@1.0.0/a.js"},
		Integrity: map[string]string{},
		Barrels:   map[string]importmap.Barrel{"icons": {Names: []string{"A"}, Module: `export{default as A}from"udone:icons/a.js";`}},
	}
	for file, code := range codes {
		files[file] = []byte(code)
		made.Integrity[file] = ""
	}
	sh := &shaker{effects: sideEffects{"icons@1.0.0": {all: true}}}
	removed, err := joinESModules(files, made, sh)
	require.NoError(t, err)

	_, err = sh.run([][]byte{[]byte(`import{A}from"icons";console.log(A);`)})

	require.NoError(t, err)
	assert.Equal(t, []string{"icons@1.0.0/a.js", "icons@1.0.0/make.js"}, removed)
	assert.Contains(t, made.Barrels["icons"].Module, `"a"`)
	assert.Contains(t, made.Barrels["icons"].Module, `-mark`)
	assert.NotContains(t, made.Barrels["icons"].Module, "udone:", "it imports no file by a specifier")
}

// hostPackages minifies the files at once, and fails as it would one at a
// time: with the error of the first file, in the files' order, that has one.
func TestHostPackages_FirstError(t *testing.T) {
	tree := t.TempDir()
	made := &importmap.Map{Imports: map[string]string{}, Integrity: map[string]string{}}
	for _, name := range []string{"a", "b", "c", "d"} {
		code := []byte("export const " + name + " = 1;")
		require.NoError(t, os.MkdirAll(filepath.Join(tree, name), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(tree, name, "index.js"), code, 0o644))
		made.Imports[name] = name + "@1.0.0/index.js"
		made.Integrity[name+"@1.0.0/index.js"] = integrity(code)
	}
	made.Integrity["b@1.0.0/index.js"] = "sha384-other"
	made.Integrity["d@1.0.0/index.js"] = "sha384-other"

	_, err := hostPackages(tree, minifier{}, made, "")

	assert.EqualError(t, err, "b@1.0.0/index.js in the cache does not match js.importmap.json; delete "+tree+" and build again")
}

// A module that no shaken module imports any more is no file of the
// output: the record neither preloads, maps, redirects nor hashes it.
func TestHostedPackages_Shake_Dropped(t *testing.T) {
	codes := map[string]string{
		"a.js":      `import{x}from"./shared.js";export const a="a-mark";export const a2=()=>x;`,
		"b.js":      `import{x}from"./shared.js";export const b=()=>x,b2="b2-mark";`,
		"shared.js": `export const x="x-mark";`,
	}
	tree := t.TempDir()
	made := &importmap.Map{
		Imports:   map[string]string{"p/a": "p@1.0.0/a.js", "p/b": "p@1.0.0/b.js"},
		Integrity: map[string]string{},
		Redirects: map[string]string{"p@1.0.0/shared": "p@1.0.0/shared.js"},
		Preload:   []string{"p@1.0.0/a.js", "p@1.0.0/b.js", "p@1.0.0/shared.js"},
	}
	require.NoError(t, os.MkdirAll(filepath.Join(tree, "p"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tree, "p", "package.json"), []byte(`{"name":"p","sideEffects":false}`), 0o644))
	for name, code := range codes {
		require.NoError(t, os.WriteFile(filepath.Join(tree, "p", name), []byte(code), 0o644))
		made.Integrity["p@1.0.0/"+name] = integrity([]byte(code))
	}
	hosted, err := hostPackages(tree, minifier{}, made, "")
	require.NoError(t, err)

	err = hosted.shake([][]byte{[]byte(`import{a}from"p/a";import{b2}from"p/b";console.log(a,b2);`)})

	require.NoError(t, err)
	assert.NotContains(t, hosted.codes, "p@1.0.0/shared.js")
	assert.NotContains(t, hosted.made.Integrity, "p@1.0.0/shared.js")
	assert.Equal(t, []string{"p@1.0.0/a.js", "p@1.0.0/b.js"}, hosted.made.Preload)
	assert.Empty(t, hosted.made.Redirects)
	assert.Equal(t, map[string]string{"p/a": "p@1.0.0/a.js", "p/b": "p@1.0.0/b.js"}, hosted.made.Imports)
}

func TestPackageDir(t *testing.T) {
	tests := map[string]struct {
		file string
		want string
	}{
		"plain":  {file: "react@19.0.0/cjs/react.js", want: "react@19.0.0"},
		"scoped": {file: "@s/a@1.0.0/index.js", want: "@s/a@1.0.0"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, packageDir(tt.file))
		})
	}
}

func TestMinifier_Minify(t *testing.T) {
	m := minifier{dir: t.TempDir(), esbuild: "v1"}
	source := []byte(`"use strict"; if (process.env.NODE_ENV !== "production") { exports.debug = true; } exports.answer = 42;`)
	uncached, err := minifier{}.minify("a@1.0.0/index.js", source, api.FormatCommonJS)
	require.NoError(t, err)

	first, err := m.minify("a@1.0.0/index.js", source, api.FormatCommonJS)

	require.NoError(t, err)
	assert.Equal(t, string(uncached), string(first), "keeping it changes nothing")
	kept, err := filepath.Glob(filepath.Join(m.dir, "*.js"))
	require.NoError(t, err)
	require.Len(t, kept, 1)
	require.NoError(t, os.WriteFile(kept[0], []byte("from the cache"), 0o644))
	again, err := m.minify("a@1.0.0/index.js", source, api.FormatCommonJS)
	require.NoError(t, err)
	assert.Equal(t, "from the cache", string(again), "the same source is read, not minified")
	tests := map[string]struct {
		m      minifier
		source []byte
		format api.Format
	}{
		"another source":  {m: m, source: append(source, ' '), format: api.FormatCommonJS},
		"other options":   {m: m, source: source, format: api.FormatESModule},
		"another esbuild": {m: minifier{dir: m.dir, esbuild: "v2"}, source: source, format: api.FormatCommonJS},
		"no esbuild":      {m: minifier{dir: m.dir}, source: source, format: api.FormatCommonJS},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code, err := tt.m.minify("a@1.0.0/index.js", tt.source, tt.format)

			require.NoError(t, err)
			assert.NotEqual(t, "from the cache", string(code))
		})
	}
}
