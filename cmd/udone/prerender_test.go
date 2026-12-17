package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/browser"
	"github.com/foalk-inc/udone/internal/browser/browsertest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// twoPages is the React counter of examples/react with a second page, which
// a link of the first leads to, as a router would show it.
const twoPages = `import { StrictMode, useState } from "react";
import { createRoot } from "react-dom/client";

function Home() {
  const [count, setCount] = useState(0);
  return (
    <main>
      <h1>The home page</h1>
      <button type="button" onClick={() => setCount((c) => c + 1)}>count: {count}</button>
      <a href="/about">About</a>
    </main>
  );
}

function About() {
  document.title = "About us";
  return <main><h1>The about page</h1><a href="/">Home</a></main>;
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>{location.pathname.startsWith("/about") ? <About /> : <Home />}</StrictMode>,
);
`

// watchFrames notes, at each frame, whether #root is empty, and the errors
// and console errors of the page.
const watchFrames = `(() => {
  const w = { frames: 0, empty: 0, errors: [] };
  window.__watch = w;
  addEventListener("error", (e) => w.errors.push(String(e.message)));
  const error = console.error;
  console.error = (...args) => { w.errors.push(args.join(" ")); error(...args); };
  const frame = () => {
    const root = document.getElementById("root");
    if (root) { w.frames++; if (root.childNodes.length === 0) w.empty++; }
    requestAnimationFrame(frame);
  };
  requestAnimationFrame(frame);
})()`

// TestBuild_Prerender builds a React app of two pages, the second reached by
// a link of the first, with the prerender experiment, and loads what it
// wrote as a static host serves it. It needs chrome-headless-shell and the
// packages, from udone's cache or fetched, and is skipped without them.
func TestBuild_Prerender(t *testing.T) {
	out := buildPrerendered(t, "react", twoPages)

	home, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(home), `<div id="root"><main><h1>The home page</h1><button type="button">count: 0</button><a href="/about">About</a></main></div>`)
	assert.Contains(t, string(home), `<script type="importmap">{"imports":{"react":"./udone/npm/`, "the import map is the build's")
	assert.NotContains(t, string(home), "data-udone-prerendered", "React draws in place of what an element holds")
	about, err := os.ReadFile(filepath.Join(out, "about", "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(about), `<h1>The about page</h1>`)
	assert.Contains(t, string(about), `<title>About us</title>`)
	assert.Contains(t, string(about), `"react":"../udone/npm/`, "its URLs are relative to where it is")
	assert.NotContains(t, string(about), `"./udone/`)
	assertTakesOver(t, out, "/", "#root > main")
	assertTakesOver(t, out, "/about/", "#root > main")
}

// TestBuild_Prerender_Runtimes builds the examples of Solid, which adds to
// what an element holds, and of Preact with the prerender experiment, and
// checks that each draws in place of what was written.
func TestBuild_Prerender_Runtimes(t *testing.T) {
	for _, example := range []string{"solid", "preact"} {
		t.Run(example, func(t *testing.T) {
			out := buildPrerendered(t, example, "")

			home, err := os.ReadFile(filepath.Join(out, "index.html"))
			require.NoError(t, err)
			assert.Regexp(t, `<div id="root"[^>]*><section class="counter"[^>]*><h1>`, string(home))
			assertTakesOver(t, out, "/", "#root > section")
		})
	}
}

// buildPrerendered builds a copy of the example app, with main as its
// src/main.tsx unless it is "", with the prerender experiment, and returns
// the output.
func buildPrerendered(t *testing.T, example, main string) string {
	t.Helper()
	// Only to skip the test without a browser: one at a time.
	require.NoError(t, browsertest.Launch(t).Stop())
	wasm, _ := wasmtest.Paths(t)
	app := t.TempDir()
	require.NoError(t, os.CopyFS(app, os.DirFS(filepath.Join("..", "..", "examples", example))))
	if main != "" {
		require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.tsx"), []byte(main), 0o644))
	}
	manifest, err := os.ReadFile(filepath.Join(app, "package.json"))
	require.NoError(t, err)
	var m map[string]any
	require.NoError(t, json.Unmarshal(manifest, &m))
	m["udone"].(map[string]any)["experiments"] = []string{"prerender"}
	manifest, err = json.Marshal(m)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(app, "package.json"), manifest, 0o644))
	t.Setenv("UDONE_WASM", wasm)
	cfg, err := parse([]string{"build", "-cache", browsertest.Cache(t), app}, os.Stderr)
	require.NoError(t, err)

	err = run(t.Context(), cfg, slog.New(slog.DiscardHandler))

	if browsertest.Unreachable(err) {
		t.Skip(err)
	}
	require.NoError(t, err)
	return filepath.Join(app, "dist")
}

// assertTakesOver loads the page of the output out as a static host serves
// it and checks that the app draws in place of what was written: no frame
// shows the element empty, what was written is not left beside what the
// app drew, nothing logs an error, and the first button, if there is one,
// answers a click.
func assertTakesOver(t *testing.T, out, page, drawn string) {
	t.Helper()
	b := browsertest.Launch(t)
	defer func() { assert.NoError(t, b.Stop()) }()
	files := http.FileServer(http.Dir(out))
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Whatever Windows' table says: on GitHub's runners, not JavaScript,
		// and a browser runs no module of another type. Preact's are .mjs.
		if ext := path.Ext(r.URL.Path); ext == ".js" || ext == ".mjs" {
			w.Header().Set("Content-Type", "text/javascript")
		}
		files.ServeHTTP(w, r)
	}))
	defer host.Close()
	p, err := b.Open(t.Context(), host.URL+page, watchFrames, nil)
	require.NoError(t, err)
	defer func() { assert.NoError(t, p.Close()) }()
	waitFor(t, p, `document.readyState === "complete" && window.__watch.frames > 10`)
	var w struct {
		Frames int      `json:"frames"`
		Empty  int      `json:"empty"`
		Errors []string `json:"errors"`
	}
	require.NoError(t, p.Eval(t.Context(), "window.__watch", &w))
	assert.Zero(t, w.Empty, "%s: no frame shows #root empty", page)
	assert.Empty(t, w.Errors, page)
	var count int
	require.NoError(t, p.Eval(t.Context(), `document.querySelectorAll(`+strconvQuote(t, drawn)+`).length`, &count))
	assert.Equal(t, 1, count, "%s: what was written is gone, not doubled", page)
	var button bool
	require.NoError(t, p.Eval(t.Context(), `(() => {
  const b = document.querySelector("#root button");
  if (!b) return false;
  window.__before = b.textContent;
  b.click();
  return true;
})()`, &button))
	if button {
		waitFor(t, p, `document.querySelector("#root button").textContent !== window.__before`)
	}
}

func strconvQuote(t *testing.T, s string) string {
	t.Helper()
	q, err := json.Marshal(s)
	require.NoError(t, err)
	return string(q)
}

// waitFor waits until the JavaScript expression cond holds in p.
func waitFor(t *testing.T, p *browser.Page, cond string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var ok bool
		if err := p.Eval(t.Context(), "Boolean("+cond+")", &ok); err == nil && ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never held", strings.TrimSpace(cond))
		}
		time.Sleep(20 * time.Millisecond)
	}
}
