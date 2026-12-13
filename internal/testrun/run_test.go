package testrun

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"src/a_test.ts":         "",
		"src/ui/b.test.tsx":     "",
		"src/c.spec.js":         "",
		"src/main.ts":           "",
		"src/a.test.d.ts":       "",
		"src/.hidden/d_test.ts": "",
		"scripts/e_test.ts":     "",
	})

	got, err := Find(app)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/a_test.ts", "src/c.spec.js", "src/ui/b.test.tsx"}, got)
}

func TestFind_NoSrc(t *testing.T) {
	got, err := Find(t.TempDir())

	require.NoError(t, err)
	assert.Empty(t, got)
}

// TestRun runs tests in the engine, and those that ask in the browser
// installed; it is skipped where there is none.
func TestRun(t *testing.T) {
	if _, err := FindBrowser("", runtime.GOOS); err != nil {
		t.Skip(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	app := apptest.App(t, map[string]string{
		"index.html":  `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`,
		"src/main.ts": `export const add = (a: number, b: number): number => a + b;`,
		"src/a_test.ts": `import { test } from "udone:test";
import { add } from "./main.ts";
test("adds", () => { if (add(1, 2) !== 3) throw new Error("no"); });
test("fails", () => { throw new Error("on purpose"); });
test({ name: "ignored", ignore: true, fn: () => { throw new Error("ran"); } });
test("steps", async (t) => { await t.step("one", async () => { await new Promise((r) => setTimeout(r, 5)); }); });
`,
		"src/dom_test.ts": `import { test } from "udone:test";
test({ name: "a real DOM and AudioContext", browser: true }, async () => {
	document.body.append(document.createElement("p"));
	if (document.querySelectorAll("p").length !== 1) throw new Error("no DOM");
	const buffer = await new OfflineAudioContext(1, 128, 48000).startRendering();
	if (buffer.length !== 128) throw new Error("no audio");
});
`,
	})
	cache := t.TempDir()
	var out bytes.Buffer

	options := Options{
		Dev: dev.Options{
			Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
			LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
		},
		Files: []string{"src/a_test.ts", "src/dom_test.ts"}, Timeout: time.Minute, Out: &out, Verbose: true,
	}

	err := Run(ctx, options)

	assert.ErrorIs(t, err, ErrFailed)
	got := out.String()
	assert.Contains(t, got, "=== RUN   adds [engine]\n")
	assert.Contains(t, got, "=== RUN   a real DOM and AudioContext [browser]\n--- PASS")
	assert.Contains(t, got, "--- FAIL: fails (")
	assert.Contains(t, got, "Error: on purpose\n        at <anonymous> (src/a_test.ts:", "the engine's stack")
	assert.Contains(t, got, "FAIL\tsrc/a_test.ts\t")
	assert.Contains(t, got, "ok  \tsrc/dom_test.ts\t")

	out.Reset()
	options.AllBrowser, options.Verbose = true, false
	err = Run(ctx, options)

	assert.ErrorIs(t, err, ErrFailed)
	got = out.String()
	assert.Contains(t, got, "Error: on purpose\n        at Object.fn (src/a_test.ts:", "the browser's stack")
	assert.NotContains(t, got, "adds", "a test that passes is not printed")
	assert.NotContains(t, got, "ran")
	assert.Contains(t, got, "FAIL\tsrc/a_test.ts\t")
	assert.Contains(t, got, "ok  \tsrc/dom_test.ts\t")
}

func TestBrowser_Stop(t *testing.T) {
	exe, err := FindBrowser("", runtime.GOOS)
	if err != nil {
		t.Skip(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	b, err := startBrowser(ctx, exe)
	require.NoError(t, err)

	require.NoError(t, b.stop())

	_, err = os.Stat(b.profile)
	assert.ErrorIs(t, err, os.ErrNotExist, "the profile is removed")
	assert.True(t, b.cmd.ProcessState.Exited())
}
