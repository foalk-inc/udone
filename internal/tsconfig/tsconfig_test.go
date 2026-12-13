package tsconfig

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStandard(t *testing.T) {
	tests := map[string]struct {
		in   string
		want string
	}{
		"line comment":              {in: "{\"a\": 1 // one\n}", want: "{\"a\": 1 \n}"},
		"block comment":             {in: `{/* x */"a": 1}`, want: `{ "a": 1}`},
		"trailing commas":           {in: "{\"a\": [1, 2,\n],\n}", want: "{\"a\": [1, 2\n]\n}"},
		"comment marks in a string": {in: `{"a": "//b/*c*/,]"}`, want: `{"a": "//b/*c*/,]"}`},
		"an escaped quote":          {in: `{"a": "x\"//"}`, want: `{"a": "x\"//"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(standard([]byte(tt.in))))
		})
	}
}

func TestAliases(t *testing.T) {
	app := t.TempDir()
	write := func(name, content string) {
		file := filepath.Join(app, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	write("tsconfig.json", `{"extends": ["./a.json", "./b/base"]}`)
	write("a.json", `{"compilerOptions": {"paths": {"x": ["./ax"]}}}`)
	write("b/base.json", `{"compilerOptions": {"paths": {"y": ["./by"]}}}`)

	got, err := Aliases(app)

	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"y": {filepath.ToSlash(filepath.Join(app, "b", "by"))}}, got)
}

// The tsconfig.json udone 0.4.0 wrote maps each import to types in the cache:
// no aliases of the app.
func TestAliases_WrittenByUdone(t *testing.T) {
	app := t.TempDir()
	content := "// Written by udone from package.json: set compilerOptions in \"udone\" there.\n" +
		`{"compilerOptions":{"paths":{"react":["C:/cache/trees/abc/@types/react/index.d.ts"]}}}`
	require.NoError(t, os.WriteFile(filepath.Join(app, "tsconfig.json"), []byte(content), 0o644))

	got, err := Aliases(app)

	require.NoError(t, err)
	assert.True(t, WrittenByUdone(app))
	assert.Nil(t, got)
}

func TestAliases_AbsoluteAndDiamondExtends(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.json")
	write := func(name, body string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
		require.NoError(t, os.WriteFile(name, []byte(body), 0o644))
	}
	q := func(s string) string {
		b, _ := json.Marshal(s)
		return string(b)
	}
	write(base, `{"compilerOptions":{"baseUrl":`+q(dir)+`,"paths":{"@/*":["src/*"]}}}`)
	write(filepath.Join(dir, "left.json"), `{"extends":`+q(base)+`}`)
	write(filepath.Join(dir, "right.json"), `{"extends":`+q(base)+`}`)
	write(filepath.Join(dir, "tsconfig.json"), `{"extends":["./left.json","./right.json"]}`)

	got, err := Aliases(dir)

	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"@/*": {filepath.ToSlash(filepath.Join(dir, "src")) + "/*"}}, got)
}

// Vite's templates keep the aliases in the project tsconfig.json references
// for src.
func TestAliases_References(t *testing.T) {
	vite := map[string]string{
		"tsconfig.json":      "{\n  \"files\": [],\n  \"references\": [\n    { \"path\": \"./tsconfig.app.json\" },\n    { \"path\": \"./tsconfig.node.json\" },\n  ],\n}",
		"tsconfig.app.json":  "{\n  \"compilerOptions\": {\n    /* Aliases */\n    \"paths\": { \"@/*\": [\"./src/*\"] },\n  },\n  \"include\": [\"src\"],\n}",
		"tsconfig.node.json": `{"compilerOptions": {"paths": {"@/*": ["./config/*"]}}, "include": ["vite.config.ts"]}`,
	}
	tests := map[string]struct {
		files   map[string]string
		want    map[string][]string // targets relative to the app
		wantErr string
	}{
		"Vite's template": {
			files: vite,
			want:  map[string][]string{"@/*": {"src/*"}},
		},
		"paths of its own win": {
			files: with(vite, "tsconfig.json", `{"compilerOptions": {"paths": {"~/*": ["./src/*"]}}, "references": [{"path": "./tsconfig.app.json"}]}`),
			want:  map[string][]string{"~/*": {"src/*"}},
		},
		"a referenced directory, its tsconfig.json": {
			files: map[string]string{
				"tsconfig.json":     `{"files": [], "references": [{"path": "./web"}]}`,
				"web/tsconfig.json": `{"compilerOptions": {"paths": {"@/*": ["../src/*"]}}, "include": ["../src/**/*.tsx"]}`,
			},
			want: map[string][]string{"@/*": {"src/*"}},
		},
		"a project of everything, without include": {
			files: map[string]string{
				"tsconfig.json":     `{"files": [], "references": [{"path": "./tsconfig.all.json"}]}`,
				"tsconfig.all.json": `{"compilerOptions": {"paths": {"@/*": ["./src/*"]}}}`,
			},
			want: map[string][]string{"@/*": {"src/*"}},
		},
		"a project whose include is not src": {
			files: map[string]string{
				"tsconfig.json":      `{"files": [], "references": [{"path": "./tsconfig.node.json"}]}`,
				"tsconfig.node.json": `{"compilerOptions": {"paths": {"@/*": ["./src/*"]}}, "include": ["vite.config.ts", "*.ts"]}`,
			},
		},
		"two projects of src with the same paths": {
			files: with(vite, "tsconfig.json", `{"files": [], "references": [{"path": "./tsconfig.app.json"}, {"path": "./tsconfig.test.json"}]}`,
				"tsconfig.test.json", `{"compilerOptions": {"paths": {"@/*": ["./src/*"]}}, "include": ["src/**/*.test.ts"]}`),
			want: map[string][]string{"@/*": {"src/*"}},
		},
		"two projects of src with different paths": {
			files: with(vite, "tsconfig.json", `{"files": [], "references": [{"path": "./tsconfig.app.json"}, {"path": "./tsconfig.test.json"}]}`,
				"tsconfig.test.json", `{"compilerOptions": {"paths": {"@/*": ["./test/*"]}}, "include": ["**/*.test.ts"]}`),
			wantErr: "tsconfig.app.json and tsconfig.test.json",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := t.TempDir()
			for name, content := range tt.files {
				file := filepath.Join(app, filepath.FromSlash(name))
				require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
				require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
			}

			got, err := Aliases(app)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			var want map[string][]string
			for alias, targets := range tt.want {
				if want == nil {
					want = map[string][]string{}
				}
				for _, target := range targets {
					want[alias] = append(want[alias], filepath.ToSlash(filepath.Join(app, target)))
				}
			}
			assert.Equal(t, want, got)
		})
	}
}

// with is files with the name and content pairs of more in place.
func with(files map[string]string, more ...string) map[string]string {
	out := maps.Clone(files)
	for i := 0; i+1 < len(more); i += 2 {
		out[more[i]] = more[i+1]
	}
	return out
}

func TestRead_UnterminatedBlockComment(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "tsconfig.json")
	require.NoError(t, os.WriteFile(p, []byte(`{"compilerOptions":{}} /* unterminated`), 0o644))

	_, err := Read(p)

	assert.Error(t, err)
}
