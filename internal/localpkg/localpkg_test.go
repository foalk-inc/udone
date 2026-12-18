package localpkg

import (
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// slash is file, a path below dir, as Aliases has it.
func slash(dir, file string) string {
	return filepath.ToSlash(filepath.Join(dir, filepath.FromSlash(file)))
}

// A local package's own file: dependencies are local packages too, found
// from its directory, and its npm dependencies give their ranges.
func TestRead(t *testing.T) {
	repo := apptest.App(t, map[string]string{
		"app/package.json":             `{"dependencies": {"@acme/client": "file:../packages/client", "solid-js": "^2.0.0"}}`,
		"packages/client/package.json": `{"exports": {".": "./mod.ts"}, "dependencies": {"@acme/api": "file:../api"}, "peerDependencies": {"solid-js": "^2.0.4"}}`,
		"packages/api/package.json":    `{"types": "./mod.ts", "exports": {".": {"types": "./mod.ts"}}}`,
	})
	packages := filepath.Join(repo, "packages")

	got, err := Read(filepath.Join(repo, "app"))

	require.NoError(t, err)
	assert.Equal(t, []Package{
		{Name: "@acme/api", Dir: filepath.Join(packages, "api"), Aliases: map[string][]string{"@acme/api": {slash(packages, "api/mod.ts")}}, Ranges: map[string]string{}},
		{Name: "@acme/client", Dir: filepath.Join(packages, "client"), Aliases: map[string][]string{"@acme/client": {slash(packages, "client/mod.ts")}}, Ranges: map[string]string{"solid-js": "^2.0.4"}},
	}, got)
}

// An app without file: dependencies, or without package.json, has none.
func TestRead_None(t *testing.T) {
	tests := map[string]map[string]string{
		"npm dependencies only": {"package.json": `{"dependencies": {"solid-js": "^2.0.0"}}`},
		"no package.json":       {"index.html": ""},
	}
	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Read(apptest.App(t, files))

			require.NoError(t, err)
			assert.Empty(t, got)
		})
	}
}

// What a local package's exports, or its other fields, name, as the app
// imports it.
func TestRead_Aliases(t *testing.T) {
	tests := map[string]struct {
		manifest string
		want     map[string]string
	}{
		"a string":            {manifest: `{"exports": "./mod.ts"}`, want: map[string]string{"x": "mod.ts"}},
		"conditions":          {manifest: `{"exports": {"types": "./mod.d.ts", "import": "./mod.js"}}`, want: map[string]string{"x": "mod.js"}},
		"types that are code": {manifest: `{"exports": {".": {"types": "./mod.ts"}}}`, want: map[string]string{"x": "mod.ts"}},
		"subpaths":            {manifest: `{"exports": {".": "./mod.ts", "./http": "./http/mod.ts", "./node": null}}`, want: map[string]string{"x": "mod.ts", "x/http": "http/mod.ts"}},
		"a pattern":           {manifest: `{"exports": {"./*": "./src/*.ts"}}`, want: map[string]string{"x/*": "src/*.ts"}},
		"an array":            {manifest: `{"exports": [{"node": "./n.js"}, "./b.js"]}`, want: map[string]string{"x": "b.js"}},
		"main":                {manifest: `{"main": "index.js"}`, want: map[string]string{"x": "index.js"}},
		"types alone":         {manifest: `{"types": "./mod.ts"}`, want: map[string]string{"x": "mod.ts"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			repo := apptest.App(t, map[string]string{
				"app/package.json": `{"dependencies": {"x": "file:../x"}}`,
				"x/package.json":   tt.manifest,
			})
			want := map[string][]string{}
			for specifier, file := range tt.want {
				want[specifier] = []string{slash(filepath.Join(repo, "x"), file)}
			}

			got, err := Read(filepath.Join(repo, "app"))

			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, want, got[0].Aliases)
		})
	}
}

func TestRead_Refused(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		want  string
	}{
		"no package.json": {
			files: map[string]string{"app/package.json": `{"dependencies": {"x": "file:../x"}}`, "x/mod.ts": ""},
			want:  "has no package.json",
		},
		"no entry": {
			files: map[string]string{"app/package.json": `{"dependencies": {"x": "file:../x"}}`, "x/package.json": `{"types": "./mod.d.ts"}`},
			want:  "names the file to import",
		},
		"an export outside it": {
			files: map[string]string{"app/package.json": `{"dependencies": {"x": "file:../x"}}`, "x/package.json": `{"exports": "./../y/mod.ts"}`},
			want:  "outside the package",
		},
		"subpaths and conditions": {
			files: map[string]string{"app/package.json": `{"dependencies": {"x": "file:../x"}}`, "x/package.json": `{"exports": {".": "./a.ts", "import": "./b.ts"}}`},
			want:  "mixes subpaths",
		},
		"one that holds the app": {
			files: map[string]string{"app/package.json": `{"dependencies": {"x": "file:.."}}`, "package.json": `{}`},
			want:  "holds the app",
		},
		"one inside the app": {
			files: map[string]string{"app/package.json": `{"dependencies": {"x": "file:./vendor/x"}}`, "app/vendor/x/package.json": `{"main": "mod.js"}`},
			want:  "inside the app",
		},
		"a name at two places": {
			files: map[string]string{
				"app/package.json": `{"dependencies": {"x": "file:../x", "y": "file:../y"}}`,
				"x/package.json":   `{"main": "mod.js"}`,
				"y/package.json":   `{"main": "mod.js", "dependencies": {"x": "file:./x"}}`,
				"y/x/package.json": `{"main": "mod.js"}`,
			},
			want: "a name is one local package",
		},
		"a directory under two names": {
			files: map[string]string{
				"app/package.json": `{"dependencies": {"x": "file:../x", "y": "file:../x"}}`,
				"x/package.json":   `{"main": "mod.js"}`,
			},
			want: "the directories of two local packages are apart",
		},
		"one inside another": {
			files: map[string]string{
				"app/package.json": `{"dependencies": {"x": "file:../x", "y": "file:../x/y"}}`,
				"x/package.json":   `{"main": "mod.js"}`,
				"x/y/package.json": `{"main": "mod.js"}`,
			},
			want: "the directories of two local packages are apart",
		},
		"one in devDependencies": {
			files: map[string]string{
				"app/package.json": `{"devDependencies": {"x": "file:../x"}}`,
				"x/package.json":   `{"main": "mod.js"}`,
			},
			want: "declare a local package in dependencies",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			repo := apptest.App(t, tt.files)

			_, err := Read(filepath.Join(repo, "app"))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

// Name and File turn a file of a local package into its name below Prefix
// and back; what is outside the packages, or in their node_modules, has none.
func TestName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "client")
	packages := []Package{{Name: "@acme/client", Dir: dir}}
	tests := map[string]struct {
		file string
		want string
		ok   bool
	}{
		"its entry":         {file: filepath.Join(dir, "mod.ts"), want: "@udone/local/@acme/client/mod.ts", ok: true},
		"below it":          {file: filepath.Join(dir, "a", "b.ts"), want: "@udone/local/@acme/client/a/b.ts", ok: true},
		"its node_modules":  {file: filepath.Join(dir, "node_modules", "x", "i.js")},
		"beside it":         {file: filepath.Join(filepath.Dir(dir), "api", "mod.ts")},
		"the directory too": {file: filepath.Join(dir+"2", "mod.ts")},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := Name(packages, tt.file)

			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
			if ok {
				file, ok := File(packages, got)
				assert.True(t, ok)
				assert.Equal(t, tt.file, file)
			}
		})
	}
}

// A name that leads out of a package names none of its files.
func TestFile_Outside(t *testing.T) {
	packages := []Package{{Name: "x", Dir: t.TempDir()}}

	_, ok := File(packages, "@udone/local/x/../../y.ts")

	assert.False(t, ok)
}

// Resolve finds what a local package's name, or a subpath of it, means
// through what the package exports; other specifiers are no local package's.
func TestResolve(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "design")
	packages := []Package{{Name: "@acme/design", Dir: dir, Aliases: map[string][]string{
		"@acme/design":          {slash(dir, "tokens.ts")},
		"@acme/design/web.css":  {slash(dir, "generated/web.css")},
		"@acme/design/themes/*": {slash(dir, "themes/*.css")},
	}}}
	tests := map[string]struct {
		specifier string
		want      string
		ok        bool
	}{
		"its name":              {specifier: "@acme/design", want: filepath.Join(dir, "tokens.ts"), ok: true},
		"a subpath":             {specifier: "@acme/design/web.css", want: filepath.Join(dir, "generated", "web.css"), ok: true},
		"a pattern":             {specifier: "@acme/design/themes/dark", want: filepath.Join(dir, "themes", "dark.css"), ok: true},
		"a package of npm":      {specifier: "@fontsource/inter/700.css"},
		"a name that starts so": {specifier: "@acme/designer/web.css"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok, err := Resolve(packages, tt.specifier)

			require.NoError(t, err)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

// A subpath that a local package does not export, or a pattern that leads
// out of it, is an error: the name is the package's, so npm has none of it.
func TestResolve_Refused(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "design")
	packages := []Package{{Name: "@acme/design", Dir: dir, Aliases: map[string][]string{
		"@acme/design":   {slash(dir, "tokens.ts")},
		"@acme/design/*": {slash(dir, "css/*")},
	}}}
	tests := map[string]struct {
		packages  []Package
		specifier string
		want      string
	}{
		"not exported": {
			packages:  []Package{{Name: "@acme/design", Dir: dir, Aliases: map[string][]string{"@acme/design": {slash(dir, "tokens.ts")}}}},
			specifier: "@acme/design/web.css",
			want:      `"@acme/design/web.css" is not one of the paths @acme/design exports`,
		},
		"out of it by a pattern": {packages: packages, specifier: "@acme/design/../../secret.css", want: "names a file outside @acme/design"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, ok, err := Resolve(tt.packages, tt.specifier)

			assert.True(t, ok)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}
