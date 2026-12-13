// Package apptest writes apps for tests.
package apptest

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// Main runs the tests of a package that bundles apps with esbuild and returns
// the exit code, for TestMain:
//
//	func TestMain(m *testing.M) { os.Exit(apptest.Main(m)) }
//
// On Windows it gives the tests' temporary directories a root of their own,
// out of %TEMP%. esbuild lists every directory above the files it bundles,
// up to the root of the drive, and on Windows a listing fails ("being used
// by another process") while another process holds that directory open to
// delete or rename it. %TEMP% is shared by every process, and a tool that
// removes what it made there may try to remove %TEMP% too, once its own
// directory is gone; with apps in t.TempDir(), that failed builds at random.
func Main(m *testing.M) int {
	if runtime.GOOS != "windows" {
		return m.Run()
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "apptest:", err)
		return 1
	}
	root := filepath.Join(cache, "udone-test")
	if err := os.MkdirAll(root, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "apptest:", err)
		return 1
	}
	dir, err := os.MkdirTemp(root, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, "apptest:", err)
		return 1
	}
	code := run(m, dir)
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, "apptest:", err)
	}
	return code
}

// run runs the tests with their temporary directories in dir.
func run(m *testing.M, dir string) int {
	for _, name := range []string{"TMP", "TEMP"} {
		if err := os.Setenv(name, dir); err != nil {
			fmt.Fprintln(os.Stderr, "apptest:", err)
			return 1
		}
	}
	return m.Run()
}

// App is a temporary app directory holding files, keyed by slash-separated
// paths relative to it.
func App(tb testing.TB, files map[string]string) string {
	tb.Helper()
	app := tb.TempDir()
	for name, content := range files {
		Write(tb, filepath.Join(app, filepath.FromSlash(name)), content)
	}
	return app
}

// Write writes content to name, creating its directory.
func Write(tb testing.TB, name, content string) {
	tb.Helper()
	require.NoError(tb, os.MkdirAll(filepath.Dir(name), 0o755))
	require.NoError(tb, os.WriteFile(name, []byte(content), 0o644))
}
