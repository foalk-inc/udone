package npm_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/offline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Fetch(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	p, downloads := npmtest.Package(t, "@scope/greet", "1.0.0", map[string]string{"lib/index.js": "export {};"})
	client := npmtest.Client(t, "")
	cache := t.TempDir()

	require.NoError(t, client.Fetch(ctx, cache, filepath.Join(cache, "a"), []npm.Package{p}))
	require.NoError(t, client.Fetch(ctx, cache, filepath.Join(cache, "b"), []npm.Package{p}))

	content, err := os.ReadFile(filepath.Join(cache, "b", "@scope", "greet", "lib", "index.js"))
	require.NoError(t, err)
	assert.Equal(t, "export {};", string(content))
	assert.EqualValues(t, 1, downloads.Load(), "the second tree must come from the cached archive")
}

// As udone -offline: a package in the cache unpacks, and one that is not
// fails at once, naming what it lacks, with no request and no retry.
func TestClient_Fetch_Offline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	cached, downloads := npmtest.Package(t, "cached", "1.0.0", map[string]string{"index.js": "export {};"})
	missing, missingDownloads := npmtest.Package(t, "missing", "1.0.0", map[string]string{"index.js": "export const missing = 1;"})
	client := npmtest.Client(t, "")
	cache := t.TempDir()
	require.NoError(t, client.Fetch(ctx, cache, filepath.Join(cache, "online"), []npm.Package{cached}))
	online := http.DefaultTransport
	http.DefaultTransport = offline.Transport{}
	t.Cleanup(func() { http.DefaultTransport = online })

	require.NoError(t, client.Fetch(ctx, cache, filepath.Join(cache, "a"), []npm.Package{cached}))
	start := time.Now()
	err := client.Fetch(ctx, cache, filepath.Join(cache, "b"), []npm.Package{missing})

	assert.FileExists(t, filepath.Join(cache, "a", "cached", "index.js"))
	assert.Equal(t, int32(1), downloads.Load())
	assert.ErrorIs(t, err, offline.Err)
	assert.ErrorContains(t, err, missing.Dist.Tarball)
	assert.Zero(t, missingDownloads.Load())
	assert.Less(t, time.Since(start), time.Second, "no retry")
}

func TestClient_Fetch_Types(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	greet, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{"index.js": "export {};"})
	// Two versions of one name, which the tree cannot hold, but only types.
	unist2, downloads2 := npmtest.Package(t, "@types/unist", "2.0.11", map[string]string{"index.d.ts": "export {};"})
	unist3, downloads3 := npmtest.Package(t, "@types/unist", "3.0.3", map[string]string{"index.d.ts": "export {};"})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")

	err := npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{greet, unist2, unist3})

	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(tree, "greet", "index.js"))
	assert.NoDirExists(t, filepath.Join(tree, "@types"), "the browser never loads types")
	assert.EqualValues(t, 0, downloads2.Load()+downloads3.Load())
}

func TestClient_FetchTypes(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	greet, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{"index.js": "export {};"})
	unist2, _ := npmtest.Package(t, "@types/unist", "2.0.11", map[string]string{"index.d.ts": "export type V2 = 2;"})
	unist3, _ := npmtest.Package(t, "@types/unist", "3.0.3", map[string]string{"index.d.ts": "export type V3 = 3;"})
	packages := []npm.Package{unist3, greet, unist2}
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	client := npmtest.Client(t, "")
	require.NoError(t, client.Fetch(ctx, cache, tree, packages))

	require.NoError(t, client.FetchTypes(ctx, cache, tree, packages))
	require.NoError(t, client.FetchTypes(ctx, cache, tree, packages), "a second time does nothing")

	content, err := os.ReadFile(filepath.Join(tree, "@types", "unist", "index.d.ts"))
	require.NoError(t, err)
	assert.Equal(t, "export type V3 = 3;", string(content), "of two versions the newest is kept")
	assert.FileExists(t, filepath.Join(tree, "greet", "index.js"))
}

func TestClient_FetchTypes_RequiresFetchFirst(t *testing.T) {
	cache := t.TempDir()
	missingTree := filepath.Join(cache, "missing-tree")
	unist, _ := npmtest.Package(t, "@types/unist", "3.0.3", map[string]string{"index.d.ts": "export type V3 = 3;"})
	client := npm.NewClient("", nil, 0, t.TempDir(), slog.New(slog.DiscardHandler))

	err := client.FetchTypes(t.Context(), cache, missingTree, []npm.Package{unist})

	assert.Error(t, err)
	assert.NoDirExists(t, missingTree, "FetchTypes must not create pkgDir before Fetch")
}

func TestClient_Fetch_Integrity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	other, _ := npmtest.Package(t, "other", "1.0.0", map[string]string{"index.js": "tampered"})

	tests := map[string]struct {
		integrity string
	}{
		"hash of other content": {integrity: other.Dist.Integrity},
		"weaker algorithm":      {integrity: "sha1-2jmj7l5rSw0yVb/vlWAYkK/YBwk="},
		"empty":                 {integrity: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{"index.js": "export {};"})
			p.Dist.Integrity = tt.integrity
			cache := t.TempDir()

			err := npmtest.Client(t, "").Fetch(ctx, cache, filepath.Join(cache, "tree"), []npm.Package{p})

			assert.Error(t, err)
			assert.NoDirExists(t, filepath.Join(cache, "tree"))
			entries, err := os.ReadDir(filepath.Join(cache, "tarballs"))
			require.NoError(t, err)
			assert.Empty(t, entries, "a rejected archive must not be cached")
		})
	}
}

func TestClient_Fetch_UnsafePaths(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		name string
		file string
	}{
		"file climbs out":  {name: "greet", file: "../../escaped.js"},
		"name climbs out":  {name: "../escaped", file: "index.js"},
		"name is absolute": {name: "/escaped", file: "index.js"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p, _ := npmtest.Package(t, tt.name, "1.0.0", map[string]string{tt.file: "x"})
			cache := t.TempDir()

			err := npmtest.Client(t, "").Fetch(ctx, cache, filepath.Join(cache, "tree"), []npm.Package{p})

			assert.Error(t, err)
		})
	}
}

func TestFiles(t *testing.T) {
	tree := fstest.MapFS{"greet/index.js": {Data: []byte("export {};")}}
	handler := npm.Files(tree, []npm.Package{{Name: "greet", Version: "1.0.0"}})

	tests := map[string]struct {
		path string
		want int
	}{
		"locked version": {path: "greet@1.0.0/index.js", want: http.StatusOK},
		"other version":  {path: "greet@2.0.0/index.js", want: http.StatusNotFound},
		"no version":     {path: "greet/index.js", want: http.StatusNotFound},
		"missing file":   {path: "greet@1.0.0/nope.js", want: http.StatusNotFound},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "http://udone.test/", nil)
			r.URL.Path = tt.path // as left by http.StripPrefix
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, r)

			assert.Equal(t, tt.want, w.Code)
		})
	}
}

// The resolver's rules are tested in Rust; these check the way in and out.
func TestClient_Resolve(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	registry := npmtest.Registry(t, map[string][]string{"greet": {"1.0.0", "1.2.0"}}, nil)
	client := npmtest.Client(t, registry)

	packages, lock, err := client.Resolve(ctx, []string{"greet@^1.0.0"}, nil, false)
	require.NoError(t, err)
	require.Len(t, packages, 1)
	assert.Equal(t, "greet@1.2.0", packages[0].ID)

	again, sameLock, err := client.Resolve(ctx, []string{"greet@^1.0.0"}, lock, true)
	require.NoError(t, err)
	require.Len(t, again, 1)
	// The lock keeps no tarball URL: it names the default registry's.
	assert.Equal(t, packages[0].ID, again[0].ID, "a frozen resolve must reproduce the lock")
	assert.Equal(t, packages[0].Dist.Integrity, again[0].Dist.Integrity)
	assert.Equal(t, string(lock), string(sameLock))
}

// A lock edited to fetch a package from elsewhere, with an integrity that
// matches what is there, is refused, not fetched.
func TestClient_Resolve_FrozenTarballElsewhere(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	lock := `{
  "version": "5",
  "specifiers": {
    "npm:greet@1": "1.0.0"
  },
  "npm": {
    "greet@1.0.0": {
      "integrity": "sha512-z4PhNX7vuL3xVChQ1m2AB9Yg5AULVxXcg/SpIdNs6c5H0NE8XYXysP+DGNKHfuwvY7kxvUdBeoGlODJ6+SfaPg==",
      "tarball": "https://evil.example/greet.tgz"
    }
  }
}
`

	packages, _, err := npmtest.Client(t, npm.Registry).Resolve(ctx, []string{"greet@^1.0.0"}, []byte(lock), true)

	assert.ErrorContains(t, err, "does not match the expected registry origin")
	assert.Empty(t, packages)
}

func TestClient_Resolve_FrozenWithoutLock(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	_, _, err := npmtest.Client(t, npm.Registry).Resolve(ctx, nil, nil, true)

	assert.ErrorContains(t, err, "js.lock is missing")
}

func TestClient_Resolve_UnknownPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	registry := npmtest.Registry(t, nil, nil)

	_, _, err := npmtest.Client(t, registry).Resolve(ctx, []string{"nope@1"}, nil, false)

	assert.ErrorContains(t, err, "404", "a client error must fail at once")
}

const testManifest = `{"dependencies":{"b":"^1"},"devDependencies":{"a":"~2"}}`

func TestManifest_Reqs(t *testing.T) {
	tests := map[string]struct {
		content string
		want    []string
	}{
		"both kinds, sorted": {content: testManifest, want: []string{"a@~2", "b@^1"}},
		"no dependencies":    {content: `{}`, want: nil},
		"without Vite's own": {
			content: `{"dependencies": {"react": "^19"}, "devDependencies": {"vite": "^8", "@vitejs/plugin-react": "^6"}}`,
			want:    []string{"react@^19"},
		},
		"only Vite's own": {content: `{"devDependencies": {"vite": "^8"}}`, want: nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m, err := npm.ParseManifest([]byte(tt.content))
			require.NoError(t, err)

			assert.Equal(t, tt.want, m.Reqs())
		})
	}
}

func TestManifest_ViteTools(t *testing.T) {
	m, err := npm.ParseManifest([]byte(`{
		"dependencies": {"react": "^19", "vite": "^8", "invite": "^1", "vitest-like": "^1"},
		"devDependencies": {
			"vite": "^8", "@vitejs/plugin-react": "^6", "vite-plugin-solid": "^2",
			"vite-tsconfig-paths": "^5", "@tailwindcss/vite": "^4", "@preact/preset-vite": "^2",
			"tailwindcss": "^4", "@types/react": "^19", "vitest": "^3", "@acme/vitejs": "^1"
		}
	}`))
	require.NoError(t, err)

	assert.Equal(t, []string{"@preact/preset-vite", "@tailwindcss/vite", "@vitejs/plugin-react", "vite", "vite-plugin-solid", "vite-tsconfig-paths"}, m.ViteTools())
}

func TestManifest_SolidBeforeTwo(t *testing.T) {
	tests := map[string]struct {
		manifest string
		want     string
	}{
		"caret 1":            {manifest: `{"dependencies": {"solid-js": "^1.9.12"}}`, want: "^1.9.12"},
		"tilde 1":            {manifest: `{"dependencies": {"solid-js": "~1.9"}}`, want: "~1.9"},
		"x range":            {manifest: `{"dependencies": {"solid-js": "1.x"}}`, want: "1.x"},
		"exact":              {manifest: `{"dependencies": {"solid-js": "1.9.12"}}`, want: "1.9.12"},
		"lower bound only":   {manifest: `{"dependencies": {"solid-js": ">=1.8"}}`},
		"dev dependency":     {manifest: `{"devDependencies": {"solid-js": "^1"}}`, want: "^1"},
		"solid 2":            {manifest: `{"dependencies": {"solid-js": "^2.0.5"}}`},
		"10 is not 1":        {manifest: `{"dependencies": {"solid-js": "^10.0.0"}}`},
		"either major":       {manifest: `{"dependencies": {"solid-js": "^1 || ^2"}}`},
		"any":                {manifest: `{"dependencies": {"solid-js": "*"}}`},
		"not declared":       {manifest: `{"dependencies": {"react": "^19"}}`},
		"another package v1": {manifest: `{"dependencies": {"solid-js": "^2", "@solidjs/router": "^0.16.1"}}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m, err := npm.ParseManifest([]byte(tt.manifest))
			require.NoError(t, err)
			assert.Equal(t, tt.want, m.SolidBeforeTwo())
		})
	}
}

func TestManifest_Gone(t *testing.T) {
	tests := map[string]struct {
		content string
		want    []string
	}{
		"as 0.4.0 wrote it": {
			content: `{"udone": {"plugins": ["react"], "tsconfig": true, "compilerOptions": {"paths": {"@/*": ["./src/*"]}}}}`,
			want:    []string{"udone.compilerOptions", "udone.tsconfig"},
		},
		"tsconfig false": {content: `{"udone": {"tsconfig": false}}`, want: []string{"udone.tsconfig"}},
		"neither":        {content: `{"udone": {"plugins": ["react"]}}`},
		"no udone field": {content: `{}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m, err := npm.ParseManifest([]byte(tt.content))
			require.NoError(t, err)

			assert.Equal(t, tt.want, m.Gone())
		})
	}
}

func TestManifest_Declares(t *testing.T) {
	m, err := npm.ParseManifest([]byte(testManifest))
	require.NoError(t, err)

	tests := map[string]struct {
		name string
		want bool
	}{
		"dependency":    {name: "b", want: true},
		"devDependency": {name: "a", want: true},
		"not declared":  {name: "c", want: false},
		"empty name":    {name: "", want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, m.Declares(tt.name))
		})
	}
}

func TestParseManifest_Invalid(t *testing.T) {
	_, err := npm.ParseManifest([]byte(`{"dependencies":`))

	assert.ErrorContains(t, err, "package.json")
}

func TestParseManifest_Experiments(t *testing.T) {
	m, err := npm.ParseManifest([]byte(`{"udone":{"plugins":["react"],"experiments":["prerender"],"prerender":["/404"]}}`))
	require.NoError(t, err)

	assert.Equal(t, []string{"prerender"}, m.Udone.Experiments)
	assert.Equal(t, []string{"/404"}, m.Udone.Prerender)
}

func TestParseManifest_ProxyAsViteWritesIt(t *testing.T) {
	m, err := npm.ParseManifest([]byte(`{"udone":{"proxy":{"/api":{"target":"http://127.0.0.1:8080","changeOrigin":true},"/ws":"http://127.0.0.1:8081"}}}`))
	require.NoError(t, err, "dev reads each prefix's value, a string or Vite's object")

	assert.JSONEq(t, `{"target":"http://127.0.0.1:8080","changeOrigin":true}`, string(m.Udone.Proxy["/api"]))
	assert.JSONEq(t, `"http://127.0.0.1:8081"`, string(m.Udone.Proxy["/ws"]))
}
