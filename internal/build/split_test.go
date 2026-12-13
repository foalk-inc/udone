package build

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// readChunk reads the file the build wrote for name, relative to out, under
// a name with a hash, and returns that name relative to out with it. Unlike
// readHashed, the hash need not be of the file alone: chunks that import each
// other are named by them all.
func readChunk(tb testing.TB, out, name string) (string, string) {
	tb.Helper()
	ext := path.Ext(name)
	found, err := filepath.Glob(filepath.Join(out, filepath.FromSlash(strings.TrimSuffix(name, ext))) + ".????????" + ext)
	require.NoError(tb, err)
	require.Len(tb, found, 1, "one file for %s", name)
	content, err := os.ReadFile(found[0])
	require.NoError(tb, err)
	rel, err := filepath.Rel(out, found[0])
	require.NoError(tb, err)
	return filepath.ToSlash(rel), string(content)
}

// mark is what a module of the split tests logs when it runs.
var mark = regexp.MustCompile(`"run:([\w-]+)"`)

// runOrder is the order in which the modules of the built app run when the
// page loads the files, relative to out, in turn, as their imports load the
// chunks they need, and each module runs once. esbuild bundles them for the
// order, as it keeps the order of static imports exactly; packages and
// import() stay out.
func runOrder(tb testing.TB, out string, files ...string) []string {
	tb.Helper()
	var entry strings.Builder
	for _, file := range files {
		entry.WriteString(`import "./` + file + `";` + "\n")
	}
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: entry.String(), ResolveDir: out, Loader: api.LoaderJS},
		AbsWorkingDir: out,
		Bundle:        true, Write: false, Format: api.FormatESModule, LogLevel: api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "page", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Kind == api.ResolveJSDynamicImport || !strings.HasPrefix(args.Path, ".") {
					return api.OnResolveResult{Path: args.Path, External: true}, nil
				}
				return api.OnResolveResult{}, nil
			})
		}}},
	})
	require.Empty(tb, result.Errors)
	var order []string
	for _, m := range mark.FindAllStringSubmatch(string(result.OutputFiles[0].Contents), -1) {
		if !slices.Contains(order, m[1]) {
			order = append(order, m[1])
		}
	}
	return order
}

// started is the file, relative to out, that the code of the file script,
// relative to out, loads for the module at name below src, by import().
func started(tb testing.TB, out, script, name string) string {
	tb.Helper()
	code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(script)))
	require.NoError(tb, err)
	stem := strings.TrimSuffix(path.Base(name), path.Ext(name))
	for _, m := range regexp.MustCompile(`import\("([^"]+)"\)`).FindAllStringSubmatch(string(code), -1) {
		if strings.HasPrefix(path.Base(m[1]), stem+".") {
			return path.Join(path.Dir(script), m[1])
		}
	}
	require.Failf(tb, "no import()", "%s does not import() %s: %s", script, name, code)
	return ""
}

// splitApp is an app whose page reaches two routes through import(). Each
// module logs when it runs.
func splitApp() map[string]string {
	return map[string]string{
		"index.html": `<!-- importmap --><link rel="stylesheet" href="/src/main.css" /><script type="module" src="/src/main.ts"></script>`,
		"src/main.css": `body { margin: 0 }`,
		// setup.ts runs before shared.ts, which a route shares.
		"src/main.ts": `import "./setup.ts"; import { shared } from "./shared.ts"; import "./both.css"; console.log("run:main", shared);
export const routes = { a: () => import("./routes/A.ts"), b: () => import("./routes/B.ts") };`,
		"src/setup.ts":  `console.log("run:setup");`,
		"src/shared.ts": `console.log("run:shared"); export let shared = 1; export function bump() { shared++; }`,
		"src/both.css":  `p { color: red }`,
		// A runs its own module, then one B shares, then its own again.
		"src/routes/A.ts": `import "./a-first.ts"; import { ab } from "./ab.ts"; import "./a-last.ts"; import { shared, bump } from "../shared.ts"; import { hello } from "greet"; import "./a.css"; import "../both.css";
bump(); console.log("run:A", ab, shared, hello); export const page = "A";`,
		"src/routes/a-first.ts": `console.log("run:a-first");`,
		"src/routes/a-last.ts":  `console.log("run:a-last");`,
		"src/routes/a.css":      `.a { color: blue }`,
		"src/routes/ab.ts":      `import "./ab-dep.ts"; console.log("run:ab"); export const ab = "ab";`,
		"src/routes/ab-dep.ts":  `console.log("run:ab-dep");`,
		"src/routes/B.ts":       `import { ab } from "./ab.ts"; import "./b-own.ts"; console.log("run:B", ab); export const page = "B"; export const again = () => import("./A.ts");`,
		"src/routes/b-own.ts":   `console.log("run:b-own");`,
	}
}

func TestBuild_Split(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, splitApp())
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	script, main := readChunk(t, out, "src/main.js")
	a, b := started(t, out, script, "routes/A.ts"), started(t, out, script, "routes/B.ts")
	assert.Equal(t, a, started(t, out, b, "routes/A.ts"), "a route loads another by the same file")

	t.Run("the first page", func(t *testing.T) {
		for _, lazy := range []string{"run:A", "run:a-first", "run:ab", "run:B", "run:b-own"} {
			assert.NotContains(t, main, lazy, "only an import() loads it")
		}
		assert.NotContains(t, main, `"greet"`, "a package only a route imports loads with the route")
		page, err := os.ReadFile(filepath.Join(out, "index.html"))
		require.NoError(t, err)
		assert.NotContains(t, string(page), `modulepreload" href="./src/`, "no chunk is preloaded: the page's own needs none")
		assert.NotContains(t, string(page), "a.css", "a route's sheet loads with the route")
		assert.Regexp(t, `<link rel="stylesheet" href="\./src/both\.[0-9a-f]{8}\.css">`, string(page), "a sheet the page imports is linked")
	})
	t.Run("the order modules run in", func(t *testing.T) {
		tests := map[string]struct {
			files    []string
			expected []string
		}{
			"the page": {
				files:    []string{script},
				expected: []string{"setup", "shared", "main"},
			},
			"then A": {
				files:    []string{script, a},
				expected: []string{"setup", "shared", "main", "a-first", "ab-dep", "ab", "a-last", "A"},
			},
			"then B": {
				files:    []string{script, b},
				expected: []string{"setup", "shared", "main", "ab-dep", "ab", "b-own", "B"},
			},
			"then B, then A": {
				files:    []string{script, b, a},
				expected: []string{"setup", "shared", "main", "ab-dep", "ab", "b-own", "B", "a-first", "a-last", "A"},
			},
		}
		for name, tt := range tests {
			t.Run(name, func(t *testing.T) {
				assert.Equal(t, tt.expected, runOrder(t, out, tt.files...))
			})
		}
	})
	t.Run("a route", func(t *testing.T) {
		code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(a)))
		require.NoError(t, err)
		assert.Regexp(t, `import"\./a-first\.[0-9a-f]{8}\.js";import"\./ab\.[0-9a-f]{8}\.js";.*"run:a-last"`, string(code), "it loads the chunks that run before it first")
		assert.Regexp(t, `from"\.\./main\.[0-9a-f]{8}\.js"`, string(code), "it imports the page's modules from the page's chunk")
		assert.Contains(t, string(code), `from"greet"`)
		assert.Contains(t, string(code), `"./a.css"`, "it loads its own sheet")
		assert.NotContains(t, string(code), "both.css", "the page has that sheet already")
		assert.NotContains(t, string(code), "run:shared", "a module the page has is not copied")
	})
}

func TestBuild_Split_OneFile(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]map[string]string{
		"modules only an import() reaches import each other in a circle": {
			"src/main.ts":  `import("./Lazy.ts");`,
			"src/Lazy.ts":  `import { b } from "./other.ts"; console.log("run:lazy", b); export const a = 1;`,
			"src/other.ts": `import { a } from "./Lazy.ts"; console.log("run:other"); export const b = () => a;`,
		},
		"the page has the module": {
			"src/main.ts": `import { a } from "./a.ts"; console.log("run:main", a, () => import("./a.ts"));`,
			"src/a.ts":    `console.log("run:a"); export const a = 1;`,
		},
	}
	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			files["index.html"] = `<!-- importmap --><script type="module" src="/src/main.ts"></script>`
			app := testBuildApp(t, files)
			out := filepath.Join(app, "dist")

			require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

			_, main := readHashed(t, out, "src/main.js")
			assert.NotRegexp(t, `["']\.\.?/`, main, "no chunk is left to import")
		})
	}
}

// A route can import() a module of the page's, which the page's chunk gives
// it.
func TestBuild_Split_PageModule(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts":  `import { a } from "./a.ts"; console.log(a, () => import("./Lazy.ts"));`,
		"src/a.ts":     `export const a = "page module";`,
		"src/Lazy.ts":  `export const again = () => import("./a.ts");`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	script, main := readChunk(t, out, "src/main.js")
	lazy := started(t, out, script, "Lazy.ts")
	code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(lazy)))
	require.NoError(t, err)
	namespace := regexp.MustCompile(`import\("\./main\.[0-9a-f]{8}\.js"\)\.then\(m=>m\.(\$\w+)\)`).FindStringSubmatch(string(code))
	require.Len(t, namespace, 2, string(code))
	assert.Regexp(t, `\bas `+regexp.QuoteMeta(namespace[1])+`[,}]`, main, "the page's chunk exports the module's namespace")
}

// Chunks that import each other are named by them all, so a change to one
// renames the others.
func TestNameChunks(t *testing.T) {
	chunks := []chunk{{stem: "src/main.js"}, {stem: "src/A.js"}, {stem: "src/B.js"}}
	codes := []string{`import("udone-chunk:1");`, `import "udone-chunk:0";`, `import "udone-chunk:0";`}
	changed := slices.Clone(codes)
	changed[1] += "changed"

	files, again := nameChunks(chunks, codes), nameChunks(chunks, changed)

	assert.NotEqual(t, files[0], again[0], "the page's chunk imports A")
	assert.NotEqual(t, files[1], again[1])
	assert.NotEqual(t, files[2], again[2], "B imports the page's chunk, which imports A")
	assert.Equal(t, `import "./main.`+strings.Split(files[0], ".")[1]+`.js";`, linkChunks(codes[2], "src", files))
}
