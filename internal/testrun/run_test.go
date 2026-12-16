package testrun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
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
	"github.com/foalk-inc/udone/internal/offline"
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

// testShell is chrome-headless-shell in udone's cache, where udone test
// keeps it, fetched first if it is not there. The test is skipped if it
// cannot be reached, offline say, and fails if what it fetched is not the
// pinned zip or does not unpack.
func testShell(t *testing.T) string {
	t.Helper()
	cache := os.Getenv("UDONE_CACHE")
	if cache == "" {
		dir, err := os.UserCacheDir()
		if err != nil {
			t.Skip(err)
		}
		cache = filepath.Join(dir, "udone")
	}
	platform, err := shellPlatform(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skip(err)
	}
	s := shell{base: shellBase, version: shellVersion, platform: platform, sha256: shellSHA256[platform]}
	exe, err := s.fetch(t.Context(), cache, func() { t.Logf("downloading chrome-headless-shell %s into %s", s.version, cache) })
	if unreachable(err) {
		t.Skip(err)
	}
	require.NoError(t, err)
	return exe
}

// unreachable reports whether err is the network's, not the download's.
func unreachable(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) || errors.Is(err, offline.Err)
}

func TestUnreachable(t *testing.T) {
	_, dial := net.Dial("tcp", "127.0.0.1:1")
	s := shell{base: "http://127.0.0.1:1", version: "1", platform: "linux64", sha256: sum(nil)}
	_, refused := s.fetch(t.Context(), t.TempDir(), nil)

	assert.True(t, unreachable(dial), "%v", dial)
	assert.True(t, unreachable(refused), "%v", refused)
	assert.True(t, unreachable(fmt.Errorf("x: %w", offline.Err)))
	assert.False(t, unreachable(errors.New("https://x/a.zip has the hash 1, not the pinned 2, so it was not unpacked")), "a wrong pin fails the test")
	assert.False(t, unreachable(nil))
}

// startTestShell starts chrome-headless-shell as udone test does, and
// returns it with its DevTools endpoint.
func startTestShell(ctx context.Context, t *testing.T) (*browser, string) {
	t.Helper()
	extra, _ := sandboxArgs(runtime.GOOS)
	b, err := startBrowser(ctx, testShell(t), extra)
	require.NoError(t, err)
	endpoint, err := b.endpoint(ctx)
	require.NoError(t, err)
	return b, endpoint
}

// TestRun runs tests in chrome-headless-shell, which it connects to as to
// the browser UDONE_BROWSER names.
func TestRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	shell, endpoint := startTestShell(ctx, t)
	defer func() { assert.NoError(t, shell.stop()) }()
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
		"src/net_test.ts": `import { test } from "udone:test";
const gone = ["http://127.0.0.1:1", "gone.js"].join("/");
test("imports from where nothing answers", async () => { await import(gone); });
`,
		"src/dom_test.ts": `import { test } from "udone:test";
test("a real DOM and AudioContext", async () => {
	document.body.append(document.createElement("p"));
	if (document.querySelectorAll("p").length !== 1) throw new Error("no DOM");
	const buffer = await new OfflineAudioContext(1, 128, 48000).startRendering();
	if (buffer.length !== 128) throw new Error("no audio");
});
`,
	})
	cache := t.TempDir()
	var out bytes.Buffer

	err := Run(ctx, Options{
		Dev: dev.Options{
			Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
			LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
		},
		Files: []string{"src/a_test.ts", "src/dom_test.ts", "src/net_test.ts"}, Browser: endpoint, Timeout: time.Minute, Out: &out,
	})

	assert.ErrorIs(t, err, ErrFailed)
	got := out.String()
	assert.Contains(t, got, "--- FAIL: fails (")
	assert.Contains(t, got, "Error: on purpose\n        at Object.fn (src/a_test.ts:")
	assert.NotContains(t, got, "adds", "a test that passes is not printed")
	assert.NotContains(t, got, "ran")
	assert.Contains(t, got, "FAIL\tsrc/a_test.ts\t")
	assert.Contains(t, got, "ok  \tsrc/dom_test.ts\t")
	assert.Contains(t, got, "requests that failed in the browser:\n    http://127.0.0.1:1/gone.js: net::ERR_UNSAFE_PORT\nFAIL\tsrc/net_test.ts\t",
		"why a module did not load, as the browser says")
	assert.NoError(t, shell.cdp.call(ctx, "Browser.getVersion", nil, nil), "the browser udone connected to is still running")
}

// TestRun_Failures runs tests that fail in ways a harness can miss, with no
// timeout.
func TestRun_Failures(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	shell, endpoint := startTestShell(ctx, t)
	defer func() { assert.NoError(t, shell.stop()) }()
	app := apptest.App(t, map[string]string{
		"index.html":       `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`,
		"src/main.ts":      ``,
		"src/null_test.ts": `import { test } from "udone:test"; test("throws null", () => { throw null; });`,
		"src/reject_test.ts": `import { test } from "udone:test";
test("rejects with null", async () => { await Promise.reject(null); });`,
		"src/step_test.ts": `import { test } from "udone:test";
test("a step fails", async (t) => { await t.step("inner", () => { throw new Error("inner"); }); });
test({ name: "steps", sanitizeOps: false, fn: (t) => {
	t.step("late", async () => { await new Promise((r) => setTimeout(r, 50)); throw new Error("late step"); });
} });`,
		"src/timer_test.ts": `import { test } from "udone:test";
test("leaves a timer", () => { setTimeout(() => { throw new Error("after the last test"); }, 50); });`,
		"src/ok_test.ts": `import { test } from "udone:test";
test("clears its timer", () => { clearTimeout(setTimeout(() => { throw new Error("cleared"); }, 50)); });
test({ name: "lets a timer be", sanitizeOps: false, fn: () => { setTimeout(() => {}, 60_000); } });`,
	})
	cache := t.TempDir()
	var out bytes.Buffer

	err := Run(ctx, Options{
		Dev: dev.Options{
			Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
			LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
		},
		Files:   []string{"src/null_test.ts", "src/ok_test.ts", "src/reject_test.ts", "src/step_test.ts", "src/timer_test.ts"},
		Browser: endpoint, Out: &out,
	})

	assert.ErrorIs(t, err, ErrFailed)
	got := out.String()
	assert.Contains(t, got, "--- FAIL: throws null (")
	assert.Contains(t, got, "--- FAIL: rejects with null (")
	assert.Contains(t, got, "--- FAIL: steps (")
	assert.Contains(t, got, "a step had not ended when the test did")
	assert.Contains(t, got, "--- FAIL: steps/late (")
	assert.Contains(t, got, "--- FAIL: a step fails (")
	assert.Contains(t, got, "--- FAIL: a step fails/inner (")
	assert.Contains(t, got, "a step failed\n", "an awaited step that fails fails its test")
	assert.Contains(t, got, "uncaught error, outside any test:\n    Error: after the last test")
	for _, file := range []string{"null", "reject", "step", "timer"} {
		assert.Contains(t, got, "FAIL\tsrc/"+file+"_test.ts\t")
	}
	assert.Contains(t, got, "ok  \tsrc/ok_test.ts\t", "no timeout is no timeout, and a timer of a test without sanitizeOps is not waited for")
}

// TestRun_RunJSCannotRead runs with a pattern RE2 reads and JavaScript does
// not: the file fails at once, not when it times out.
func TestRun_RunJSCannotRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	shell, endpoint := startTestShell(ctx, t)
	defer func() { assert.NoError(t, shell.stop()) }()
	app := apptest.App(t, map[string]string{
		"index.html":    `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`,
		"src/main.ts":   ``,
		"src/a_test.ts": `import { test } from "udone:test"; test("throws", () => { throw new Error("ran"); });`,
	})
	cache := t.TempDir()
	var out bytes.Buffer

	err := Run(ctx, Options{
		Dev: dev.Options{
			Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
			LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
		},
		Files: []string{"src/a_test.ts"}, Run: "(?i)THROWS", Browser: endpoint, Timeout: time.Minute, Out: &out,
	})

	assert.ErrorIs(t, err, ErrFailed)
	got := out.String()
	assert.Contains(t, got, "-run: the browser does not read the pattern")
	assert.Contains(t, got, "SyntaxError: Invalid regular expression")
	assert.NotContains(t, got, "timed out")
	assert.NotContains(t, got, "ran")
}

func TestBrowser_Stop(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	b, _ := startTestShell(ctx, t)

	require.NoError(t, b.stop())

	_, err := os.Stat(b.profile)
	assert.ErrorIs(t, err, os.ErrNotExist, "the profile is removed")
	assert.True(t, b.cmd.ProcessState.Exited())
}
