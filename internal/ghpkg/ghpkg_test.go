package ghpkg

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSpec(t *testing.T) {
	tests := map[string]struct {
		name, declared string
		want           Spec
		wantString     string
		wantErr        string
	}{
		"canonical caret":         {name: "github.com/acme/greet", declared: "git:^1.2.0", want: Spec{Host: "github.com", Path: "acme/greet", Range: "^1.2.0"}, wantString: "git:^1.2.0"},
		"canonical tilde":         {name: "github.com/acme/greet", declared: "git:~1.2.0", want: Spec{Host: "github.com", Path: "acme/greet", Range: "~1.2.0"}, wantString: "git:~1.2.0"},
		"canonical gte":           {name: "github.com/acme/greet", declared: "git:>=1.2.0", want: Spec{Host: "github.com", Path: "acme/greet", Range: ">=1.2.0"}, wantString: "git:>=1.2.0"},
		"canonical star":          {name: "github.com/acme/greet", declared: "git:*", want: Spec{Host: "github.com", Path: "acme/greet", Range: "*"}, wantString: "git:*"},
		"canonical exact num":     {name: "github.com/acme/greet", declared: "git:1.2.0", want: Spec{Host: "github.com", Path: "acme/greet", Range: "1.2.0"}, wantString: "git:1.2.0"},
		"canonical tag":           {name: "github.com/acme/greet", declared: "git:v1.2.0", want: Spec{Host: "github.com", Path: "acme/greet", Tag: "v1.2.0"}, wantString: "git:v1.2.0"},
		"canonical prerelease":    {name: "github.com/acme/greet", declared: "git:v1.2.0-rc.1", want: Spec{Host: "github.com", Path: "acme/greet", Tag: "v1.2.0-rc.1"}, wantString: "git:v1.2.0-rc.1"},
		"gitlab nested":           {name: "gitlab.com/org/team/repo", declared: "git:^1.0.0", want: Spec{Host: "gitlab.com", Path: "org/team/repo", Range: "^1.0.0"}, wantString: "git:^1.0.0"},
		"self-hosted":             {name: "git.example.com/team/internal", declared: "git:v2.0.0", want: Spec{Host: "git.example.com", Path: "team/internal", Tag: "v2.0.0"}, wantString: "git:v2.0.0"},
		"localhost host":          {name: "localhost/team/repo", declared: "git:v1.0.0", want: Spec{Host: "localhost", Path: "team/repo", Tag: "v1.0.0"}, wantString: "git:v1.0.0"},
		"legacy github":           {name: "greet", declared: "github:acme/greet#v1.2.0", wantErr: `"github.com/acme/greet": "git:v1.2.0"`},
		"legacy github matching":  {name: "github.com/acme/greet", declared: "github:acme/greet#v1.2.0", wantErr: `"github.com/acme/greet": "git:v1.2.0"`},
		"legacy git+https":        {name: "greet", declared: "git+https://github.com/acme/greet.git#semver:^1.2.0", wantErr: `"github.com/acme/greet": "git:^1.2.0"`},
		"legacy gitlab":           {name: "gitlab.com/org/team/repo", declared: "gitlab:org/team/repo#semver:^1.0.0", wantErr: `"gitlab.com/org/team/repo": "git:^1.0.0"`},
		"legacy github shorthand": {name: "acme/greet", declared: "github:^1.2.0", wantErr: `"github.com/acme/greet": "git:^1.2.0"`},
		"non-canonical key":       {name: "greet", declared: "git:^1.2.0", wantErr: "canonical host/path name"},
		"trailing .git":           {name: "github.com/acme/greet.git", declared: "git:^1.2.0", wantErr: "canonical host/path name"},
		"traversal":               {name: "github.com/../etc", declared: "git:^1.2.0", wantErr: "canonical host/path name"},
		"branch rejected":         {name: "github.com/acme/greet", declared: "git:main", wantErr: "a branch is not a version"},
		"empty ref":               {name: "github.com/acme/greet", declared: "git:", wantErr: "a branch is not a version"},
		"no hash":                 {name: "github.com/acme/greet", declared: "github:acme/greet", wantErr: `declare a git package as "<host>/<path>": "git:<version>"`},
		"range unread":            {name: "github.com/acme/greet", declared: "git:^1.0.0 || ^2.0.0", wantErr: "only ^x.y.z"},
		"semver range unread":     {name: "github.com/acme/greet", declared: "git:semver:1.x || 2", wantErr: "only ^x.y.z"},
		"npm dependency":          {name: "greet", declared: "^1.2.0", wantErr: `declare a git package as "<host>/<path>": "git:<version>"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := ParseSpec(tt.name, tt.declared)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantString, got.String())
		})
	}
}

func TestSpec_Pick(t *testing.T) {
	tags := map[string]string{
		"v0.9.0": "c09", "v1.0.0": "c100", "v1.1.0": "c110", "v1.1.5": "c115", "v1.2.0-rc.1": "crc",
		"v2.0.0": "c200", "latest": "cl", "v1.3": "c13",
	}
	tests := map[string]struct {
		declared          string
		tag, commit, want string
		wantErr           string
	}{
		"exact tag":               {declared: "git:v1.1.0", tag: "v1.1.0", commit: "c110", want: "1.1.0"},
		"exact numeric":           {declared: "git:1.1.0", tag: "v1.1.0", commit: "c110", want: "1.1.0"},
		"caret: newest of 1":      {declared: "git:^1.0.0", tag: "v1.1.5", commit: "c115", want: "1.1.5"},
		"tilde":                   {declared: "git:~1.0.0", tag: "v1.0.0", commit: "c100", want: "1.0.0"},
		"caret below 1":           {declared: "git:^0.9.0", tag: "v0.9.0", commit: "c09", want: "0.9.0"},
		"any":                     {declared: "git:*", tag: "v2.0.0", commit: "c200", want: "2.0.0"},
		"exact prerelease by tag": {declared: "git:v1.2.0-rc.1", tag: "v1.2.0-rc.1", commit: "crc", want: "1.2.0-rc.1"},
		"no such tag":             {declared: "git:v9.0.0", wantErr: "no tag v9.0.0"},
		"none in range":           {declared: "git:^3.0.0", wantErr: "no tag in the range"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			spec, err := ParseSpec("github.com/a/b", tt.declared)
			require.NoError(t, err)

			tag, commit, version, err := spec.Pick(tags)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{tt.tag, tt.commit, tt.want}, []string{tag, commit, version})
		})
	}
}

func pkt(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }

func TestParseRefs(t *testing.T) {
	sha := func(c byte) string { return string(bytes.Repeat([]byte{c}, 40)) }
	body := pkt("# service=git-upload-pack\n") + "0000" +
		pkt(sha('a')+" HEAD\x00multi_ack symref=HEAD:refs/heads/main\n") +
		pkt(sha('b')+" refs/heads/main\n") +
		pkt(sha('c')+" refs/tags/v1.0.0\n") + // an annotated tag's object
		pkt(sha('d')+" refs/tags/v1.0.0^{}\n") + // and its commit
		pkt(sha('e')+" refs/tags/v1.1.0\n") + // a lightweight tag
		"0000"

	tags, err := parseRefs([]byte(body))

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"v1.0.0": sha('d'), "v1.1.0": sha('e')}, tags)
}

func TestParseRefs_NotGit(t *testing.T) {
	_, err := parseRefs([]byte("<!doctype html>"))

	assert.ErrorContains(t, err, "not a git advertisement")
}

func archive(tb testing.TB, top string, files map[string]string) []byte {
	tb.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	require.NoError(tb, tw.WriteHeader(&tar.Header{Typeflag: tar.TypeXGlobalHeader, Name: "pax_global_header", PAXRecords: map[string]string{"comment": top}}))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		require.NoError(tb, tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: top + "/" + name, Mode: 0o644, Size: int64(len(files[name]))}))
		_, err := tw.Write([]byte(files[name]))
		require.NoError(tb, err)
	}
	require.NoError(tb, tw.Close())
	require.NoError(tb, zw.Close())
	return buf.Bytes()
}

// The hash is of the files: the archive's top directory and its pax header,
// which GitHub names after the URL, do not change it; a file's content does.
func TestHash(t *testing.T) {
	files := map[string]string{"package.json": `{"name":"x"}`, "src/index.ts": "export const x = 1;\n"}
	byTag, _, err := Hash(archive(t, "greet-1.0.0", files))
	require.NoError(t, err)
	byCommit, manifest, err := Hash(archive(t, "greet-0123abc", files))
	require.NoError(t, err)
	files["src/index.ts"] = "export const x = 2;\n"
	changed, _, err := Hash(archive(t, "greet-1.0.0", files))
	require.NoError(t, err)

	assert.Equal(t, byTag, byCommit)
	assert.Regexp(t, `^h1:[A-Za-z0-9+/]{43}=$`, byTag)
	assert.NotEqual(t, byTag, changed)
	assert.Equal(t, `{"name":"x"}`, string(manifest))
}

func TestHash_UnsafePath(t *testing.T) {
	tests := map[string]struct {
		path string
	}{
		"parent traversal":     {path: "../evil"},
		"nested traversal":     {path: "a/../../evil"},
		"unix absolute":        {path: "/etc/passwd"},
		"backslash traversal":  {path: "a\\..\\..\\evil"},
		"windows drive letter": {path: "C:/evil"},
		"leading dot segment":  {path: "./a"},
		"empty path segment":   {path: "a//b"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, err := Hash(archive(t, "top", map[string]string{tt.path: "x", "package.json": "{}"}))

			assert.ErrorContains(t, err, "unsafe path")
		})
	}
}

// Links are neither followed nor made: only regular files are unpacked.
func TestUnpack_Links(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	require.NoError(t, tw.WriteHeader(&tar.Header{Typeflag: tar.TypeSymlink, Name: "top/out", Linkname: "../../.."}))
	require.NoError(t, tw.WriteHeader(&tar.Header{Typeflag: tar.TypeLink, Name: "top/hard", Linkname: "/etc/passwd"}))
	require.NoError(t, tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "top/package.json", Mode: 0o644, Size: 2}))
	_, err := tw.Write([]byte("{}"))
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, zw.Close())
	dir := t.TempDir()

	_, err = Unpack(buf.Bytes(), dir)

	require.NoError(t, err)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "package.json", entries[0].Name())
}

// An archive that unpacks to too much fails, by file, in all, or by count.
func TestHash_Limits(t *testing.T) {
	lim := archiveLimits{file: 10, unpacked: 20, files: 4}
	tests := map[string]struct {
		files   map[string]string
		wantErr string
	}{
		"one file too big":   {files: map[string]string{"package.json": "{}", "big": strings.Repeat("x", 11)}, wantErr: "big exceeds 10 bytes"},
		"too much in all":    {files: map[string]string{"package.json": "{}", "a": "123456789", "b": "123456789", "c": "123456789"}, wantErr: "more than 20 bytes in all"},
		"too many files":     {files: map[string]string{"package.json": "{}", "a": "", "b": "", "c": "", "d": ""}, wantErr: "more than 4 files"},
		"within every limit": {files: map[string]string{"package.json": "{}", "a": "123456789", "b": "123456789"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, err := read(archive(t, "top", tt.files), lim)

			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestPrepare(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"package.json": `{
  "name": "greet",
  "exports": {
    ".": "./src/index.ts",
    "./format": { "browser": "./src/format.ts", "default": "./src/format.ts" },
    "./style.css": "./src/style.css"
  }
}
`,
		"src/index.ts":      "import { shout } from \"./format\";\nimport { a } from \"./a.ts\";\nimport type { T } from \"./t\";\nexport const greet = (n: string): string => shout(n) + a;\nexport type { T };\n",
		"src/format.ts":     "export const shout = (s: string) => s.toUpperCase();\n",
		"src/a.ts":          "export * from \"./deep\";\nexport const a = 1;\n",
		"src/deep/index.ts": "export const d = 1;\n",
		"src/t.ts":          "export type T = number;\n",
		"src/index_test.ts": "import \"udone:test\";\n",
		"src/style.css":     "body {}\n",
	})

	require.NoError(t, Prepare(dir))

	manifest := readFile(t, dir, "package.json")
	assert.Equal(t, `{
  "name": "greet",
  "exports": {
    ".": {
      "types": "./src/index.ts",
      "default": "./src/index.js"
    },
    "./format": {
      "types": "./src/format.ts",
      "browser": "./src/format.js",
      "default": "./src/format.js"
    },
    "./style.css": "./src/style.css"
  },
  "type": "module"
}
`, manifest)
	index := readFile(t, dir, "src/index.js")
	assert.Contains(t, index, `from "./format.js"`)
	assert.Contains(t, index, `from "./a.js"`)
	assert.NotContains(t, index, `"./t"`, "a type-only import is gone")
	assert.Contains(t, readFile(t, dir, "src/a.js"), `from "./deep/index.js"`)
	assert.NoFileExists(t, filepath.Join(dir, "src", "index_test.js"))
}

func TestPrepare_Solid(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"package.json": `{"exports": "./x.tsx", "udone": {"plugins": ["solid"]}}`, "x.tsx": ""})

	err := Prepare(dir)

	assert.ErrorContains(t, err, "Solid compiler")
}

func TestCheck(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		want  []string
	}{
		"a good package": {
			files: map[string]string{
				"package.json":      `{"exports": {".": {"types": "./src/index.ts", "default": "./src/index.ts"}}, "peerDependencies": {"react": "*"}}`,
				"src/index.ts":      "import { useState } from \"react\";\nimport \"./side\";\nexport { useState };\n",
				"src/side.ts":       "",
				"src/index.test.ts": "import { expect } from \"vitest\";\n",
			},
		},
		"no exports": {
			files: map[string]string{"package.json": `{}`},
			want:  []string{`package.json: no "exports"; name the modules the package offers, such as "exports": "./src/index.ts"`},
		},
		"commonjs": {
			files: map[string]string{"package.json": `{"type": "commonjs", "exports": "./x.cjs"}`, "x.cjs": "module.exports = 1;\n"},
			want: []string{
				`package.json: "type": "commonjs"; a package is ES modules only`,
				`exports: "./x.cjs" is CommonJS; a package is ES modules only`,
				`x.cjs: CommonJS; a package is ES modules only`,
			},
		},
		"order of conditions": {
			files: map[string]string{"package.json": `{"exports": {"default": "./x.ts", "types": "./x.ts"}}`, "x.ts": ""},
			want: []string{
				"exports[default]: default is not last, so the conditions after it are never picked",
				"exports[types]: types is not first, so TypeScript may pick another condition",
			},
		},
		"what an app resolves and a package does not": {
			files: map[string]string{
				"package.json": `{"exports": "./x.ts"}`,
				"x.ts":         "import \"./x.css\";\nimport { a } from \"@/a\";\nimport { b } from \"/src/b\";\nimport c from \"lodash/get\";\nexport default [a, b, c];\n",
			},
			want: []string{
				`x.ts: imports ./x.css; a module imports no style sheet: name it in "exports" and let the app load it`,
				"x.ts: imports @/a, which resolves only in an app; import it by a relative path",
				"x.ts: imports /src/b, which resolves only in an app; import it by a relative path",
				"x.ts: imports lodash, which package.json's dependencies and peerDependencies do not declare",
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, tt.files)

			got, err := Check(dir)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func write(tb testing.TB, dir string, files map[string]string) {
	tb.Helper()
	for name, content := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(tb, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(tb, os.WriteFile(file, []byte(content), 0o644))
	}
}

func readFile(tb testing.TB, dir, name string) string {
	tb.Helper()
	content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	require.NoError(tb, err)
	return string(content)
}
