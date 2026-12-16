package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/viteenv"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testLock = `{"version":"5"}`

// testBuildApp is an app whose js.importmap.json was made from testLock and maps
// "greet", differently for development and production; files are relative to
// the app.
func testBuildApp(tb testing.TB, files map[string]string) string {
	tb.Helper()
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Map: importmap.Map{
			Imports:   map[string]string{"greet": "greet@1.0.0/dev.js"},
			Integrity: map[string]string{"greet@1.0.0/dev.js": "sha384-dev"},
		},
		Production: importmap.Map{
			Imports: map[string]string{
				"greet":        "greet@1.0.0/index.js",
				"@solidjs/web": "@solidjs/web@2.0.5/dist/web.js", // the compiler's import
			},
			Integrity: map[string]string{"greet@1.0.0/index.js": "sha384-x", "@solidjs/web@2.0.5/dist/web.js": "sha384-y"},
			Preload:   []string{"greet@1.0.0/index.js"},
		},
	}
	app := apptest.App(tb, files)
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(tb, err)
	return app
}

// readHashed reads the file that the build wrote for name, relative to out,
// under a name that carries a hash of its content, as src/main.1a2b3c4d.js for
// src/main.js, and returns that name relative to out with it.
func readHashed(tb testing.TB, out, name string) (string, string) {
	tb.Helper()
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	found, err := filepath.Glob(filepath.Join(out, filepath.FromSlash(stem)) + ".????????" + ext)
	require.NoError(tb, err)
	require.Len(tb, found, 1, "one file for %s", name)
	content, err := os.ReadFile(found[0])
	require.NoError(tb, err)
	rel, err := filepath.Rel(out, found[0])
	require.NoError(tb, err)
	rel = filepath.ToSlash(rel)
	sum := sha256.Sum256(content)
	require.Equal(tb, stem+"."+hex.EncodeToString(sum[:4])+ext, rel, "the name carries the hash of the content")
	return rel, string(content)
}

const testPage = `<link rel="stylesheet" href="/src/style.css" /><!-- importmap -->` +
	`<script type="module" src="/src/main.tsx"></script><a href="https://example.test/">x</a>`

func TestBuild(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":            testPage,
		"package.json":          `{}`,
		"js.lock":               testLock,
		".gitignore":            "dist",
		"favicon.svg":           "<svg/>",
		"src/main.tsx":          `import { hello } from "greet"; import Counter from "./parts/Counter.tsx"; console.log(hello, Counter);`,
		"src/parts/Counter.tsx": `export default function Counter() { return <p>1</p>; }`,
		"src/style.css":         `p { color: red; }`,
		"vendor/vendor.css":     `a { color: blue; }`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	var built []string
	require.NoError(t, filepath.WalkDir(out, func(name string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			rel, _ := filepath.Rel(out, name)
			built = append(built, filepath.ToSlash(rel))
		}
		return err
	}))
	script, main := readHashed(t, out, "src/main.js")
	hashedStyle, hashedStyleCode := readHashed(t, out, "src/style.css")
	dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
	require.NoError(t, err)
	require.Len(t, dirs, 1, "the packages are in one directory")
	packages := "udone/npm/" + filepath.Base(dirs[0]) + "/"
	greet, solid := packages+"greet/1.0.0/index.js", packages+"solidjs/web/2.0.5/dist/web.js"
	assert.ElementsMatch(t, []string{"index.html", "favicon.svg", script, "src/style.css", hashedStyle, "vendor/vendor.css", greet, solid}, built,
		"the app's modules are bundled into the entry's file, and the packages are there too")
	assert.Contains(t, main, `from"greet"`, "package imports stay bare for the import map, and the output is minified")
	assert.NotContains(t, main, "Counter.js", "the app's own modules are in the file")
	assert.NotContains(t, main, "import.meta.hot", "production code has no hot module code")
	style, err := os.ReadFile(filepath.Join(out, "src", "style.css"))
	require.NoError(t, err)
	assert.Equal(t, "p{color:red}\n", string(style))
	assert.Equal(t, string(style), hashedStyleCode, "the style sheet is also under a name that carries its hash")
	vendor, err := os.ReadFile(filepath.Join(out, "vendor", "vendor.css"))
	require.NoError(t, err)
	assert.Equal(t, "a { color: blue; }", string(vendor), "CSS outside src is copied as it is")

	greetCode, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(greet)))
	require.NoError(t, err)
	assert.Equal(t, `const e="greet@1.0.0/index.js";export{e as file};`+"\n", string(greetCode), "package files are minified")
	solidCode, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(solid)))
	require.NoError(t, err)
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Equal(t, `<link rel="stylesheet" href="./`+hashedStyle+`" />`+
		`<script type="importmap">{"imports":{"@solidjs/web":"./`+solid+`","greet":"./`+greet+`"},`+
		`"integrity":{"./`+greet+`":"`+integrity(greetCode)+`","./`+solid+`":"`+integrity(solidCode)+`"}}</script>`+
		`<link rel="modulepreload" href="./`+greet+`" integrity="`+integrity(greetCode)+`">`+
		`<script type="module" src="./`+script+`"></script><a href="https://example.test/">x</a>`, string(page),
		"the packages load from the output, each checked against the hash of the file as written")
}

func TestBuild_Languages(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts":  `import { hello } from "greet"; import { double } from "./util.ts"; import Card from "./Card.jsx"; import "./plain.js"; const n: number = double(2); console.log(hello, Card, n);`,
		"src/util.ts":  `export const double = (n: number): number => n * 2;`,
		"src/Card.jsx": `export default function Card() { return <p>card</p>; }`,
		"src/plain.js": `console.log("plain");`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	script, main := readHashed(t, out, "src/main.js")
	assert.NotContains(t, main, "number", "types must be stripped")
	assert.Contains(t, main, `from"@solidjs/web"`, "JSX must be compiled by Solid")
	assert.Contains(t, main, `console.log("plain")`, "plain JavaScript is bundled too")
	assert.NotRegexp(t, `["']\.\.?/`, main, "no module is left to import")
	plain, err := os.ReadFile(filepath.Join(out, "src", "plain.js"))
	require.NoError(t, err)
	assert.Equal(t, `console.log("plain");`, string(plain), "plain JavaScript is copied as it is, for a URL may name it")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `src="./`+script+`"`)
}

// React's JSX the bundle compiles itself, but for the modules it rewrites.
func TestBuild_React(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   testPage,
		".env":         "VITE_API=https://a.example\n",
		"src/main.tsx": `import "greet"; import Card from "./Card.tsx"; import Item from "./Item.jsx"; import { api } from "./api.tsx"; import { double } from "./util.ts"; console.log(<Card n={double(2)} />, <Item />, api);`,
		"src/Card.tsx": `type Props = { n: number }; export default function Card(props: Props) { return <p>{props.n}</p>; }`,
		"src/Item.jsx": `export default function Item() { return <li>item</li>; }`,
		"src/api.tsx":  `export const api = <a href={import.meta.env.VITE_API}>api</a>;`,
		"src/util.ts":  `export const double = (n: number): number => n * 2;`,
	})
	recordPath := filepath.Join(app, "js.importmap.json")
	made, err := importmap.Read(recordPath)
	require.NoError(t, err)
	made.Plugins = []string{viteenv.Plugin}
	made.Production.Imports["react/jsx-runtime"] = "react@19.0.0/jsx-runtime.js"
	made.Production.Integrity["react@19.0.0/jsx-runtime.js"] = "sha384-z"
	_, err = importmap.Write(recordPath, &made)
	require.NoError(t, err)
	out := filepath.Join(app, "dist")

	_, err = Build(ctx, jsx.Compiler{ImportSource: "react", Production: true}, nil, app, out, packageTree(t, app, nil), "", made.Lock, made.Plugins)

	require.NoError(t, err)
	_, main := readHashed(t, out, "src/main.js")
	assert.Contains(t, main, `from"react/jsx-runtime"`, "JSX must be compiled for React's automatic runtime")
	assert.NotContains(t, main, "jsxDEV", "with the production runtime")
	assert.NotContains(t, main, "Props", "types must be stripped")
	assert.Contains(t, main, `"https://a.example"`, "a module that reads the env gets it")
	assert.NotContains(t, main, "import.meta")
	assert.NotRegexp(t, `["']\.\.?/`, main, "no module is left to import")
}

func TestBuild_Preload(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import "./a.ts"; import "greet"; import("./Lazy.tsx");`,
		"src/a.ts":     `export const a = 1;`,
		"src/Lazy.tsx": `export const lazy = 1;`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Regexp(t, `<link rel="modulepreload" href="\./udone/npm/[0-9a-f]{8}/greet/1\.0\.0/index\.js" integrity="sha384-[^"]+">`, string(page))
	assert.NotContains(t, string(page), `modulepreload" href="./src/`, "the entry's file, which holds the app, is the page's own script")
}

// The page's entries share modules, which must run once, so they are
// bundled together, and each entry's file loads that.
func TestBuild_Entries(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html": `<!-- importmap --><script type="module" src="/src/a.tsx"></script>` +
			`<script type="module" src="/src/b/b.ts"></script>`,
		"src/a.tsx":     `import { count } from "./shared.ts"; console.log("a", count()); await new Promise(() => {});`,
		"src/b/b.ts":    `import { count } from "../shared.ts"; console.log("b", count());`,
		"src/shared.ts": `let n = 0; export const count = () => ++n;`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	app, joined := readHashed(t, out, "udone/app.js")
	assert.Equal(t, 1, strings.Count(joined, "++"), "the shared module is there once")
	assert.Less(t, strings.Index(joined, `"a"`), strings.Index(joined, `"b"`), "the entries run in the page's order")
	assert.Equal(t, 2, strings.Count(joined, ".catch(reportError)"),
		"each entry starts as its script would, though the one before awaits forever")
	a, aCode := readHashed(t, out, "src/a.js")
	assert.Equal(t, `import "../`+app+`";`, aCode)
	b, bCode := readHashed(t, out, "src/b/b.js")
	assert.Equal(t, `import "../../`+app+`";`, bCode)
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `<link rel="modulepreload" href="`+href(app)+`">`)
	assert.Contains(t, string(page), `<script type="module" src="./`+a+`"></script><script type="module" src="./`+b+`"></script>`)
}

func TestBuild_Modules(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		files   map[string]string // besides index.html, below src
		want    []string          // in src/main.js
		wantNot []string
		wantErr string
	}{
		"circular imports": {
			files: map[string]string{
				"main.tsx": `import { even } from "./even.ts"; console.log(even(4));`,
				"even.ts":  `import { odd } from "./odd.ts"; export function even(n: number): boolean { return n === 0 || odd(n - 1); }`,
				"odd.ts":   `import { even } from "./even.ts"; export function odd(n: number): boolean { return n !== 0 && even(n - 1); }`,
			},
			want:    []string{"===0", "!==0"},
			wantNot: []string{"even.", "odd."},
		},
		"import()": {
			files: map[string]string{
				"main.tsx": `const { lazy } = await import("./Lazy.tsx"); console.log(lazy);`,
				"Lazy.tsx": `export const lazy = "lazy module";`,
			},
			want:    []string{`"lazy module"`},
			wantNot: []string{"Lazy."},
		},
		"other files": {
			files: map[string]string{
				"main.tsx":       `import "./parts/Part.tsx"; import data from "./main.json" with { type: "json" }; console.log(data);`,
				"main.json":      `{}`,
				"parts/p.json":   `[]`,
				"parts/Part.tsx": `import data from "./p.json" with { type: "json" }; console.log(data);`,
			},
			want: []string{`from"./main.json"with{type:"json"}`, `from"./parts/p.json"with{type:"json"}`},
		},
		"import.meta.url": {
			files: map[string]string{
				"main.tsx":      `import { logo } from "./parts/logo.ts"; console.log(logo, import.meta.url);`,
				"parts/logo.ts": `export const logo = new URL("./logo.svg", import.meta.url).href;`,
			},
			want: []string{`new URL("./main.js",import.meta.url)`, `new URL("./parts/logo.js",import.meta.url)`},
		},
		"modules without import or export": {
			files: map[string]string{
				"main.tsx":      `import "./vendor/umd.js"; import("./side.js");`,
				"vendor/umd.js": `(function (root, f) { if (typeof module === "object" && module.exports) module.exports = f(); else root.Lib = f(); })(globalThis, () => 1);`,
				"side.js":       `console.log("side", this);`,
			},
			// Modules, as the browser runs them: module is a global, and this
			// is undefined.
			want:    []string{`typeof module=="object"`, `console.log("side",void 0)`},
			wantNot: []string{"exports:{}"},
		},
		"import.meta.resolve": {
			files: map[string]string{
				"main.tsx":       `import { data, pkg } from "./parts/where.ts"; console.log(data, pkg);`,
				"parts/where.ts": `export const data = import.meta.resolve("./x.json"); export const pkg = import.meta.resolve("greet");`,
			},
			// Against the module's own URL, but for a bare specifier, which
			// the import map resolves.
			want:    []string{`new URL("./parts/where.js",import.meta.url)`, `import.meta.resolve(`},
			wantNot: []string{`import.meta.resolve("./x.json")`},
		},
		"file names that are not ASCII": {
			files: map[string]string{
				"main.tsx": `import "./部品/a.ts"; import data from "./データ.json" with { type: "json" }; console.log(data);`,
				"部品/a.ts":  `console.log(import.meta.url);`,
				"データ.json": `{}`,
			},
			want: []string{`new URL("./部品/a.js",import.meta.url)`, `from"./データ.json"with{type:"json"}`},
		},
		"import.meta.url in a string": {
			files: map[string]string{"main.tsx": `console.log("import.meta.url", import.meta.url);`},
			want:  []string{`"import.meta.url"`, `new URL("./main.js",import.meta.url)`},
		},
		"package": {
			files: map[string]string{"main.tsx": `export { hello } from "greet";`},
			want:  []string{`from"greet"`},
		},
		"without the extension, as TypeScript resolves it": {
			files: map[string]string{"main.tsx": `import "./a";`, "a.ts": `console.log(7);`},
			want:  []string{`console.log(7)`},
		},
		"missing file": {
			files:   map[string]string{"main.tsx": `import "./gone.ts";`},
			wantErr: `"./gone.ts"`,
		},
		"outside the app": {
			files:   map[string]string{"main.tsx": `import "../../x.ts";`},
			wantErr: `"../../x.ts"`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"index.html": testPage}
			for name, content := range tt.files {
				files["src/"+name] = content
			}
			app := testBuildApp(t, files)
			out := filepath.Join(app, "dist")

			err := build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			_, main := readHashed(t, out, "src/main.js")
			for _, want := range tt.want {
				assert.Contains(t, main, want)
			}
			for _, not := range tt.wantNot {
				assert.NotContains(t, main, not)
			}
		})
	}
}

func TestBuild_SameOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import "greet";`,
		"src/main.js":  `console.log("plain");`,
	})

	err := build(t, ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), importmap.LockID([]byte(testLock)), nil)

	assert.ErrorContains(t, err, "both build to src/main.js")
}

func TestBuild_CommonJS(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock:    importmap.LockID([]byte(testLock)),
		Plugins: []string{importmap.CommonJSPlugin},
		Production: importmap.Map{
			Imports:   map[string]string{"old": "old@1.0.0/index.js", "old/helper": "old@1.0.0/helper.js"},
			Integrity: map[string]string{"old@1.0.0/index.js": "", "old@1.0.0/lib.js": "", "old@1.0.0/helper.js": "", "old@1.0.0/util.js": ""},
			CommonJS:  []string{"old", "old/helper"},
			Requires: map[string]map[string]string{
				"old@1.0.0/index.js":  {"./lib.js": "old@1.0.0/lib.js"},
				"old@1.0.0/lib.js":    {"./helper.js": "old@1.0.0/helper.js", "./util.js": "old@1.0.0/util.js"},
				"old@1.0.0/helper.js": {},
				"old@1.0.0/util.js":   {},
			},
			Exports: map[string][]string{"old@1.0.0/index.js": {"hello"}, "old@1.0.0/helper.js": {"greeting"}},
			Fetch:   []string{"old@1.0.0/helper.js", "old@1.0.0/index.js", "old@1.0.0/lib.js", "old@1.0.0/util.js"},
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import { hello } from "old"; import { greeting } from "old/helper"; console.log(hello, greeting);`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{
		// Once NODE_ENV is set, it only forwards.
		"old@1.0.0/index.js": `'use strict'; if (process.env.NODE_ENV === 'production') { module.exports = require('./lib.js'); } else { module.exports = require('./lib.dev.js'); }`,
		"old@1.0.0/lib.js": `/** @license old */
"use strict";
const helper = require("./helper.js");
exports.hello = helper.greeting + require("./util.js").mark;`,
		"old@1.0.0/util.js":   `"use strict"; exports.mark = "util-mark";`, // only lib.js requires it
		"old@1.0.0/helper.js": `exports.greeting = "hi";`,                  // not strict
	})
	out := filepath.Join(app, "dist")

	_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

	require.NoError(t, err)
	loaders, err := filepath.Glob(filepath.Join(out, "udone", "cjs.*.js"))
	require.NoError(t, err)
	assert.Empty(t, loaders, "the CommonJS files are modules, which need no loader")
	dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
	require.NoError(t, err)
	require.Len(t, dirs, 1)
	packages := "udone/npm/" + filepath.Base(dirs[0]) + "/"
	assert.NoFileExists(t, filepath.Join(out, filepath.FromSlash(packages), "old", "1.0.0", "index.js"), "a file that only forwards is left out")
	lib, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(packages), "old", "1.0.0", "lib.js"))
	require.NoError(t, err)
	assert.Contains(t, string(lib), "@license old", "license comments are kept")
	assert.Regexp(t, `import\{r as \w+\}from"\./helper\.js"`, string(lib), "it imports what it requires")
	assert.NotContains(t, string(lib), "new Function", "a strict file is a function of the module")
	assert.Regexp(t, `export\{\w+ as default,\w+ as hello\}`, string(lib), "what no file requires exports what its wrapper would")
	assert.Contains(t, string(lib), "util-mark", "a file only it reaches is in its module")
	assert.NoFileExists(t, filepath.Join(out, filepath.FromSlash(packages), "old", "1.0.0", "util.js"))
	matches, err := filepath.Glob(filepath.Join(out, "udone", "cjs", "old.*.js"))
	require.NoError(t, err)
	assert.Empty(t, matches, "a specifier whose file no file requires needs no wrapper")
	helper, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(packages), "old", "1.0.0", "helper.js"))
	require.NoError(t, err)
	assert.Contains(t, string(helper), "new Function(", "a file that is not strict runs as the loader would run it, since a module is strict")
	assert.Regexp(t, `export\{[^}]*\bas r\b`, string(helper), "a file another requires exports r")
	assert.Regexp(t, `export\{[^}]*\bas greeting\b`, string(helper), "and, if a specifier names it, what its wrapper would")
	wrappers, err := filepath.Glob(filepath.Join(out, "udone", "cjs"))
	require.NoError(t, err)
	assert.Empty(t, wrappers, "no specifier needs a wrapper")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `"old":"./`+packages+`old/1.0.0/lib.js"`, "the specifier loads the file its entry forwards to")
	assert.Contains(t, string(page), `"old/helper":"./`+packages+`old/1.0.0/helper.js"`)
	assert.Contains(t, string(page), `<link rel="modulepreload" href="./`+packages+`old/1.0.0/helper.js" integrity="`+integrity(helper)+`">`+
		`<link rel="modulepreload" href="./`+packages+`old/1.0.0/lib.js" integrity="`+integrity(lib)+`">`,
		"the files load first thing, each checked against its hash")
	assert.NotContains(t, string(page), "old/1.0.0/index.js")
	assert.NotContains(t, string(page), "old@1.0.0/util.js")
}

// The CommonJS file that an ES module of a package imports by a relative
// path exports what its wrapper would, so the import needs no import map.
func TestBuild_CommonJSRelative(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock:    importmap.LockID([]byte(testLock)),
		Plugins: []string{importmap.CommonJSPlugin},
		Production: importmap.Map{
			Imports:   map[string]string{"ee": "ee@1.0.0/index.mjs"},
			Integrity: map[string]string{"ee@1.0.0/index.mjs": "", "ee@1.0.0/index.js": "", "ee@1.0.0/impl.js": ""},
			Requires: map[string]map[string]string{
				"ee@1.0.0/index.js": {"./impl.js": "ee@1.0.0/impl.js"},
				"ee@1.0.0/impl.js":  {},
			},
			Exports:  map[string][]string{"ee@1.0.0/index.js": {"EventEmitter"}},
			Relative: []string{"ee@1.0.0/index.js"},
			Fetch:    []string{"ee@1.0.0/impl.js", "ee@1.0.0/index.js"},
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import EventEmitter from "ee"; console.log(new EventEmitter());`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{
		"ee@1.0.0/index.mjs": `import EventEmitter from "./index.js"; export { EventEmitter }; export default EventEmitter;`,
		// It only forwards, but the ES module imports the file itself.
		"ee@1.0.0/index.js": `module.exports = require("./impl.js");`,
		"ee@1.0.0/impl.js":  `function EventEmitter() {} module.exports = EventEmitter; module.exports.EventEmitter = EventEmitter;`,
	})
	out := filepath.Join(app, "dist")

	_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

	require.NoError(t, err)
	dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
	require.NoError(t, err)
	require.Len(t, dirs, 1)
	file, err := os.ReadFile(filepath.Join(dirs[0], "ee", "1.0.0", "index.js"))
	require.NoError(t, err, "a file an ES module imports is kept, though it forwards")
	assert.Regexp(t, `export\{[^}]*\bas default\b`, string(file))
	assert.Regexp(t, `export\{[^}]*\bas EventEmitter\b`, string(file))
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.NotContains(t, string(page), "cjs/ee", "the import needs no wrapper")
}

// Each entry of an ES module package is one module with the files only it
// reaches, but a file two entries import is still one module, so that both
// share its state.
// The paths build chooses have no @, whatever a host does with one (#304): a
// scoped package's name and every version go below udone/ as directories. A
// package's own file keeps its name, @ and all, and the page asks for it as
// the package does: written %40, the browser would run it twice.
func TestBuild_NoAt(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	files := []string{"@scope/icons@1.0.0/index.js", "@scope/icons@1.0.0/b.js", "@scope/icons@1.0.0/util@2.js"}
	integrityOf := map[string]string{}
	for _, f := range files {
		integrityOf[f] = ""
	}
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Production: importmap.Map{
			Imports:   map[string]string{"@scope/icons": files[0], "@scope/icons/b": files[1]},
			Integrity: integrityOf,
			Preload:   files,
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import { a } from "@scope/icons"; import { b } from "@scope/icons/b"; console.log(a, b);`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{
		files[0]: `import { u } from "./util@2.js"; export const a = u + "a";`,
		files[1]: `import { u } from "./util@2.js"; export const b = u + "b";`,
		files[2]: `export const u = "util-mark";`,
	})
	out := filepath.Join(app, "dist")

	_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

	require.NoError(t, err)
	dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
	require.NoError(t, err)
	require.Len(t, dirs, 1)
	icons := "udone/npm/" + filepath.Base(dirs[0]) + "/scope/icons/1.0.0/"
	require.NoError(t, filepath.WalkDir(out, func(name string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, name)
		chosen := strings.TrimSuffix(filepath.ToSlash(rel), "util@2.js") // the package's own name
		assert.NotContains(t, chosen, "@", "build chose no @ in %s", rel)
		return nil
	}))
	index, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(icons+"index.js")))
	require.NoError(t, err)
	assert.Contains(t, string(index), `"./util@2.js"`, "the package asks for its own file by its name")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `<link rel="modulepreload" href="./`+icons+`util@2.js"`, "the page asks for it by the same URL")
	assert.Contains(t, string(page), `"@scope/icons":"./`+icons+`index.js"`, "a specifier keeps its @; only its URL has none")
	assert.NotContains(t, string(page), "%40", "no URL is written another way than its file")
}

func TestBuild_ESModules(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	files := []string{
		"lib@1.0.0/index.js", "lib@1.0.0/b.js", "lib@1.0.0/only-a.js", "lib@1.0.0/state.js",
		"lib@1.0.0/deep.js", "lib@1.0.0/lazy.js", "other@1.0.0/index.js",
	}
	integrityOf := map[string]string{}
	for _, f := range files {
		integrityOf[f] = ""
	}
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Production: importmap.Map{
			Imports:   map[string]string{"lib": "lib@1.0.0/index.js", "lib/b": "lib@1.0.0/b.js", "other": "other@1.0.0/index.js"},
			Integrity: integrityOf,
			Redirects: map[string]string{"lib@1.0.0/deep": "lib@1.0.0/deep.js"},
			Preload:   slices.DeleteFunc(slices.Clone(files), func(f string) bool { return f == "lib@1.0.0/lazy.js" }),
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import { a } from "lib"; import { b } from "lib/b"; console.log(a, b);`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{
		"lib@1.0.0/index.js":   `import { owner } from "./state.js"; import { onlyA } from "./only-a.js"; export const a = [owner, onlyA, () => import("./lazy.js")];`,
		"lib@1.0.0/b.js":       `import { owner } from "./state.js"; export const b = owner;`,
		"lib@1.0.0/only-a.js":  `import { other } from "other"; export const onlyA = "only-a-mark" + other;`,
		"lib@1.0.0/state.js":   `import { deep } from "./deep"; export const owner = { mark: "state-mark", deep };`,
		"lib@1.0.0/deep.js":    `export const deep = "deep-mark";`,
		"lib@1.0.0/lazy.js":    `export const lazy = "lazy-mark";`,
		"other@1.0.0/index.js": `export const other = "other-mark";`,
	})
	out := filepath.Join(app, "dist")

	_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

	require.NoError(t, err)
	dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
	require.NoError(t, err)
	require.Len(t, dirs, 1)
	written := map[string]string{}
	require.NoError(t, filepath.WalkDir(dirs[0], func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dirs[0], p)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(p)
		written[filepath.ToSlash(rel)] = string(content)
		return err
	}))
	assert.ElementsMatch(t, []string{"lib/1.0.0/index.js", "lib/1.0.0/b.js", "lib/1.0.0/state.js", "lib/1.0.0/lazy.js", "other/1.0.0/index.js"},
		slices.Collect(maps.Keys(written)), "what only one module reaches is in it")
	for _, mark := range []string{"state-mark", "deep-mark", "only-a-mark", "lazy-mark", "other-mark"} {
		count := 0
		for _, content := range written {
			count += strings.Count(content, mark)
		}
		assert.Equal(t, 1, count, "%s is in one module, so it runs once", mark)
	}
	assert.Contains(t, written["lib/1.0.0/index.js"], "only-a-mark")
	assert.Contains(t, written["lib/1.0.0/state.js"], "deep-mark", "a file only a shared one imports joins it")
	assert.Regexp(t, `from"\./state\.js"`, written["lib/1.0.0/index.js"], "both entries import the shared file by its URL")
	assert.Regexp(t, `from"\./state\.js"`, written["lib/1.0.0/b.js"])
	assert.Contains(t, written["lib/1.0.0/index.js"], `import("./lazy.js")`, "what an import() loads stays apart, loaded when asked")
	assert.Regexp(t, `from"other"`, written["lib/1.0.0/index.js"], "another package is imported by its specifier")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	for _, gone := range []string{"only-a.js", "deep.js", "lib/1.0.0/deep\""} {
		assert.NotContains(t, string(page), gone, "a joined file is neither mapped nor preloaded")
	}
	assert.Contains(t, string(page), `<link rel="modulepreload" href="./`+"udone/npm/"+filepath.Base(dirs[0])+`/lib/1.0.0/state.js" integrity="`+integrity([]byte(written["lib/1.0.0/state.js"]))+`">`)
}

func TestBuild_Packages(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{"index.html": testPage, "src/main.tsx": `import "greet";`})
	tree := packageTree(t, app, nil)
	apptest.Write(t, filepath.Join(tree, "greet", "index.js"), `export const file = "changed";`)

	_, err := Build(ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), tree, "", importmap.LockID([]byte(testLock)), nil)

	assert.ErrorContains(t, err, "greet@1.0.0/index.js in the cache does not match js.importmap.json",
		"a package file must be the one the record names before it is minified")
}

func TestBuild_DevelopmentOnlyRecord(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Map:  importmap.Map{Imports: map[string]string{"greet": "greet@1.0.0/dev.js"}},
	}
	app := apptest.App(t, map[string]string{"index.html": testPage, "src/main.tsx": `import "greet";`})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)

	err = build(t, ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), made.Lock, nil)

	assert.ErrorContains(t, err, "does not cover greet; run udone tidy", "a record from before the production map must be made again")
}

func TestBuild_Record(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		main    string
		lock    string
		plugins []string
		remove  bool
		want    string
	}{
		"missing":         {main: `import "greet";`, lock: testLock, remove: true, want: "js.importmap.json is missing"},
		"from other lock": {main: `import "greet";`, lock: `{"version":"5","x":1}`, want: "another js.lock"},
		"not covering":    {main: `import "greet"; import "other";`, lock: testLock, want: "does not cover other"},
		"other plugins":   {main: `import "greet";`, lock: testLock, plugins: []string{"commonjs"}, want: "with other plugins"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := testBuildApp(t, map[string]string{"index.html": testPage, "src/main.tsx": tt.main, "dist/keep": "x"})
			if tt.remove {
				require.NoError(t, os.Remove(filepath.Join(app, "js.importmap.json")))
			}

			err := build(t, ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), importmap.LockID([]byte(tt.lock)), tt.plugins)

			assert.ErrorContains(t, err, tt.want)
			assert.FileExists(t, filepath.Join(app, "dist", "keep"), "a failed build must leave the output alone")
		})
	}
}

func TestBuild_RecordWalked(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		files   map[string]string
		plugins []string
	}{
		// The bundle fails, but the record's error is the one to fix first.
		"beside a bundle error": {files: map[string]string{
			"src/main.tsx": `import "greet"; import "other"; import "./a.txt";`,
			"src/a.txt":    `a`,
		}},
		// The env drops the import from the bundle; the walk still finds it.
		"only where the env is not": {
			files:   map[string]string{"src/main.tsx": `import "greet"; if (import.meta.env.DEV) import("other");`},
			plugins: []string{"vite-env"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tt.files["index.html"] = testPage
			app := testBuildApp(t, tt.files)
			recordPath := filepath.Join(app, "js.importmap.json")
			made, err := importmap.Read(recordPath)
			require.NoError(t, err)
			made.Plugins = tt.plugins
			_, err = importmap.Write(recordPath, &made)
			require.NoError(t, err)

			err = build(t, ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), importmap.LockID([]byte(testLock)), tt.plugins)

			assert.ErrorContains(t, err, "does not cover other; run udone tidy")
			assert.NoDirExists(t, filepath.Join(app, "dist"), "a failed check must write nothing")
		})
	}
}

func TestBundled_Covers(t *testing.T) {
	record := &importmap.Map{Imports: map[string]string{"greet": "greet@1.0.0/index.js"}}
	tests := map[string]struct {
		scripts *bundled
		made    *importmap.Map
		want    bool
	}{
		"covered":      {scripts: &bundled{imports: map[string]bool{"greet": true}}, made: record, want: true},
		"not covering": {scripts: &bundled{imports: map[string]bool{"greet": true, "other": true}}, made: record},
		"rewritten":    {scripts: &bundled{imports: map[string]bool{"greet": true}, rewritten: true}, made: record},
		"with barrels": {scripts: &bundled{imports: map[string]bool{"greet": true}}, made: &importmap.Map{
			Imports: record.Imports,
			Barrels: map[string]importmap.Barrel{"greet": {Names: []string{"hello"}}},
		}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.scripts.covers(tt.made))
		})
	}
}

func TestClearOut(t *testing.T) {
	tests := map[string]struct {
		out      string // relative to a directory holding "app"
		existing string // a file already in out
		kept     bool   // whether existing survives
		wantErr  bool
	}{
		"own directory, with files": {out: "app/dist", existing: "old.js"},
		"outside, new":              {out: "site"},
		"outside, with files":       {out: "site", existing: "notes.txt", kept: true},
		"the app":                   {out: "app", existing: "src/main.tsx", kept: true, wantErr: true},
		"above the app":             {out: ".", existing: "app/src/main.tsx", kept: true, wantErr: true},
		"inside sources":            {out: "app/src/dist", wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			app, out := filepath.Join(root, "app"), filepath.Join(root, filepath.FromSlash(tt.out))
			apptest.Write(t, filepath.Join(app, "src", "main.tsx"), "")
			if tt.existing != "" {
				apptest.Write(t, filepath.Join(out, filepath.FromSlash(tt.existing)), "x")
			}

			err := clearOut(app, out)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.DirExists(t, out)
			}
			if tt.existing != "" {
				_, statErr := os.Stat(filepath.Join(out, filepath.FromSlash(tt.existing)))
				assert.Equal(t, tt.kept, statErr == nil)
			}
		})
	}
}

// A path through \\localhost\C$ is another volume than C: to Go, as a
// second drive is, so this needs no second drive.
func TestClearOut_OtherVolume(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("volumes are a Windows notion")
	}
	app := filepath.Join(t.TempDir(), "app")
	apptest.Write(t, filepath.Join(app, "src", "main.tsx"), "")
	out := filepath.Join(t.TempDir(), "site")
	unc := `\\localhost\` + strings.Replace(out, ":", "$", 1)
	if _, err := os.Stat(filepath.Dir(unc)); err != nil {
		t.Skip("no administrative share here:", err)
	}

	err := clearOut(app, unc)

	assert.NoError(t, err)
	assert.DirExists(t, out)
}

// build is Build for a test that looks at the output and not the warnings.
// build builds the app with a package tree that packageTree writes for its
// record.
func build(tb testing.TB, ctx context.Context, c compiler, styles styleCompiler, appDir, outDir, lockID string, plugins []string) error {
	tb.Helper()
	_, err := Build(ctx, c, styles, appDir, outDir, packageTree(tb, appDir, nil), "", lockID, plugins)
	return err
}

// packageTree writes an unpacked package tree for the production files of the
// app's record, and gives the record their hashes. A file has its content in
// contents, or else a line that names it: an ES module, or CommonJS if the
// record says so. Without a record, the tree is empty.
func packageTree(tb testing.TB, app string, contents map[string]string) string {
	tb.Helper()
	tree := tb.TempDir()
	name := filepath.Join(app, "js.importmap.json")
	made, err := importmap.Read(name)
	if errors.Is(err, fs.ErrNotExist) {
		return tree
	}
	require.NoError(tb, err)
	for file := range made.Production.Integrity {
		content, ok := contents[file]
		if _, commonJS := made.Production.Requires[file]; !ok && commonJS {
			content = `"use strict"; exports.file = "` + file + `";`
		} else if !ok {
			content = `export const file = "` + file + `";`
		}
		treePath, err := importmap.TreePath(file)
		require.NoError(tb, err)
		apptest.Write(tb, filepath.Join(tree, filepath.FromSlash(treePath)), content)
		made.Production.Integrity[file] = integrity([]byte(content))
	}
	_, err = importmap.Write(name, &made)
	require.NoError(tb, err)
	return tree
}

// The @font-face rules of a package's style sheet that a module imports are
// written to a sheet of their own below udone's files, which the head
// preloads and the end of the body links, as the faces of an app's sheet are;
// what is left, if anything, is the sheet the head links in the package's
// place. Each link carries the hash of the file it names, and the faces stay
// in the hosted sheet unless every one has font-display: swap and the page
// shows something before its script runs.
func TestBuild_PackageSheetFaces(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	const face = "@font-face{font-family:g;src:url(../../npm/DIR/greet/1.0.0/font.woff2);font-display:swap}"
	tests := map[string]struct {
		sheet       string // the package's
		body        string // what index.html shows before its script runs
		rest, faces string // the sheets build writes from it, if any
	}{
		"faces and rules": {
			sheet: "/*! greet license */\n@font-face { font-family: g; src: url(./font.woff2); font-display: swap }\np { color: red }",
			rest:  "/*! greet license */p{color:red}\n",
			faces: "/*! greet license */" + face,
		},
		"faces only": {
			sheet: "/*! greet license */\n@font-face { font-family: g; src: url(./font.woff2); font-display: swap }",
			faces: "/*! greet license */" + face,
		},
		"a face that blocks": {
			sheet: "@font-face { font-family: g; src: url(./font.woff2); font-display: block }",
		},
		"a page its script draws": {
			sheet: "/*! greet license */\n@font-face { font-family: g; src: url(./font.woff2); font-display: swap }\np { color: red }",
			body:  `<div id="root"></div>`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			made := &importmap.Record{
				Lock: importmap.LockID([]byte(testLock)),
				Production: importmap.Map{
					Imports:   map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
					Integrity: map[string]string{"greet@1.0.0/style.css": "", "greet@1.0.0/font.woff2": ""},
					Styles:    []string{"greet/style.css"},
				},
			}
			if tt.body == "" {
				tt.body = `<p>x</p>`
			}
			app := apptest.App(t, map[string]string{
				"index.html":   `<html><head><!-- importmap --></head><body>` + tt.body + `<script type="module" src="/src/main.tsx"></script></body></html>`,
				"src/main.tsx": `import "greet/style.css"; console.log(1);`,
			})
			_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
			require.NoError(t, err)
			tree := packageTree(t, app, map[string]string{
				"greet@1.0.0/style.css":  tt.sheet,
				"greet@1.0.0/font.woff2": "font",
			})
			out := filepath.Join(app, "dist")

			_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

			require.NoError(t, err)
			dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
			require.NoError(t, err)
			require.Len(t, dirs, 1)
			dir := func(s string) string { return strings.ReplaceAll(s, "DIR", filepath.Base(dirs[0])) }
			page, err := os.ReadFile(filepath.Join(out, "index.html"))
			require.NoError(t, err)
			written, err := filepath.Glob(filepath.Join(out, "udone", "css", "greet", "style.*.css"))
			require.NoError(t, err)
			if tt.faces == "" {
				assert.Empty(t, written)
				assert.Regexp(t, `<link rel="stylesheet" href="\./udone/npm/[0-9a-f]{8}/greet/1\.0\.0/style\.css" integrity="sha384-[^"]+" crossorigin="anonymous">`, string(page))
				assert.NotContains(t, string(page), `rel="preload"`)
				return
			}
			linked := func(name, content string) string {
				return `href="\./` + regexp.QuoteMeta(name) + `" integrity="` + regexp.QuoteMeta(integrity([]byte(content))) + `" crossorigin="anonymous"`
			}
			facesName, faces := readHashed(t, out, "udone/css/greet/style.fonts.css")
			assert.Equal(t, dir(tt.faces), faces)
			assert.Regexp(t, `<link rel="preload" as="style" `+linked(facesName, faces)+`>.*<script type="module" src="\./src/main\.`, string(page), "preloaded in the head, before the page's scripts")
			assert.Regexp(t, `</script><link rel="stylesheet" `+linked(facesName, faces)+`></body>`, string(page), "linked at the end of the body")
			assert.NotRegexp(t, `<link[^>]*greet/1\.0\.0/style\.css`, string(page), "the hosted sheet is not linked")
			if tt.rest == "" {
				assert.Len(t, written, 1, "nothing but comments is left")
				assert.NotRegexp(t, `<head>.*<link rel="stylesheet".*</head>`, string(page))
				return
			}
			restName, rest := readHashed(t, out, "udone/css/greet/style.css")
			assert.Equal(t, tt.rest, rest)
			assert.Regexp(t, `<head>.*<link rel="stylesheet" `+linked(restName, rest)+`>.*</head>`, string(page))
		})
	}
}

// The app's import of a package's style sheet is a link in index.html, in its
// place among the app's own, and the sheet's font is hosted beside it.
func TestBuild_PackageStyleSheet(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Production: importmap.Map{
			Imports:   map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
			Integrity: map[string]string{"greet@1.0.0/style.css": "", "greet@1.0.0/font.woff2": ""},
			Styles:    []string{"greet/style.css"},
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":    testPage,
		"src/main.tsx":  `import "greet/style.css"; import "./index.css"; console.log(1);`,
		"src/index.css": `p { color: red }`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{
		"greet@1.0.0/style.css":  `@font-face { font-family: g; src: url(./font.woff2) }`,
		"greet@1.0.0/font.woff2": "font",
	})
	out := filepath.Join(app, "dist")

	_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

	require.NoError(t, err)
	dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
	require.NoError(t, err)
	require.Len(t, dirs, 1)
	assert.FileExists(t, filepath.Join(dirs[0], "greet", "1.0.0", "font.woff2"))
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Regexp(t, `<link rel="stylesheet" href="\./udone/npm/[0-9a-f]{8}/greet/1\.0\.0/style\.css" integrity="sha384-[^"]+" crossorigin="anonymous"><link rel="stylesheet" href="\./src/index\.[0-9a-f]{8}\.css">`, string(page))
	assert.Regexp(t, `"greet/style\.css":"\./udone/css/greet/style\.css\.[0-9a-f]{8}\.js"`, string(page), "a module that is copied, not bundled, imports it so")
	scripts, err := filepath.Glob(filepath.Join(out, "src", "main.*.js"))
	require.NoError(t, err)
	require.Len(t, scripts, 1)
	script, err := os.ReadFile(scripts[0])
	require.NoError(t, err)
	assert.NotContains(t, string(script), "style.css", "the page links it already")
}

// A style sheet of the app is written with the sheets it @imports joined into
// it, in their order and under their conditions: its own plain sheets and the
// packages' sheets a bare specifier names, of which the record has the file.
// Each url() still names the file it named from the sheet it was in, and an
// @import of what is not joined, as a CSS module, the sheet it named. One
// the record does not have stops the build.
func TestBuild_SheetJoinsImports(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		style string
		want  string // the joined src/style.css, with DIR for the packages' directory
		err   string
	}{
		"package sheet": {
			style: `@import "greet/style.css"; p { color: red }`,
			want: "/*! greet license */@font-face{font-family:g;src:url(../udone/npm/DIR/greet/1.0.0/font.woff2)}" +
				"p{color:red}\n",
		},
		"app sheets in order": {
			style: `@import "./base/fonts.css"; @import "./theme.css"; p { color: red }`,
			want: "/*! greet license */@font-face{font-family:g;src:url(../udone/npm/DIR/greet/1.0.0/font.woff2)}" +
				"b{background:url(./base/dot.png)}i{color:#00f}p{color:red}\n",
		},
		"conditions": {
			style: `@import "./theme.css" print; @import "./wide.css" layer(base) supports(display: grid) (min-width: 40em);`,
			want: "@media print{i{color:#00f}}" +
				"@media(min-width:40em){@supports (display: grid){@layer base{div{display:grid}}}}\n",
		},
		"imported twice": {
			style: `@import "./theme.css"; @import "./also.css"; @import "./theme.css";`,
			want:  "u{color:green}i{color:#00f}\n",
		},
		"CSS module": {
			style: `@import "./base/module.css"; p { color: red }`,
			want:  "@import\"./base/card.module.css\";p{color:red}\n",
		},
		"not in the record": {
			style: `@import "other/style.css";`,
			err:   `src/style.css imports "other/style.css", which js.importmap.json does not list as a style sheet; run udone tidy`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			made := &importmap.Record{
				Lock: importmap.LockID([]byte(testLock)),
				Production: importmap.Map{
					Imports:   map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
					Integrity: map[string]string{"greet@1.0.0/style.css": "", "greet@1.0.0/font.woff2": ""},
					Styles:    []string{"greet/style.css"},
				},
			}
			app := apptest.App(t, map[string]string{
				"index.html":               testPage,
				"src/main.tsx":             `console.log(1);`,
				"src/style.css":            tt.style,
				"src/base/fonts.css":       `@import url(greet/style.css); b { background: url(dot.png) }`,
				"src/base/dot.png":         "png",
				"src/base/module.css":      `@import "./card.module.css";`,
				"src/base/card.module.css": `.card { color: red }`,
				"src/theme.css":            `i { color: blue }`,
				"src/also.css":             `@import "./theme.css"; u { color: green }`,
				"src/wide.css":             `div { display: grid }`,
			})
			_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
			require.NoError(t, err)
			tree := packageTree(t, app, map[string]string{
				"greet@1.0.0/style.css":  "/*! greet license */\n@font-face { font-family: g; src: url(./font.woff2) }",
				"greet@1.0.0/font.woff2": "font",
			})
			out := filepath.Join(app, "dist")

			_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

			if tt.err != "" {
				assert.EqualError(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
			require.NoError(t, err)
			require.Len(t, dirs, 1)
			assert.FileExists(t, filepath.Join(dirs[0], "greet", "1.0.0", "font.woff2"))
			_, style := readHashed(t, out, "src/style.css")
			assert.Equal(t, strings.ReplaceAll(tt.want, "DIR", filepath.Base(dirs[0])), style)
		})
	}
}

// A package's sheet is joined only if its bytes in the package tree have the
// hash the record gives them.
func TestSheetJoiner_Join_Integrity(t *testing.T) {
	app := apptest.App(t, map[string]string{"src/style.css": `@import "greet/style.css";`})
	tree := t.TempDir()
	apptest.Write(t, filepath.Join(tree, "greet", "style.css"), `p { color: red }`)
	tests := map[string]struct {
		integrity string
		err       string
	}{
		"matches": {integrity: integrity([]byte(`p { color: red }`))},
		"differs": {
			integrity: integrity([]byte(`p { color: blue }`)),
			err:       "greet@1.0.0/style.css in the cache does not match js.importmap.json; delete " + tree + " and build again",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			j := sheetJoiner{appDir: app, pkgDir: tree, dir: "udone/npm/12345678/", made: &importmap.Map{
				Imports:   map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
				Integrity: map[string]string{"greet@1.0.0/style.css": tt.integrity},
				Styles:    []string{"greet/style.css"},
			}}

			css, _, err := j.join("src/style.css")

			if tt.err != "" {
				assert.EqualError(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "p{color:red}\n", string(css))
		})
	}
}

// A style sheet whose join would move an @import it leaves, such as a URL,
// ahead of the rules of a sheet that comes before it is written as it is,
// with its @imports, and the build says so; one whose @imports left come
// first is joined.
func TestBuild_SheetJoinKeepsOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	const unjoined = "src/style.css keeps its @imports, for joining them would move its @import of %q ahead of rules that come before it"
	tests := map[string]struct {
		style   string
		want    string // src/style.css
		warning string
	}{
		"URL between joined sheets": {
			style:   `@import "./a.css"; @import url("https://cdn.example/x.css"); @import "./b.css"; p { color: red }`,
			want:    `@import"./a.css";@import"https://cdn.example/x.css";@import"./b.css";p{color:red}` + "\n",
			warning: fmt.Sprintf(unjoined, "https://cdn.example/x.css"),
		},
		"URL in a joined sheet": {
			style:   `@import "./a.css"; @import "./cdn.css";`,
			want:    `@import"./a.css";@import"./cdn.css";` + "\n",
			warning: fmt.Sprintf(unjoined, "https://cdn.example/x.css"),
		},
		"query after a joined sheet": {
			style:   `@import "./a.css"; @import "./b.css?v=1";`,
			want:    `@import"./a.css";@import"./b.css?v=1";` + "\n",
			warning: fmt.Sprintf(unjoined, "./b.css?v=1"),
		},
		"CSS module after a joined sheet": {
			style:   `@import "./a.css"; @import "./card.module.css";`,
			want:    `@import"./a.css";@import"./card.module.css";` + "\n",
			warning: fmt.Sprintf(unjoined, "./card.module.css"),
		},
		"URL first": {
			style: `@import url("https://cdn.example/x.css"); @import "./a.css"; p { color: red }`,
			want:  `@import"https://cdn.example/x.css";a{color:red}p{color:red}` + "\n",
		},
		"URL in the first joined sheet": {
			style: `@import "./cdn.css"; @import "./a.css";`,
			want:  `@import"https://cdn.example/x.css";s{color:red}a{color:red}` + "\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			made := &importmap.Record{Lock: importmap.LockID([]byte(testLock))}
			app := apptest.App(t, map[string]string{
				"index.html":          testPage,
				"src/main.tsx":        `console.log(1);`,
				"src/style.css":       tt.style,
				"src/a.css":           `a { color: red }`,
				"src/b.css":           `b { color: red }`,
				"src/cdn.css":         `@import url("https://cdn.example/x.css"); s { color: red }`,
				"src/card.module.css": `.card { color: red }`,
			})
			_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
			require.NoError(t, err)
			out := filepath.Join(app, "dist")

			warnings, err := Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, packageTree(t, app, nil), "", made.Lock, made.Plugins)

			require.NoError(t, err)
			_, style := readHashed(t, out, "src/style.css")
			assert.Equal(t, tt.want, style)
			if tt.warning == "" {
				assert.Empty(t, warnings)
			} else {
				assert.Equal(t, []string{tt.warning}, warnings)
			}
		})
	}
}

// A CSS module that @imports a package's sheet by its specifier gets the URL
// of the hosted file in its compiled sheet, as a plain sheet does.
func TestBuild_CSSModuleImportsPackageSheet(t *testing.T) {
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
		"index.html":          testPage,
		"src/main.tsx":        `import styles from "./card.module.css"; console.log(styles.card);`,
		"src/card.module.css": `@import "greet/style.css"; .card { color: green }`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	tree := packageTree(t, app, map[string]string{"greet@1.0.0/style.css": `.greet { color: red }`})
	out := filepath.Join(app, "dist")

	_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

	require.NoError(t, err)
	dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
	require.NoError(t, err)
	require.Len(t, dirs, 1)
	compiled, err := os.ReadFile(filepath.Join(out, "src", "card.module.css"))
	require.NoError(t, err)
	assert.Contains(t, string(compiled), `@import"../udone/npm/`+filepath.Base(dirs[0])+`/greet/1.0.0/style.css";`)
	assert.Regexp(t, `\.card_[0-9a-f]{8}_card\{`, string(compiled))
}

// A CSS module's classes are bundled in, and its sheet, with the same class
// names, linked from the page; a module that is copied imports both.
// An import of one of a CSS module's names says how to write it.
func TestBuild_CSSModule_NamedImport(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":          testPage,
		"src/main.tsx":        `import { title } from "./card.module.css"; console.log(title);`,
		"src/card.module.css": `.title { color: green }`,
	})

	err := build(t, ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), importmap.LockID([]byte(testLock)), nil)

	assert.ErrorContains(t, err, `src/main.tsx: imports "title" from src/card.module.css, but a CSS module exports only its default`)
}

func TestBuild_CSSModule(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":          testPage,
		"src/main.tsx":        `import styles from "./card.module.css"; import "./plain.js"; console.log(styles.title);`,
		"src/plain.js":        `import styles from "./card.module.css"; console.log(styles.title);`,
		"src/card.module.css": `.title { color: green }`,
	})
	out := filepath.Join(app, "dist")

	err := build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil)

	require.NoError(t, err)
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	links := regexp.MustCompile(`<link rel="stylesheet" href="\./(src/card\.module\.[0-9a-f]{8}\.css)">`).FindStringSubmatch(string(page))
	require.Len(t, links, 2, string(page))
	sheet, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(links[1])))
	require.NoError(t, err)
	name := regexp.MustCompile(`card_[0-9a-f]{8}_title`).FindString(string(sheet))
	require.NotEmpty(t, name, string(sheet))
	scripts, err := filepath.Glob(filepath.Join(out, "src", "main.*.js"))
	require.NoError(t, err)
	require.Len(t, scripts, 1)
	script, err := os.ReadFile(scripts[0])
	require.NoError(t, err)
	assert.Contains(t, string(script), name, "the bundle has the sheet's class names")
	copied, err := os.ReadFile(filepath.Join(out, "src", "card.module.css.js"))
	require.NoError(t, err)
	assert.Contains(t, string(copied), name)
	assert.Contains(t, string(copied), `new URL("./card.module.css", import.meta.url)`)
	compiled, err := os.ReadFile(filepath.Join(out, "src", "card.module.css"))
	require.NoError(t, err)
	assert.Contains(t, string(compiled), name, "what the copied module links has the same names")
}

// The @font-face rules of a sheet are taken out, in their order, with the
// comments before them, only when each is at the top level and has
// font-display: swap, under which the face may arrive at any time.
func TestSplitFaces(t *testing.T) {
	const swap = "@font-face{font-family:g;src:url(a.woff2);font-display:swap}"
	tests := map[string]struct {
		css, rest, faces string
	}{
		"faces among rules": {
			css:   "@import\"./card.module.css\";/*! license */" + swap + "@font-face{font-display:swap;font-family:h}p{color:red}",
			rest:  "@import\"./card.module.css\";/*! license */p{color:red}",
			faces: "/*! license */" + swap + "@font-face{font-display:swap;font-family:h}",
		},
		"braces in strings": {
			css:   `@font-face{font-family:"a}b";src:url("x{.woff2");font-display:swap}p{content:"}"}`,
			rest:  `p{content:"}"}`,
			faces: `@font-face{font-family:"a}b";src:url("x{.woff2");font-display:swap}`,
		},
		"no faces": {
			css:  "p{color:red}",
			rest: "p{color:red}",
		},
		"a face without swap": {
			css:  swap + "@font-face{font-family:h;font-display:block}p{color:red}",
			rest: swap + "@font-face{font-family:h;font-display:block}p{color:red}",
		},
		"a face without font-display": {
			css:  swap + "@font-face{font-family:h}",
			rest: swap + "@font-face{font-family:h}",
		},
		"a face in @media": {
			css:  swap + "@media print{" + swap + "}",
			rest: swap + "@media print{" + swap + "}",
		},
		"a face in @layer": {
			css:  "@layer base{" + swap + "}",
			rest: "@layer base{" + swap + "}",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rest, faces := splitFaces(tt.css)

			assert.Equal(t, tt.rest, rest)
			assert.Equal(t, tt.faces, faces)
		})
	}
}

// A page has static content if its body shows text or an element before its
// scripts run; its scripts, the empty element they draw into, comments and
// the head do not count.
func TestStaticContent(t *testing.T) {
	tests := map[string]struct {
		page string
		want bool
	}{
		"a splash":      {page: `<html><head><title>App</title></head><body><div id="splash"><img src="/logo.svg"></div><script type="module" src="/src/main.tsx"></script></body></html>`, want: true},
		"a heading":     {page: `<body><h1>Tasks</h1><div id="root"></div><script type="module" src="/src/main.tsx"></script></body>`, want: true},
		"text":          {page: `<body>Loading<script type="module" src="/src/main.tsx"></script></body>`, want: true},
		"a mount point": {page: `<html><head><title>App</title><style>p { color: red }</style></head><body><div id="root"></div><script type="module" src="/src/main.tsx"></script></body></html>`},
		"nested mounts": {page: `<body><main><div id="root"> </div></main><script type="module" src="/src/main.tsx"></script></body>`},
		"a comment":     {page: `<body><!-- <h1>Tasks</h1> --><noscript>Turn on JavaScript</noscript><script type="module" src="/src/main.tsx"></script></body>`},
		"no body tag":   {page: `<link rel="stylesheet" href="/src/style.css"><script type="module" src="/src/main.tsx"></script>`},
		"no page":       {page: ``},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, staticContent(tt.page))
		})
	}
}

// The @font-face rules of a style sheet that the page links, all with
// font-display: swap, are written to a sheet of their own, which the head
// preloads and the end of the body links, after the page's content, where it
// holds up no paint. The sheet the head links keeps the rest, and the sheet's
// own name all of it.
func TestBuild_SheetFaces(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	const face = "@font-face{font-family:g;src:url(../udone/npm/DIR/greet/1.0.0/font.woff2);font-display:swap}"
	tests := map[string]struct {
		page, main, display string
		linked, faces       string // the sheet the page links, and the faces' sheet, if any
		link                string // the page's links to the sheets, with FACES for the faces' sheet's name
	}{
		"linked by the page": {
			page:    `<html><head><link rel="stylesheet" href="/src/style.css"><!-- importmap --></head><body><p>x</p><script type="module" src="/src/main.tsx"></script></body></html>`,
			main:    `console.log(1);`,
			display: "swap",
			linked:  "/*! greet license */p{color:red}\n",
			faces:   "/*! greet license */" + face,
			link:    `<script type="module" src="./src/main.[0-9a-f]{8}.js"></script><link rel="stylesheet" href="./FACES"></body>`,
		},
		"imported by a module": {
			page:    `<html><head><!-- importmap --></head><body><h1>x</h1><script type="module" src="/src/main.tsx"></script></body></html>`,
			main:    `import "./style.css"; console.log(1);`,
			display: "swap",
			linked:  "/*! greet license */p{color:red}\n",
			faces:   "/*! greet license */" + face,
			link:    `<link rel="stylesheet" href="\./src/style\.[0-9a-f]{8}\.css">.*<link rel="stylesheet" href="./FACES"></body>`,
		},
		"a page without a body tag": {
			page:    `<link rel="stylesheet" href="/src/style.css"><!-- importmap -->Loading<script type="module" src="/src/main.tsx"></script>`,
			main:    `console.log(1);`,
			display: "swap",
			linked:  "/*! greet license */p{color:red}\n",
			faces:   "/*! greet license */" + face,
			link:    `</script><link rel="stylesheet" href="./FACES">$`,
		},
		"a face that blocks": {
			page:    `<html><head><link rel="stylesheet" href="/src/style.css"><!-- importmap --></head><body><p>x</p><script type="module" src="/src/main.tsx"></script></body></html>`,
			main:    `console.log(1);`,
			display: "block",
			linked:  "/*! greet license */@font-face{font-family:g;src:url(../udone/npm/DIR/greet/1.0.0/font.woff2);font-display:block}p{color:red}\n",
			link:    `<script type="module" src="./src/main.[0-9a-f]{8}.js"></script></body>`,
		},
		"a page its scripts draw": {
			page:    `<html><head><link rel="stylesheet" href="/src/style.css"><!-- importmap --></head><body><div id="root"></div><script type="module" src="/src/main.tsx"></script></body></html>`,
			main:    `console.log(1);`,
			display: "swap",
			linked:  "/*! greet license */" + face + "p{color:red}\n",
			link:    `<div id="root"></div><script type="module" src="./src/main.[0-9a-f]{8}.js"></script></body>`,
		},
		"linked under a media condition": {
			page:    `<html><head><link rel="stylesheet" href="/src/style.css" media="print"><!-- importmap --></head><body><p>x</p><script type="module" src="/src/main.tsx"></script></body></html>`,
			main:    `console.log(1);`,
			display: "swap",
			linked:  "/*! greet license */" + face + "p{color:red}\n",
			link:    `<script type="module" src="./src/main.[0-9a-f]{8}.js"></script></body>`,
		},
		"an end tag in a comment": {
			page:    `<html><head><link rel="stylesheet" href="/src/style.css"><!-- importmap --></head><body><p>x</p><script type="module" src="/src/main.tsx"></script></body><!-- </body> --></html>`,
			main:    `console.log(1);`,
			display: "swap",
			linked:  "/*! greet license */p{color:red}\n",
			faces:   "/*! greet license */" + face,
			link:    `<script type="module" src="./src/main.[0-9a-f]{8}.js"></script><link rel="stylesheet" href="./FACES"></body><!-- </body> -->`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			made := &importmap.Record{
				Lock: importmap.LockID([]byte(testLock)),
				Production: importmap.Map{
					Imports:   map[string]string{"greet/style.css": "greet@1.0.0/style.css"},
					Integrity: map[string]string{"greet@1.0.0/style.css": "", "greet@1.0.0/font.woff2": ""},
					Styles:    []string{"greet/style.css"},
				},
			}
			app := apptest.App(t, map[string]string{
				"index.html":    tt.page,
				"src/main.tsx":  tt.main,
				"src/style.css": `@import "greet/style.css"; p { color: red }`,
			})
			_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
			require.NoError(t, err)
			tree := packageTree(t, app, map[string]string{
				"greet@1.0.0/style.css":  "/*! greet license */\n@font-face { font-family: g; src: url(./font.woff2); font-display: " + tt.display + " }",
				"greet@1.0.0/font.woff2": "font",
			})
			out := filepath.Join(app, "dist")

			_, err = Build(ctx, wasmtest.Helper(t).Production(), nil, app, out, tree, "", made.Lock, made.Plugins)

			require.NoError(t, err)
			dirs, err := filepath.Glob(filepath.Join(out, "udone", "npm", "????????"))
			require.NoError(t, err)
			require.Len(t, dirs, 1)
			dir := func(s string) string { return strings.ReplaceAll(s, "DIR", filepath.Base(dirs[0])) }
			_, linked := readHashed(t, out, "src/style.css")
			assert.Equal(t, dir(tt.linked), linked)
			whole, err := os.ReadFile(filepath.Join(out, "src", "style.css"))
			require.NoError(t, err)
			assert.Equal(t, dir("/*! greet license */@font-face{font-family:g;src:url(../udone/npm/DIR/greet/1.0.0/font.woff2);font-display:"+tt.display+"}p{color:red}\n"), string(whole))
			page, err := os.ReadFile(filepath.Join(out, "index.html"))
			require.NoError(t, err)
			faceSheets, err := filepath.Glob(filepath.Join(out, "src", "style.fonts.*.css"))
			require.NoError(t, err)
			if tt.faces == "" {
				assert.Empty(t, faceSheets)
				assert.Regexp(t, dir(tt.link)+"</html>$", string(page))
				assert.NotContains(t, string(page), `rel="preload"`)
				return
			}
			require.Len(t, faceSheets, 1)
			name, faces := readHashed(t, out, "src/style.fonts.css")
			assert.Equal(t, dir(tt.faces), faces)
			assert.Regexp(t, strings.ReplaceAll(tt.link, "FACES", regexp.QuoteMeta(name)), string(page))
			assert.Regexp(t, `<link rel="preload" as="style" href="\./`+regexp.QuoteMeta(name)+`">.*<script type="module" src="\./src/main\.`, string(page), "preloaded in the head, before the page's scripts")
		})
	}
}
