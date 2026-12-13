package testrun

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/testapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// serveTests serves the app made of files as udone test's server, with its
// test files tests, and returns its URL and the pages it reports to.
func serveTests(t *testing.T, ctx context.Context, files map[string]string, tests []string) (string, map[string]*page) {
	t.Helper()
	files["index.html"] = `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`
	app := apptest.App(t, files)
	pages := map[string]*page{}
	for _, f := range tests {
		pages[f] = &page{ended: make(chan struct{})}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(ctx)
	cache := t.TempDir()
	ready := make(chan struct{})
	served := make(chan error, 1)
	client := npmtest.Client(t, "")
	go func() {
		served <- dev.Serve(ctx, ln, dev.Options{
			Compiler: jsx.Compiler{}, Fetcher: client, AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
			LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
			Tests: &dev.Tests{Files: tests, Report: func(file string, e testapi.Event) { pages[file].add(e) }, Ready: func() { close(ready) }},
		})
	}()
	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-served)
	})
	select {
	case <-ready:
	case err := <-served:
		require.NoError(t, err)
	}
	return "http://" + ln.Addr().String(), pages
}

// runEngine runs file in a new engine of the server at origin, and returns
// what the harness said.
func runEngine(t *testing.T, ctx context.Context, origin, file, pattern string) ([]testapi.Event, error) {
	t.Helper()
	e, err := newEngine(ctx, origin)
	require.NoError(t, err)
	var mu sync.Mutex
	var events []testapi.Event
	err = e.run(ctx, file, pattern, func(ev testapi.Event) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, ev)
	})
	return events, err
}

// outcomes are how each test ended, by name: pass, fail, ignore or browser.
func outcomes(events []testapi.Event) map[string]string {
	got := map[string]string{}
	for _, e := range events {
		switch e.Type {
		case "pass", "fail", "ignore", "browser":
			got[e.Name] = e.Type
		}
	}
	return got
}

func errorOf(events []testapi.Event, name string) string {
	for _, e := range events {
		if e.Name == name && e.Error != nil {
			return e.Error.Message
		}
	}
	return ""
}

func TestEngine_Run(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	origin, _ := serveTests(t, ctx, map[string]string{
		"src/main.ts":          `export const add = (a: number, b: number): number => a + b;`,
		"src/cases.json":       `{"sum": 3}`,
		"src/later.ts":         `export const later = (ms: number) => new Promise<number>((r) => { const t = Date.now(); setTimeout(() => r(Date.now() - t), ms); });`,
		"src/disposable.ts":    `export class Held { closed = false; [Symbol.dispose]() { this.closed = true; } }`,
		"src/uses_document.ts": `export const title = document.title;`,
		"src/a_test.ts": `import { test } from "udone:test";
import { add } from "./main.ts";
import { later } from "./later.ts";
import { Held } from "./disposable.ts";
import cases from "./cases.json" with { type: "json" };
test("adds", () => { if (add(1, 2) !== cases.sum) throw new Error("no"); });
test("fails", () => { throw new Error("on purpose"); });
test({ name: "ignored", ignore: true, fn: () => { throw new Error("ran"); } });
test("waits for real time", async () => {
	const waited = await later(30);
	if (waited < 25) throw new Error("waited " + waited + " ms");
});
test("runs jobs before timers, and intervals until cleared", async () => {
	const order: string[] = [];
	setTimeout(() => order.push("timer"), 0);
	queueMicrotask(() => order.push("microtask"));
	Promise.resolve().then(() => order.push("job"));
	let ticks = 0;
	await new Promise<void>((done) => { const id = setInterval(() => { if (++ticks === 3) { clearInterval(id); done(); } }, 1); });
	if (order.join() !== "microtask,job,timer") throw new Error(order.join());
});
test("an error a timer throws fails the test", async () => {
	setTimeout(() => { throw new Error("from a timer"); }, 0);
	await new Promise((r) => setTimeout(r, 10));
});
test("has URL, Intl, TextEncoder and using", () => {
	const u = new URL("../b?x=1#h", "https://Example.com:443/a/c");
	u.searchParams.append("y", "two words");
	if (u.href !== "https://example.com/b?x=1&y=two+words#h") throw new Error(u.href);
	const day = new Intl.DateTimeFormat("en-US", { timeZone: "UTC", month: "long" }).format(new Date(0));
	if (day !== "January") throw new Error(day);
	if (new TextDecoder().decode(new TextEncoder().encode("é")) !== "é") throw new Error("utf-8");
	let held: Held;
	{
		using h = new Held();
		held = h;
	}
	if (!held.closed) throw new Error("not disposed");
});
test("knows its URL", () => {
	const logo = new URL("./logo.svg", import.meta.url).href;
	if (!logo.endsWith("/src/logo.svg") || !logo.startsWith("http://127.0.0.1:")) throw new Error(logo);
});
test("needs the DOM", () => { document.createElement("p"); });
test({ name: "asks for the browser", browser: true, fn: () => { throw new Error("ran in the engine"); } });
`,
		"src/top_test.ts": `import { test } from "udone:test";
import { title } from "./uses_document.ts";
test("never runs", () => { title; });
`,
	}, []string{"src/a_test.ts", "src/top_test.ts"})

	events, err := runEngine(t, ctx, origin, "src/a_test.ts", "")

	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"adds": "pass", "fails": "fail", "ignored": "ignore", "waits for real time": "pass",
		"runs jobs before timers, and intervals until cleared": "pass", "an error a timer throws fails the test": "fail",
		"has URL, Intl, TextEncoder and using": "pass", "knows its URL": "pass", "needs the DOM": "fail", "asks for the browser": "browser",
	}, outcomes(events))
	assert.Equal(t, "Error: on purpose", errorOf(events, "fails"))
	assert.Equal(t, "Error: from a timer", errorOf(events, "an error a timer throws fails the test"))
	assert.Equal(t, "ReferenceError: 'document' is not defined", errorOf(events, "needs the DOM"))
	assert.Equal(t, "done", events[len(events)-1].Type)

	top, err := runEngine(t, ctx, origin, "src/top_test.ts", "")

	require.NoError(t, err)
	require.Len(t, top, 2)
	assert.Equal(t, "load", top[0].Type)
	assert.Equal(t, "ReferenceError: 'document' is not defined", top[0].Error.Message)
	assert.Contains(t, top[0].Error.Stack, origin+"/src/uses_document.ts:1:")
}

func TestEngine_Run_Pattern(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	origin, _ := serveTests(t, ctx, map[string]string{
		"src/main.ts":   `export {};`,
		"src/a_test.ts": `import { test } from "udone:test"; test("one", () => {}); test("two", () => {});`,
	}, []string{"src/a_test.ts"})

	events, err := runEngine(t, ctx, origin, "src/a_test.ts", "^tw")

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"two": "pass"}, outcomes(events))
}

func TestEngine_Run_Timeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	origin, _ := serveTests(t, ctx, map[string]string{
		"src/main.ts":       `export {};`,
		"src/loop_test.ts":  `import { test } from "udone:test"; test("spins", () => { for (;;) {} });`,
		"src/never_test.ts": `import { test } from "udone:test"; test("waits", () => new Promise(() => {}));`,
	}, []string{"src/loop_test.ts", "src/never_test.ts"})
	short, stop := context.WithTimeout(ctx, 300*time.Millisecond)
	defer stop()

	_, err := runEngine(t, short, origin, "src/loop_test.ts", "")

	assert.ErrorIs(t, err, context.DeadlineExceeded, "an endless loop is interrupted")

	_, err = runEngine(t, ctx, origin, "src/never_test.ts", "")

	assert.ErrorContains(t, err, "nothing is left to settle")
}

func TestRunner_File(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	origin, pages := serveTests(t, ctx, map[string]string{
		"src/main.ts": `export {};`,
		"src/a_test.ts": `import { test } from "udone:test";
test("in the engine", () => {});
test("reaches for Web Audio", () => { new AudioContext(); });
test({ name: "in the browser", browser: true, fn: () => {} });
`,
	}, []string{"src/a_test.ts"})
	eng, err := newEngine(ctx, origin)
	require.NoError(t, err)
	r := runner{
		o: Options{Timeout: time.Minute}, origin: origin, eng: eng,
		browsers: &lazyBrowser{ctx: ctx, noBrowser: errors.New("no Chrome, Edge or Chromium found")},
		engines:  make(chan struct{}, 1), slots: make(chan struct{}, 1),
	}

	got := r.file(ctx, "src/a_test.ts", pages["src/a_test.ts"])

	text, passed := report(got, origin, true)
	assert.False(t, passed)
	assert.Contains(t, text, "=== RUN   in the engine [engine]\n--- PASS: in the engine")
	assert.Contains(t, text, "--- FAIL: reaches for Web Audio (0.00s)\n    AudioContext is not defined in udone's engine: mark this test browser: true\n")
	assert.Contains(t, text, "--- SKIP: in the browser (0.00s)\n    it asks for the browser, and there is none: no Chrome, Edge or Chromium found\n")
}

func TestEngine_Resolve(t *testing.T) {
	e := &engine{origin: "http://127.0.0.1:5000", imports: map[string]string{
		"udone:test":                "/@udone/test.js",
		"solid-js":                  "/@udone/npm/solid-js@1.0.0/dist/solid.js",
		"solid-js/":                 "/@udone/npm/solid-js@1.0.0/",
		"/@udone/npm/old@1.0.0/a":   "/@udone/npm/old@1.0.0/a.js",
		"https://cdn.test/npm/x.js": "https://cdn.test/npm/x@2.0.0/x.js",
	}}
	tests := map[string]struct {
		base, specifier, want, err string
	}{
		"relative":                {base: "http://127.0.0.1:5000/src/a/b.ts", specifier: "../c.ts", want: "http://127.0.0.1:5000/src/c.ts"},
		"absolute path":           {base: "http://127.0.0.1:5000/src/a.ts", specifier: "/src/c.ts", want: "http://127.0.0.1:5000/src/c.ts"},
		"from the main module":    {base: "<eval>", specifier: "/src/a_test.ts", want: "http://127.0.0.1:5000/src/a_test.ts"},
		"bare":                    {base: "http://127.0.0.1:5000/src/a.ts", specifier: "solid-js", want: "http://127.0.0.1:5000/@udone/npm/solid-js@1.0.0/dist/solid.js"},
		"below a prefix":          {base: "http://127.0.0.1:5000/src/a.ts", specifier: "solid-js/web/dist/web.js", want: "http://127.0.0.1:5000/@udone/npm/solid-js@1.0.0/web/dist/web.js"},
		"the API":                 {base: "<eval>", specifier: "udone:test", want: "http://127.0.0.1:5000/@udone/test.js"},
		"a URL the map redirects": {base: "http://127.0.0.1:5000/@udone/npm/old@1.0.0/b.js", specifier: "./a", want: "http://127.0.0.1:5000/@udone/npm/old@1.0.0/a.js"},
		"a package the map lacks": {base: "http://127.0.0.1:5000/src/a.ts", specifier: "react", err: `import "react": the import map has no such package`},
		"a full URL of the map":   {base: "<eval>", specifier: "https://cdn.test/npm/x.js", want: "https://cdn.test/npm/x@2.0.0/x.js"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := e.resolve(tt.base, tt.specifier)

			if tt.err != "" {
				assert.EqualError(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseURL(t *testing.T) {
	tests := map[string]struct {
		input, base, want string
	}{
		"normalized":       {input: "HTTPS://Example.COM:443/a?b=1#c", want: `{"href":"https://example.com/a?b=1#c","protocol":"https:","username":"","password":"","host":"example.com","hostname":"example.com","port":"","pathname":"/a","search":"?b=1","hash":"#c","origin":"https://example.com"}`},
		"empty path":       {input: "http://h:8080", want: `{"href":"http://h:8080/","protocol":"http:","username":"","password":"","host":"h:8080","hostname":"h","port":"8080","pathname":"/","search":"","hash":"","origin":"http://h:8080"}`},
		"against a base":   {input: "../x", base: "ws://h/a/b/c", want: `{"href":"ws://h/a/x","protocol":"ws:","username":"","password":"","host":"h","hostname":"h","port":"","pathname":"/a/x","search":"","hash":"","origin":"ws://h"}`},
		"opaque":           {input: "mailto:a@b.c", want: `{"href":"mailto:a@b.c","protocol":"mailto:","username":"","password":"","host":"","hostname":"","port":"","pathname":"a@b.c","search":"","hash":"","origin":"null"}`},
		"with credentials": {input: "https://u:p@h/", want: `{"href":"https://u:p@h/","protocol":"https:","username":"u","password":"p","host":"h","hostname":"h","port":"","pathname":"/","search":"","hash":"","origin":"https://h"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parseURL(tt.input, tt.base)

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, got)
		})
	}
	for _, invalid := range []string{"/relative", "http://", "x"} {
		_, err := parseURL(invalid, "")
		assert.ErrorIs(t, err, errInvalidURL, invalid)
	}
}

func TestBrowserHint(t *testing.T) {
	tests := map[string]struct {
		e    testapi.Event
		want string // the message after
	}{
		"a test that reaches the DOM": {
			e:    testapi.Event{Type: "fail", Error: &testapi.Error{Message: "ReferenceError: 'document' is not defined"}},
			want: "document is not defined in udone's engine: mark this test browser: true\nReferenceError: 'document' is not defined",
		},
		"uncaught, outside a test": {
			e:    testapi.Event{Type: "uncaught", Error: &testapi.Error{Message: "ReferenceError: 'AudioContext' is not defined"}},
			want: "AudioContext is not defined in udone's engine: mark this test browser: true\nReferenceError: 'AudioContext' is not defined",
		},
		"a module that uses one as it is imported": {
			e: testapi.Event{Type: "load", Error: &testapi.Error{
				Message: "ReferenceError: 'navigator' is not defined",
				Stack:   "    at <anonymous> (" + testOrigin + "/src/audio/output.ts:3:9)\n    at <anonymous> (" + testOrigin + "/@udone/test.js:9:1)",
			}},
			want: "navigator is not defined in udone's engine, and src/audio/output.ts:3 uses it as it is imported: " +
				"move that into a function the tests call, or run the tests in the browser with -all-browser\nReferenceError: 'navigator' is not defined",
		},
		"a name that is not the browser's": {
			e:    testapi.Event{Type: "fail", Error: &testapi.Error{Message: "ReferenceError: 'colour' is not defined"}},
			want: "ReferenceError: 'colour' is not defined",
		},
		"another error": {
			e:    testapi.Event{Type: "fail", Error: &testapi.Error{Message: "TypeError: document is not a function"}},
			want: "TypeError: document is not a function",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			original := tt.e.Error.Message

			got := browserHint(tt.e, testOrigin)

			assert.Equal(t, tt.want, got.Error.Message)
			assert.Equal(t, original, tt.e.Error.Message, "the event given is left alone")
		})
	}
}

func TestBrowserGlobal(t *testing.T) {
	for _, name := range []string{"document", "window", "navigator", "AudioContext", "localStorage", "fetch", "WebTransport", "Intl"} {
		assert.True(t, browserGlobal()[name], name)
	}
	for _, name := range []string{"Promise", "Array", "Map", "JSON"} {
		assert.False(t, browserGlobal()[name], name)
	}
	assert.Greater(t, len(browserGlobal()), 500, "every global of lib.dom.d.ts")
}
