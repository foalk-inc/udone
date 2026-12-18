package build

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mark is what a module of the split tests logs when it runs.
var mark = regexp.MustCompile(`"run:([\w-]+)"`)

// runOrder is the order in which the modules of the built app run when the
// page loads the files, relative to out, in turn, as their imports load the
// chunks they need, and each module runs once. esbuild bundles them for the
// order, as it keeps the order of static imports exactly; import() stays out.
// A package runs as a module that logs pkg- and its name, as greet's
// "run:pkg-greet".
func runOrder(tb testing.TB, out string, files ...string) []string {
	tb.Helper()
	mapped := importMap(tb, out)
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
				if file, ok := mapped[args.Path]; ok && strings.HasPrefix(args.Path, chunkSpecifier) && args.Kind != api.ResolveJSDynamicImport {
					return api.OnResolveResult{Path: filepath.Join(out, filepath.FromSlash(file))}, nil
				}
				if args.Kind == api.ResolveJSDynamicImport {
					return api.OnResolveResult{Path: args.Path, External: true}, nil
				}
				if !strings.HasPrefix(args.Path, ".") {
					return api.OnResolveResult{Path: args.Path, Namespace: "package"}, nil
				}
				return api.OnResolveResult{}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "package"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				code := `console.log("run:pkg-` + regexp.MustCompile(`[^\w-]`).ReplaceAllString(args.Path, "-") + `");`
				return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS}, nil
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

// importMap is what the import map of the built page at out maps to the
// files, relative to out.
func importMap(tb testing.TB, out string) map[string]string {
	tb.Helper()
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(tb, err)
	found := regexp.MustCompile(`<script type="importmap">(.*?)</script>`).FindSubmatch(page)
	require.NotNil(tb, found, string(page))
	var parsed struct {
		Imports map[string]string `json:"imports"`
	}
	require.NoError(tb, json.Unmarshal(found[1], &parsed))
	mapped := map[string]string{}
	for specifier, url := range parsed.Imports {
		mapped[specifier] = strings.TrimPrefix(url, "./")
	}
	return mapped
}

// started is the file, relative to out, that the code of the file script,
// relative to out, loads for the module at name below src, by import().
func started(tb testing.TB, out, script, name string) string {
	tb.Helper()
	code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(script)))
	require.NoError(tb, err)
	stem := strings.TrimSuffix(path.Base(name), path.Ext(name))
	for _, m := range regexp.MustCompile(`import\("([^"]+)"\)`).FindAllStringSubmatch(string(code), -1) {
		if path.Base(m[1]) == stem+".js" {
			file, ok := importMap(tb, out)[m[1]]
			require.True(tb, ok, "the import map maps %s", m[1])
			return file
		}
	}
	require.Failf(tb, "no import()", "%s does not import() %s: %s", script, name, code)
	return ""
}

// splitApp is an app whose page reaches two routes through import(). Each
// module logs when it runs.
func splitApp() map[string]string {
	return map[string]string{
		"index.html":   `<!-- importmap --><link rel="stylesheet" href="/src/main.css" /><script type="module" src="/src/main.ts"></script>`,
		"src/main.css": `body { margin: 0 }`,
		// setup.ts runs before shared.ts, which a route shares.
		"src/main.ts": `import "./setup.ts"; import { shared } from "./shared.ts"; import "./both.css";
const routes = { a: () => import("./routes/A.ts"), b: () => import("./routes/B.ts") }; console.log("run:main", shared, routes);`,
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

	script, main := readHashed(t, out, "src/main.js")
	sheet, sheetCode := readHashed(t, out, "src/routes/a.css")
	a, b := started(t, out, script, "routes/A.ts"), started(t, out, script, "routes/B.ts")
	assert.Equal(t, a, started(t, out, b, "routes/A.ts"), "a route loads another by the same file")

	t.Run("the first page", func(t *testing.T) {
		for _, lazy := range []string{"run:A", "run:a-first", "run:ab", "run:B", "run:b-own"} {
			assert.NotContains(t, main, lazy, "only an import() loads it")
		}
		assert.NotContains(t, main, `from"greet"`, "a package only a route imports loads with the route")
		load := regexp.MustCompile(`__udoneLoad\((.*?)\),import\("@udone/chunk/src/routes/A\.js"\)`).FindStringSubmatch(main)
		require.Len(t, load, 2, "the import() starts loading what the route needs at once")
		for _, needed := range []string{`"./` + strings.TrimPrefix(sheet, "src/") + `"`, `"@udone/chunk/src/routes/a-first.js"`, `"@udone/chunk/src/routes/ab.js"`} {
			assert.Contains(t, load[1], needed, "the route's sheet by its file named by its content, and its chunks")
		}
		assert.NotContains(t, load[1], `"greet"`, "the page declares greet")
		assert.Equal(t, ".a{color:#00f}\n", sheetCode)
		page, err := os.ReadFile(filepath.Join(out, "index.html"))
		require.NoError(t, err)
		assert.NotContains(t, string(page), `modulepreload" href="./src/`, "no chunk is preloaded: the page's own needs none")
		assert.NotContains(t, string(page), "a.css", "a route's sheet loads with the route")
		assert.Regexp(t, `<link rel="stylesheet" href="\./src/both\.[0-9a-f]{8}\.css">`, string(page), "a sheet the page imports is linked")
	})
	t.Run("the order modules run in", func(t *testing.T) {
		// A imports greet after a-last, but a package runs before the
		// modules of the chunk that imports it, here [a-last, A].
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
				expected: []string{"setup", "shared", "main", "a-first", "ab-dep", "ab", "pkg-greet", "a-last", "A"},
			},
			"then B": {
				files:    []string{script, b},
				expected: []string{"setup", "shared", "main", "ab-dep", "ab", "b-own", "B"},
			},
			"then B, then A": {
				files:    []string{script, b, a},
				expected: []string{"setup", "shared", "main", "ab-dep", "ab", "b-own", "B", "a-first", "pkg-greet", "a-last", "A"},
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
		assert.Regexp(t, `import"@udone/chunk/src/routes/a-first\.js";import"@udone/chunk/src/routes/ab\.js";.*"run:a-last"`, string(code), "it loads the chunks that run before it first")
		assert.Contains(t, string(code), `from"@udone/chunk/src/main.js"`, "it imports the page's modules from the page's chunk")
		assert.Equal(t, script, importMap(t, out)["@udone/chunk/src/main.js"], "through the import map, which names the page's own script")
		assert.Contains(t, string(code), `from"greet"`)
		assert.Contains(t, string(code), `"./`+path.Base(sheet)+`"`, "it loads its own sheet, by its file named by its content, which a returning visit need not revalidate")
		assert.NotContains(t, string(code), "both.css", "the page has that sheet already")
		assert.NotContains(t, string(code), "run:shared", "a module the page has is not copied")
	})
}

// An entry that awaits a route at the top, which imports the page's modules,
// must not wait for itself: the page's modules are a chunk of their own.
func TestBuild_Split_EntryAwaits(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":    `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts":   `import "./setup.ts"; import { card } from "./shared.ts"; console.log("run:main"); const { page } = await import("./Lazy.ts"); card(page);`,
		"src/setup.ts":  `console.log("run:setup");`,
		"src/shared.ts": `console.log("run:shared"); export const card = (s: string) => s;`,
		"src/Lazy.ts":   `import { card } from "./shared.ts"; console.log("run:lazy"); export const page = card("lazy");`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	script, main := readHashed(t, out, "src/main.js")
	lib, ok := importMap(t, out)["@udone/chunk/src/shared.js"]
	require.True(t, ok, "the page's modules but the entry are a chunk")
	assert.Contains(t, main, `import"@udone/chunk/src/shared.js"`)
	assert.NotContains(t, main, "run:shared")
	lazy := started(t, out, script, "Lazy.ts")
	code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(lazy)))
	require.NoError(t, err)
	assert.Contains(t, string(code), `from"@udone/chunk/src/shared.js"`)
	assert.NotContains(t, string(code), "src/main.js", "it does not import the entry, which waits for it")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `<link rel="modulepreload" href="./`+lib+`">`, "the page loads it whatever it does")
	assert.Equal(t, []string{"setup", "shared", "main", "lazy"}, runOrder(t, out, script, lazy))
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
		"a module of the page but the entry awaits at the top": {
			"src/main.ts": `import { a } from "./a.ts"; console.log(a, () => import("./Lazy.ts"));`,
			"src/a.ts":    `export const a = await Promise.resolve(1);`,
			"src/Lazy.ts": `import { a } from "./a.ts"; console.log("run:lazy", a);`,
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
		"index.html":  `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts": `import { a } from "./a.ts"; console.log(a, () => import("./Lazy.ts"));`,
		"src/a.ts":    `export const a = "page module";`,
		"src/Lazy.ts": `export const again = () => import("./a.ts");`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	script, main := readHashed(t, out, "src/main.js")
	lazy := started(t, out, script, "Lazy.ts")
	code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(lazy)))
	require.NoError(t, err)
	namespace := regexp.MustCompile(`import\("@udone/chunk/src/main\.js"\)\.then\(m=>m\.(\$\w+)\)`).FindStringSubmatch(string(code))
	require.Len(t, namespace, 2, string(code))
	assert.Regexp(t, `\bas `+regexp.QuoteMeta(namespace[1])+`[,}]`, main, "the page's chunk exports the module's namespace")
}

// Modules whose names differ only in case, as Recovery.tsx and recovery.ts,
// both give their exports to other chunks.
func TestBuild_Split_NamesDifferInCase(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":       `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts":      `console.log(() => import("./A.ts"), () => import("./B.ts"));`,
		"src/Recovery.tsx": `console.log("run:Recovery"); export const Recovery = () => <p>again</p>;`,
		"src/recovery.ts":  `console.log("run:recovery"); export const recover = () => location.reload();`,
		"src/A.ts":         `import { Recovery } from "./Recovery.tsx"; import { recover } from "./recovery.ts"; console.log("run:A", Recovery, recover);`,
		"src/B.ts":         `import { Recovery } from "./Recovery.tsx"; import { recover } from "./recovery.ts"; console.log("run:B", Recovery, recover);`,
	})
	out := filepath.Join(app, "dist")

	err := build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil)

	require.NoError(t, err)
	script, _ := readHashed(t, out, "src/main.js")
	assert.Equal(t, []string{"pkg--solidjs-web", "Recovery", "recovery", "A"}, runOrder(t, out, started(t, out, script, "A.ts")))
}

// An import() declares, with their hashes, all the package files the module
// it loads reaches that the page has not loaded, as js.importmap.json lists
// them, rather than only the packages its chunks import.
func TestBuild_Split_LazyPackages(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := apptest.App(t, map[string]string{
		"index.html":        `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts":       `import "greet"; console.log(() => import("./pages/Lazy.ts"), () => import("./pages/Bare.ts"));`,
		"src/pages/Lazy.ts": `import { deep } from "deep"; import "greet"; console.log(deep);`,
		"src/pages/Bare.ts": `import { deep } from "deep"; console.log("bare", deep);`,
	})
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Production: importmap.Map{
			Imports: map[string]string{"greet": "greet@1.0.0/index.js", "deep": "deep@1.0.0/index.js", "dep": "dep@1.0.0/index.js"},
			Integrity: map[string]string{
				"greet@1.0.0/index.js": "", "deep@1.0.0/index.js": "", "deep@1.0.0/inner.js": "", "dep@1.0.0/index.js": "",
			},
			Preload: []string{"greet@1.0.0/index.js"},
			Lazy:    map[string][]string{"src/pages/Lazy.ts": {"deep@1.0.0/index.js", "deep@1.0.0/inner.js", "dep@1.0.0/index.js"}},
		},
	}
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{
		"deep@1.0.0/index.js": `import { dep } from "dep"; import { inner } from "./inner.js"; export const deep = dep + inner;`,
		"deep@1.0.0/inner.js": `export const inner = 1;`,
	})
	out := filepath.Join(app, "dist")

	_, _, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", importmap.LockID([]byte(testLock)), nil)
	require.NoError(t, err)

	_, main := readHashed(t, out, "src/main.js")
	file := `\["\.\./udone/npm/[0-9a-f]{8}/%s/1\.0\.0/%s\.js","sha256-[^"]+"\]`
	assert.Regexp(t, `__udoneLoad\(\[\],\[\],\[`+fmt.Sprintf(file, "deep", "index")+`,`+fmt.Sprintf(file, "dep", "index")+`\]\),import\("@udone/chunk/src/pages/Lazy\.js"\)`, main,
		"the packages' files all the way down, with their hashes, but inner.js, which is joined to index.js, and no specifier that names one of them or one the page has")
	assert.Contains(t, main, `__udoneLoad([],["deep"],[]),import("@udone/chunk/src/pages/Bare.js")`,
		"without a list in the record, the packages the chunk imports")
}

// A route's package runs where it would unbundled: before the modules of the
// chunks the route's chunk imports first, when the route imports it first;
// and so does the entry's, when the page's modules are a chunk of their own.
func TestBuild_Split_PackageOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		files    map[string]string
		lazy     string
		expected []string
	}{
		"a route's package, before a module it shares": {
			files: map[string]string{
				"src/main.ts": `console.log("run:main", () => import("./A.ts"), () => import("./B.ts"));`,
				"src/A.ts":    `import "greet"; import "./m.ts"; console.log("run:A");`,
				"src/B.ts":    `import "./x.ts"; import "./m.ts"; console.log("run:B");`,
				"src/x.ts":    `console.log("run:x");`,
				"src/m.ts":    `console.log("run:m");`,
			},
			lazy:     "A.ts",
			expected: []string{"main", "pkg-greet", "m", "A"},
		},
		"a route's package, after a module it shares": {
			files: map[string]string{
				"src/main.ts": `console.log("run:main", () => import("./A.ts"), () => import("./B.ts"));`,
				"src/A.ts":    `import "./m.ts"; import "greet"; console.log("run:A");`,
				"src/B.ts":    `import "./x.ts"; import "./m.ts"; console.log("run:B");`,
				"src/x.ts":    `console.log("run:x");`,
				"src/m.ts":    `console.log("run:m");`,
			},
			lazy:     "A.ts",
			expected: []string{"main", "m", "pkg-greet", "A"},
		},
		"a route's URL import, as a polyfill's, before a module it shares": {
			files: map[string]string{
				"src/main.ts": `console.log("run:main", () => import("./A.ts"), () => import("./B.ts"));`,
				"src/A.ts":    `import "https://cdn.example/polyfill.js"; import "./m.ts"; console.log("run:A");`,
				"src/B.ts":    `import "./x.ts"; import "./m.ts"; console.log("run:B");`,
				"src/x.ts":    `console.log("run:x");`,
				"src/m.ts":    `console.log("run:m");`,
			},
			lazy:     "A.ts",
			expected: []string{"main", "pkg-https---cdn-example-polyfill-js", "m", "A"},
		},
		"the package of a route that other routes start too": {
			files: map[string]string{
				"src/main.ts": `console.log("run:main", () => import("./A.ts"), () => import("./B.ts"), () => import("./C.ts"));`,
				"src/A.ts":    `import "greet"; import "./m.ts"; console.log("run:A");`,
				"src/B.ts":    `import "./A.ts"; console.log("run:B");`,
				"src/C.ts":    `import "./m.ts"; console.log("run:C");`,
				"src/m.ts":    `console.log("run:m");`,
			},
			lazy:     "A.ts",
			expected: []string{"main", "pkg-greet", "m", "A"},
		},
		"the entry's package, when the entry awaits": {
			files: map[string]string{
				"src/main.ts":  `import "greet"; import "./setup.ts"; console.log("run:main"); await import("./Lazy.ts");`,
				"src/setup.ts": `console.log("run:setup");`,
				"src/Lazy.ts":  `import "./setup.ts"; console.log("run:lazy");`,
			},
			lazy:     "Lazy.ts",
			expected: []string{"pkg-greet", "setup", "main", "lazy"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tt.files["index.html"] = `<!-- importmap --><script type="module" src="/src/main.ts"></script>`
			app := testBuildApp(t, tt.files)
			out := filepath.Join(app, "dist")

			require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

			script, _ := readHashed(t, out, "src/main.js")
			assert.Equal(t, tt.expected, runOrder(t, out, script, started(t, out, script, tt.lazy)))
		})
	}
}

// A module of another chunk that exports all of a module in its own chunk,
// here re of ab2, gives what that module exports, by name and in its
// namespace.
func TestBuild_Split_ExportAll(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]string{
		"by name":      `import { y } from "./re.ts"; console.log("run:B", y);`,
		"by namespace": `import * as ns from "./re.ts"; console.log("run:B", ns.y);`,
	}
	for name, b := range tests {
		t.Run(name, func(t *testing.T) {
			app := testBuildApp(t, map[string]string{
				"index.html":   `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
				"src/main.ts":  `console.log("run:main", () => import("./A.ts"), () => import("./B.ts"));`,
				"src/A.ts":     `import "./ab.ts"; import "./a-mid.ts"; import { x } from "./re.ts"; console.log("run:A", x);`,
				"src/B.ts":     b,
				"src/re.ts":    `export * from "./ab.ts"; export * from "./ab2.ts"; console.log("run:re");`,
				"src/ab.ts":    `export let x = 1; console.log("run:ab");`,
				"src/ab2.ts":   `export const y = "Y"; console.log("run:ab2");`,
				"src/a-mid.ts": `console.log("run:a-mid");`,
			})
			out := filepath.Join(app, "dist")

			require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

			script, _ := readHashed(t, out, "src/main.js")
			chunkB := started(t, out, script, "B.ts")
			code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(chunkB)))
			require.NoError(t, err)
			assert.NotContains(t, string(code), `"Y"`, "B's chunk does not hold ab2, which re's chunk has")
			assert.Equal(t, []string{"main", "ab", "ab2", "re", "B"}, runOrder(t, out, script, chunkB), "the chunks bundle, so every import finds its export")
		})
	}
}

// A route's sheets are linked in the order it imports them, a package's with
// its hashed URL and integrity, and the route's modules run once they have
// all loaded.
func TestBuild_Split_SheetOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Production: importmap.Map{
			Imports:   map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
			Integrity: map[string]string{"greet@1.0.0/style.css": ""},
			Styles:    []string{"greet/style.css"},
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":   `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts":  `console.log("run:main", () => import("./R.ts"));`,
		"src/R.ts":     `import "greet/style.css"; import "./over.css"; console.log("run:R");`,
		"src/over.css": `p { color: red }`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{"greet@1.0.0/style.css": `p { color: blue }`})
	out := filepath.Join(app, "dist")

	_, _, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

	require.NoError(t, err)
	greet := `\["\.\./udone/npm/[0-9a-f]{8}/greet/1\.0\.0/style\.css","sha256-[^"]+"\]`
	script, main := readHashed(t, out, "src/main.js")
	assert.Regexp(t, `__udoneLoad\(\[`+greet+`,"\./over\.[0-9a-f]{8}\.css"\]`, main, "the import() links greet's sheet, then the route's")
	code, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(started(t, out, script, "R.ts"))))
	require.NoError(t, err)
	assert.Regexp(t, `\[`+greet+`,"\./over\.[0-9a-f]{8}\.css"\]`, string(code), "the route waits for both, in that order")
	assert.NotContains(t, string(code), `"greet/style.css"`, "it does not import the sheet's module, which links it when it runs")
}

// A record written before tidy listed lazy files is still current: build
// takes it, and an import() declares the packages its chunks import.
func TestBuild_Split_RecordWithoutLazy(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":  `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts": `console.log(() => import("./Lazy.ts"));`,
		"src/Lazy.ts": `import { template } from "@solidjs/web"; console.log(template);`,
	})
	record, err := os.ReadFile(filepath.Join(app, "js.importmap.json"))
	require.NoError(t, err)
	require.NotContains(t, string(record), `"lazy"`)
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	_, main := readHashed(t, out, "src/main.js")
	assert.Contains(t, main, `__udoneLoad([],["@solidjs/web"],[]),import("@udone/chunk/src/Lazy.js")`)
}

// A style sheet the page's modules load by import() is linked from
// index.html when the page is split too, as when it is one file: the
// import() is already applied.
func TestBuild_Split_DynamicSheet(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":    testPage,
		"src/main.tsx":  `import("./late.css"); console.log(() => import("./Lazy.ts"));`,
		"src/Lazy.ts":   `import("./later.css"); console.log("lazy");`,
		"src/late.css":  `i { color: green }`,
		"src/later.css": `b { color: blue }`,
	})
	out := filepath.Join(app, "dist")
	made, err := importmap.Read(filepath.Join(app, "js.importmap.json"))
	require.NoError(t, err)

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, made.Lock, made.Plugins))

	_, lazy := readHashed(t, out, "src/Lazy.js")
	assert.Contains(t, lazy, `"lazy"`, "the page is split")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `href="./src/late.`)
	assert.Regexp(t, `"\./later\.[0-9a-f]{8}\.css"`, lazy, "a route's, by the route")
}
