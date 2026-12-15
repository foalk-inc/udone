package build

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		"dual .js and .mjs with same stem": {
			codes: map[string]string{
				"a@1.0.0/index.js":  `import{x}from"./x.js";export const a=x;`,
				"a@1.0.0/index.mjs": `export const m=1;`,
				"a@1.0.0/x.js":      `export const x=1;`,
			},
			imports: map[string]string{"a": "a@1.0.0/index.js", "a/mjs": "a@1.0.0/index.mjs"},
			want:    []string{"a@1.0.0/x.js"},
			entry:   "export",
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

			removed, err := joinESModules(t.Context(), codes, made)

			require.NoError(t, err)
			assert.Equal(t, tt.want, removed)
			for _, f := range removed {
				assert.NotContains(t, codes, f)
			}
			assert.Contains(t, string(codes["a@1.0.0/index.js"]), tt.entry)
		})
	}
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

func TestHostedPath(t *testing.T) {
	tests := map[string]struct {
		file, want string
	}{
		"a package":             {file: "react@19.3.1/cjs/react.production.js", want: "react/19.3.1/cjs/react.production.js"},
		"a scoped package":      {file: "@radix-ui/react-dialog@1.1.0/dist/index.mjs", want: "radix-ui/react-dialog/1.1.0/dist/index.mjs"},
		"an @ in a file's name": {file: "icons@2.0.0/logo@2x.png", want: "icons/2.0.0/logo@2x.png"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, hostedPath(tt.file))
		})
	}
}

// Two package files that one path would hold are an error, not one lost.
func TestHostFiles_Clash(t *testing.T) {
	codes := map[string][]byte{"@a/1.0.0@2.0.0/x.js": nil, "a@1.0.0/2.0.0/x.js": nil}

	err := hostFiles(&importmap.Map{}, codes)

	assert.ErrorContains(t, err, "would both be written as a/1.0.0/2.0.0/x.js")
}

func TestJoinESModules_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	codes := map[string][]byte{"a@1.0.0/index.js": []byte(`export const a = 1;`)}
	made := &importmap.Map{Imports: map[string]string{"a": "a@1.0.0/index.js"}, Integrity: map[string]string{"a@1.0.0/index.js": ""}}

	_, err := joinESModules(ctx, codes, made)

	assert.ErrorIs(t, err, context.Canceled)
}

func TestHostPackages_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	made := &importmap.Map{
		Imports:   map[string]string{"a": "a@1.0.0/index.js"},
		Integrity: map[string]string{"a@1.0.0/index.js": "sha384-x"},
	}

	_, err := hostPackages(ctx, t.TempDir(), minifier{}, made)

	assert.ErrorIs(t, err, context.Canceled)
}
