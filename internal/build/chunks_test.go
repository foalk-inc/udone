package build

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testMeta is the metafile of an app whose module graph is graph: each
// module, by its name below src without .ts, imports the modules listed, in
// order, by name, or by import() for a name after "import:", or the package
// named after "package:".
func testMeta(tb testing.TB, graph map[string]string) *metaInputs {
	tb.Helper()
	inputs := map[string]any{}
	for name, imports := range graph {
		var listed []map[string]any
		for _, imp := range strings.Fields(imports) {
			if pkg, ok := strings.CutPrefix(imp, "package:"); ok {
				listed = append(listed, map[string]any{"path": pkg, "kind": "import-statement", "external": true})
				continue
			}
			kind := "import-statement"
			if target, ok := strings.CutPrefix(imp, "import:"); ok {
				kind, imp = "dynamic-import", target
			}
			listed = append(listed, map[string]any{"path": testKey(imp), "kind": kind})
		}
		inputs[testKey(name)] = map[string]any{"imports": listed}
	}
	data, err := json.Marshal(map[string]any{"inputs": inputs})
	require.NoError(tb, err)
	var meta metaInputs
	require.NoError(tb, json.Unmarshal(data, &meta))
	return &meta
}

// testKey is the input of the module name in testMeta's metafile.
func testKey(name string) string {
	return "src/" + name + ".ts"
}

// testName is the name, in testMeta's graph, of the input key.
func testName(key string) string {
	return strings.TrimSuffix(strings.TrimPrefix(key, "src/"), ".ts")
}

// runPlanned is the order in which the chunks of p run the app's modules when
// the page loads, then the modules history names start, by import(), in turn:
// each chunk runs the chunks it imports first, then its modules. It fails tb
// where a chunk imports, for bindings, one that has not run, which would run
// it out of turn.
func runPlanned(tb testing.TB, meta *metaInputs, p *splitPlan, entry string, history []string) []string {
	tb.Helper()
	order := meta.order(entry, nil)
	finished := map[int]bool{}
	for k := range p.pageChunks {
		finished[k] = true
	}
	started := map[int]bool{}
	var run func(k int)
	run = func(k int) {
		if started[k] {
			return
		}
		started[k] = true
		for _, before := range p.chunks[k].before {
			run(before)
		}
		if c := p.chunks[k].reexport; c >= 0 {
			assert.True(tb, finished[c], "%s re-exports from %s, which has not run", p.chunks[k].stem, p.chunks[c].stem)
		}
		for _, key := range p.chunks[k].modules {
			for _, dep := range meta.imports(key, "import-statement") {
				if c := p.chunkOf[dep]; c != k {
					assert.True(tb, finished[c], "%s imports %s from %s, which has not run", key, dep, p.chunks[c].stem)
				}
			}
		}
		order = append(order, p.chunks[k].modules...)
		finished[k] = true
	}
	for _, name := range history {
		run(p.started[testKey(name)])
	}
	return order
}

// runUnbundled is the order in which the browser runs the app's modules,
// unbundled, when the page loads, then the modules history names start, by
// import(), in turn.
func runUnbundled(meta *metaInputs, entry string, history []string) []string {
	order := meta.order(entry, nil)
	for _, name := range history {
		ran := map[string]bool{}
		for _, key := range order {
			ran[key] = true
		}
		order = append(order, meta.order(testKey(name), ran)...)
	}
	return order
}

// histories are the orders in which an app may start names, each once or
// not at all.
func histories(names []string) [][]string {
	found := [][]string{nil}
	for i, name := range names {
		rest := slices.Delete(slices.Clone(names), i, i+1)
		for _, more := range histories(rest) {
			found = append(found, append([]string{name}, more...))
		}
	}
	return found
}

// assertKeepsOrder asserts that, under every history, the chunks of the plan
// for graph run each module once, after those it imports, every module the
// browser runs unbundled, and the modules not in quiet in the order it runs
// them. They may run quiet modules the browser does not run yet.
func assertKeepsOrder(t *testing.T, meta *metaInputs, p *splitPlan, quiet map[string]bool) {
	t.Helper()
	var starts []string
	for key := range p.started {
		starts = append(starts, testName(key))
	}
	slices.Sort(starts)
	loud := func(order []string) []string {
		return slices.DeleteFunc(slices.Clone(order), func(key string) bool { return quiet[key] })
	}
	for _, history := range histories(starts) {
		planned := runPlanned(t, meta, p, testKey("main"), history)
		unbundled := runUnbundled(meta, testKey("main"), history)
		assert.Subset(t, planned, unbundled, "history %v", history)
		assert.Len(t, slices.Compact(slices.Sorted(slices.Values(planned))), len(planned), "history %v: a module runs twice", history)
		for _, key := range planned {
			assert.True(t, quiet[key] || slices.Contains(unbundled, key), "history %v: %s runs, which is not quiet", history, key)
		}
		assert.Equal(t, loud(unbundled), loud(planned), "history %v", history)
		for i, key := range planned {
			for _, dep := range meta.imports(key, "import-statement") {
				assert.Contains(t, planned[:i], dep, "history %v: %s runs before %s, which it imports", history, key, dep)
			}
		}
	}
}

// lazyNames is the modules of each chunk of p but the page's, by name.
func lazyNames(p *splitPlan) [][]string {
	var names [][]string
	for k, c := range p.chunks {
		if p.page(k) || c.reexport >= 0 {
			continue
		}
		var chunk []string
		for _, key := range c.modules {
			chunk = append(chunk, testName(key))
		}
		names = append(names, chunk)
	}
	return names
}

func TestPlan_Quiet(t *testing.T) {
	tests := map[string]struct {
		graph    map[string]string
		quiet    []string
		expected [][]string
	}{
		"a quiet module another route shares runs between a route's own": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "a1 q a2", "a1": "", "q": "", "a2": "",
				"B": "q",
			},
			quiet:    []string{"q"},
			expected: [][]string{{"B"}, {"a1", "a2", "A"}, {"q"}},
		},
		"a module that runs code there cuts the route": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "a1 q a2", "a1": "", "q": "", "a2": "",
				"B": "q",
			},
			expected: [][]string{{"B"}, {"a1"}, {"a2", "A"}, {"q"}},
		},
		"routes run shared modules in other orders, one quiet": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "x y", "B": "y x", "x": "", "y": "",
			},
			quiet:    []string{"x"},
			expected: [][]string{{"A"}, {"B"}, {"x", "y"}},
		},
		"routes run shared modules in other orders": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "x y", "B": "y x", "x": "", "y": "",
			},
			expected: [][]string{{"A"}, {"B"}, {"x"}, {"y"}},
		},
		"a quiet module imports another": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "a1 q a2", "a1": "", "q": "s", "s": "", "a2": "",
				"B": "q",
			},
			quiet:    []string{"q", "s"},
			expected: [][]string{{"B"}, {"a1", "a2", "A"}, {"s", "q"}},
		},
		"a module shared with a route that runs code cuts the route, quiet modules go with either side": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "a1 q1 s q2 a2", "a1": "", "q1": "", "s": "", "q2": "", "a2": "",
				"B": "s",
			},
			quiet:    []string{"q1", "q2"},
			expected: [][]string{{"B"}, {"a1", "q1", "q2"}, {"a2", "A"}, {"s"}},
		},
		"a route another imports too runs between that one's modules": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "a1 q a2", "a1": "", "q": "", "a2": "",
				"B": "b1 A q b2", "b1": "", "b2": "",
			},
			quiet:    []string{"q"},
			expected: [][]string{{"a1", "q", "a2", "A"}, {"b1"}, {"b2", "B"}},
		},
		"a route imports a route it starts": {
			graph: map[string]string{
				"main": "import:A",
				"A":    "a1 q a2 import:B", "a1": "", "q": "", "a2": "",
				"B": "q b1", "b1": "",
			},
			quiet:    []string{"q"},
			expected: [][]string{{"a1", "a2", "A"}, {"b1", "B"}, {"q"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			meta := testMeta(t, tt.graph)
			quiet := map[string]bool{}
			for _, name := range tt.quiet {
				quiet[testKey(name)] = true
			}

			p, ok := plan(meta, testKey("main"), nil, quiet, nil)

			require.True(t, ok)
			assert.Equal(t, tt.expected, lazyNames(p))
			assertKeepsOrder(t, meta, p, quiet)
		})
	}
}

func TestPlan_Across(t *testing.T) {
	// q2 is used by A, B and C, q1 by A and B only, so C would run q1 too.
	shared := map[string]string{
		"main": "import:A import:B import:C",
		"A":    "q1 q2", "B": "q1 q2", "C": "q2", "q1": "", "q2": "",
	}
	tests := map[string]struct {
		graph    map[string]string
		quiet    []string
		sizes    map[string]int
		expected [][]string
	}{
		"small quiet chunks that routes run together merge": {
			graph:    shared,
			quiet:    []string{"q1", "q2"},
			sizes:    map[string]int{"q1": wasteBound, "q2": 10 * wasteBound},
			expected: [][]string{{"A"}, {"B"}, {"C"}, {"q1", "q2"}},
		},
		"a route would run more than wasteBound it does not use": {
			graph:    shared,
			quiet:    []string{"q1", "q2"},
			sizes:    map[string]int{"q1": wasteBound + 1},
			expected: [][]string{{"A"}, {"B"}, {"C"}, {"q1"}, {"q2"}},
		},
		"a module that runs code runs only for its own users": {
			graph:    shared,
			quiet:    []string{"q2"},
			expected: [][]string{{"A"}, {"B"}, {"C"}, {"q1"}, {"q2"}},
		},
		"a quiet module joins one that runs code, of more users": {
			graph:    shared,
			quiet:    []string{"q1"},
			expected: [][]string{{"A"}, {"B"}, {"C"}, {"q1", "q2"}},
		},
		"a quiet module whose import runs code stays with its users": {
			graph: map[string]string{
				"main": "import:A import:B import:C",
				"A":    "q1 q2 d", "B": "q1 q2 d", "C": "q2", "q1": "d", "q2": "", "d": "",
			},
			quiet:    []string{"q1", "q2"},
			expected: [][]string{{"A"}, {"B"}, {"C"}, {"d", "q1"}, {"q2"}},
		},
		"a quiet module imports a package the other route does not load": {
			graph: map[string]string{
				"main": "import:A import:B import:C",
				"A":    "q1 q2", "B": "q1 q2", "C": "q2", "q1": "package:chart", "q2": "",
			},
			quiet:    []string{"q1", "q2"},
			expected: [][]string{{"A"}, {"B"}, {"C"}, {"q1"}, {"q2"}},
		},
		"a quiet module imports a package the page loads": {
			graph: map[string]string{
				"main": "package:chart import:A import:B import:C",
				"A":    "q1 q2", "B": "q1 q2", "C": "q2", "q1": "package:chart", "q2": "",
			},
			quiet:    []string{"q1", "q2"},
			expected: [][]string{{"A"}, {"B"}, {"C"}, {"q1", "q2"}},
		},
		"a chunk with a module an import() starts stays as it is": {
			graph: map[string]string{
				"main": "import:A import:B",
				"A":    "q", "B": "q", "q": "",
			},
			quiet:    []string{"A", "B", "q"},
			expected: [][]string{{"A"}, {"B"}, {"q"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			meta := testMeta(t, tt.graph)
			quiet := map[string]bool{}
			for _, name := range tt.quiet {
				quiet[testKey(name)] = true
			}
			sizes := map[string]int{}
			for name, size := range tt.sizes {
				sizes[testKey(name)] = size
			}

			p, ok := plan(meta, testKey("main"), nil, quiet, sizes)

			require.True(t, ok)
			assert.Equal(t, tt.expected, lazyNames(p))
			assertKeepsOrder(t, meta, p, quiet)
		})
	}
}

// Plans for many module graphs keep the order, whichever modules are quiet.
func TestPlan_KeepsOrder(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for i := range 300 {
		graph := map[string]string{"main": "import:R0 import:R1"}
		quiet := map[string]bool{}
		// Modules m0..m9 import only modules after them, so there is no
		// circle; routes import some of them, the last one by import().
		for m := 9; m >= 0; m-- {
			var imports []string
			for n := m + 1; n < 10; n++ {
				if random.IntN(4) == 0 {
					imports = append(imports, fmt.Sprintf("m%d", n))
				}
			}
			random.Shuffle(len(imports), func(a, b int) { imports[a], imports[b] = imports[b], imports[a] })
			graph[fmt.Sprintf("m%d", m)] = strings.Join(imports, " ")
			if random.IntN(2) == 0 {
				quiet[testKey(fmt.Sprintf("m%d", m))] = true
			}
		}
		for r, route := range []string{"R0", "R1", "R2"} {
			var imports []string
			for m := range 10 {
				if random.IntN(3) == 0 {
					imports = append(imports, fmt.Sprintf("m%d", m))
				}
			}
			random.Shuffle(len(imports), func(a, b int) { imports[a], imports[b] = imports[b], imports[a] })
			if r == 1 {
				imports = append(imports, "import:R2")
			}
			graph[route] = strings.Join(imports, " ")
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			meta := testMeta(t, graph)

			p, ok := plan(meta, testKey("main"), nil, quiet, nil)

			require.True(t, ok, "graph %v", graph)
			assertKeepsOrder(t, meta, p, quiet)
		})
	}
}

// Quiet modules a route shares with another, which Solid's compiler makes,
// do not cut the route; one that delegates an event the page has not does.
func TestBuild_Split_Quiet(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html": `<!-- importmap --><script type="module" src="/src/main.tsx"></script>`,
		"src/main.tsx": `console.log("run:main", () => [Menu, routes]); export const Menu = () => <button onClick={() => {}}>menu</button>;
export const routes = { a: () => import("./routes/A.tsx"), b: () => import("./routes/B.tsx") };`,
		// Between A's own modules, the shared Card only makes a template, Tap
		// delegates click, as the page does, and Field delegates input.
		"src/routes/A.tsx": `import "./a-first.ts"; import { Card } from "./Card.tsx"; import "./a-mid.ts"; import { Tap } from "./Tap.tsx"; import "./a-late.ts"; import { Field } from "./Field.tsx"; import "./a-last.ts";
console.log("run:A"); export const Page = () => <div><Card /><Tap /><Field /></div>;`,
		"src/routes/a-first.ts": `console.log("run:a-first");`,
		"src/routes/a-mid.ts":   `console.log("run:a-mid");`,
		"src/routes/a-late.ts":  `console.log("run:a-late");`,
		"src/routes/a-last.ts":  `console.log("run:a-last");`,
		"src/routes/Card.tsx":   `export const Card = () => <p class="card">card</p>;`,
		"src/routes/Tap.tsx":    `export const Tap = () => <button onClick={() => {}}>tap</button>;`,
		"src/routes/Field.tsx":  `export const Field = () => <input onInput={() => {}} />;`,
		"src/routes/B.tsx": `import { Card } from "./Card.tsx"; import { Field } from "./Field.tsx"; import "./b-own.ts"; import { Tap } from "./Tap.tsx";
console.log("run:B"); export const Page = () => <div><Card /><Tap /><Field /></div>;`,
		"src/routes/b-own.ts": `console.log("run:b-own");`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	var chunks []string
	for specifier := range maps.Keys(importMap(t, out)) {
		if name, ok := strings.CutPrefix(specifier, chunkSpecifier); ok {
			chunks = append(chunks, name)
		}
	}
	slices.Sort(chunks)
	// Cut where Field runs: A's own modules are two chunks, not four, and
	// what it shares with B is one, not three.
	assert.Equal(t, []string{"src/main.js", "src/routes/A.js", "src/routes/B.js", "src/routes/Field.js", "src/routes/a-late.js"}, chunks)
	script, _ := readHashed(t, out, "src/main.js")
	a, b := started(t, out, script, "routes/A.tsx"), started(t, out, script, "routes/B.tsx")
	tests := map[string]struct {
		files    []string
		expected []string
	}{
		"then A":         {files: []string{script, a}, expected: []string{"pkg--solidjs-web", "main", "a-first", "a-mid", "a-late", "a-last", "A"}},
		"then B":         {files: []string{script, b}, expected: []string{"pkg--solidjs-web", "main", "b-own", "B"}},
		"then B, then A": {files: []string{script, b, a}, expected: []string{"pkg--solidjs-web", "main", "b-own", "B", "a-first", "a-mid", "a-late", "a-last", "A"}},
		"then A, then B": {files: []string{script, a, b}, expected: []string{"pkg--solidjs-web", "main", "a-first", "a-mid", "a-late", "a-last", "A", "b-own", "B"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.expected, runOrder(t, out, tt.files...))
		})
	}
}

// A module whose only effect is to import a package the page has not run is
// not quiet: it runs the package, which must run where it would unbundled,
// not with the chunk a quiet module would join.
func TestBuild_Split_QuietPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":  `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts": `console.log("run:main", () => import("./A.ts"), () => import("./B.ts"));`,
		"src/A.ts":    `import "./c.ts"; import "./n.ts"; import { q } from "./q.ts"; console.log("run:A", q);`,
		"src/B.ts":    `import "./c.ts"; import { q } from "./q.ts"; console.log("run:B", q);`,
		"src/c.ts":    `console.log("run:c");`,
		"src/n.ts":    `console.log("run:n");`,
		"src/q.ts":    `import { hello } from "greet"; export const q = () => hello;`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), nil, app, out, importmap.LockID([]byte(testLock)), nil))

	script, _ := readHashed(t, out, "src/main.js")
	a, b := started(t, out, script, "A.ts"), started(t, out, script, "B.ts")
	assert.Equal(t, []string{"main", "c", "n", "pkg-greet", "A"}, runOrder(t, out, script, a))
	assert.Equal(t, []string{"main", "c", "pkg-greet", "B", "n", "A"}, runOrder(t, out, script, b, a))
}
