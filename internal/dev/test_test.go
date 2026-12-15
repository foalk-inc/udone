package dev

import (
	"context"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/testapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// reports holds what Tests.Report was given, by file.
type reports struct {
	mu     sync.Mutex
	events map[string][]testapi.Event
}

func (r *reports) add(file string, e testapi.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events[file] = append(r.events[file], e)
}

func (r *reports) of(file string) []testapi.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.events[file]
}

func TestServe_Tests(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	// Only the test imports greet: the app's own record would not have it.
	greet, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{
		"package.json": `{"name":"greet","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export const hello = () => "hi";`,
	})
	app := apptest.App(t, map[string]string{
		"index.html":         `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`,
		"src/main.ts":        `export const main = 1;`,
		"src/a_test.ts":      `import { test } from "udone:test"; import { hello } from "greet"; import "./fake_test.ts"; test("hi", () => { hello(); });`,
		"src/fake_test.ts":   `export const fake = 1;`,
		"src/broken_test.ts": `import "missing";`,
	})
	files := []string{"src/a_test.ts", "src/broken_test.ts", "src/fake_test.ts"}
	got := &reports{events: map[string][]testapi.Event{}}
	ready := make(chan struct{})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	cache := t.TempDir()
	served := make(chan error, 1)
	go func() {
		served <- Serve(ctx, ln, Options{
			Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
			LockID: "lock-1", Packages: []npm.Package{greet}, Declared: npm.Manifest{DevDependencies: map[string]string{"greet": "^1.0.0"}},
			Log:   slog.New(slog.DiscardHandler),
			Tests: &Tests{Files: files, Report: got.add, Ready: func() { close(ready) }},
		})
	}()
	select {
	case <-ready:
	case err := <-served:
		require.NoError(t, err)
	}
	base := "http://" + ln.Addr().String()

	status, _, page := testGet(t, ctx, base+PagePath+"?file=src/a_test.ts&run=hi")
	assert.Equal(t, 200, status)
	assert.Contains(t, page, `"udone:test":"/@udone/test.js"`)
	assert.Contains(t, page, `"greet":"/@udone/npm/greet@1.0.0/index.js"`, "what only the tests import is mapped")
	assert.Contains(t, page, `runFile("src/a_test.ts", "hi")`)

	status, contentType, module := testGet(t, ctx, base+"/@udone/test.js")
	assert.Equal(t, 200, status)
	assert.Equal(t, "text/javascript; charset=utf-8", contentType)
	assert.Contains(t, module, "export function test(")

	status, _, code := testGet(t, ctx, base+"/src/a_test.ts")
	assert.Equal(t, 200, status, code)
	assert.Contains(t, code, `"./fake_test.ts"`, "a test may import a helper named as a test")

	status, _, _ = testGet(t, ctx, base+PagePath+"?file=src/main.ts")
	assert.Equal(t, 404, status, "only a test has a page")

	assert.Equal(t, []testapi.Event{
		{Type: "load", Error: &testapi.Error{Message: `Could not resolve "missing"`}},
		{Type: "done"},
	}, got.of("src/broken_test.ts"), "a test the walk fails on is reported, and the others run")

	conn, _, err := websocket.Dial(ctx, strings.Replace(base, "http", "ws", 1)+"/@udone/test/ws?file=src/a_test.ts", nil) //nolint:bodyclose // the library closes it
	require.NoError(t, err)
	sent := []testapi.Event{
		{Type: "start", Name: "hi"}, {Type: "pass", Name: "hi", Ms: 1}, {Type: "done"},
		{Type: "uncaught", Error: &testapi.Error{Message: "Error: from a timer"}},
	}
	for _, e := range sent {
		require.NoError(t, wsjson.Write(ctx, conn, e))
	}
	require.NoError(t, conn.Close(websocket.StatusNormalClosure, ""))
	assert.Eventually(t, func() bool { return len(got.of("src/a_test.ts")) == len(sent)+2 }, 10*time.Second, 10*time.Millisecond)
	want := append(append([]testapi.Event{{Type: "open"}}, sent...), testapi.Event{Type: "closed"})
	assert.Equal(t, want, got.of("src/a_test.ts"), "what comes after done is reported too, until the page goes")

	_, err = os.Stat(filepath.Join(app, "js.importmap.json"))
	assert.ErrorIs(t, err, os.ErrNotExist, "udone test does not write the app's record")
	cancel()
	assert.NoError(t, <-served)
}

func TestServe_Tests_BrokenHelper(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	app := apptest.App(t, map[string]string{
		"index.html":    `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`,
		"src/main.ts":   `export const main = 1;`,
		"src/fake.ts":   `import "missing";`,
		"src/a_test.ts": `import "./fake.ts";`,
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	cache := t.TempDir()

	err = Serve(ctx, ln, Options{
		Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
		LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
		Tests: &Tests{Files: []string{"src/a_test.ts"}, Report: func(string, testapi.Event) {}, Ready: func() {}},
	})

	assert.EqualError(t, err, `src/fake.ts: Could not resolve "missing"`, "a helper that fails the walk fails it all, and is named")
}

func TestServe_Tests_NotServedByDev(t *testing.T) {
	s := &server{}

	assert.False(t, s.servesTest("src/a_test.ts"))
	s.tests = &Tests{Files: []string{"src/a_test.ts"}}
	assert.True(t, s.servesTest("src/a_test.ts"))
	assert.False(t, s.servesTest("src/b_test.ts"), "not one udone test found")
	assert.False(t, s.servesTest("src/a.ts"))
}
