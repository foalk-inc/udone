package dev

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSources_Run(t *testing.T) {
	tests := map[string]struct {
		edit func(tb testing.TB, src string)
		want string
	}{
		"edited style sheet": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(src, "a.css"), "p { color: blue }")
			},
			want: "src/a.css",
		},
		"saved through a temporary file and renamed": {
			edit: func(tb testing.TB, src string) {
				tmp := filepath.Join(src, "a.css.tmp")
				write(tb, tmp, "p { color: blue }")
				require.NoError(tb, os.Rename(tmp, filepath.Join(src, "a.css")))
			},
			want: "src/a.css",
		},
		"new component": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(src, "B.tsx"), "export default function B() {}")
			},
			want: "src/B.tsx",
		},
		"new component in a new directory": {
			edit: func(tb testing.TB, src string) {
				require.NoError(tb, os.Mkdir(filepath.Join(src, "lib"), 0o755))
				write(tb, filepath.Join(src, "lib", "c.ts"), "export const c = 1;")
			},
			want: "src/lib/c.ts",
		},
		"edited module in a directory": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(src, "deep", "d.js"), "export const d = 2;")
			},
			want: "src/deep/d.js",
		},
		"edited page": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(filepath.Dir(src), "index.html"), `<p class="flex">`)
			},
			want: "index.html",
		},
		"edited env file": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(filepath.Dir(src), ".env"), "VITE_A=2")
			},
			want: ".env",
		},
		"new env file": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(filepath.Dir(src), ".env.development.local"), "VITE_A=3")
			},
			want: ".env.development.local",
		},
		"removed env file": {
			edit: func(tb testing.TB, src string) {
				require.NoError(tb, os.Remove(filepath.Join(filepath.Dir(src), ".env")))
			},
			want: ".env",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := testApp(t)

			got, took := watchFor(t, dir, func() { tt.edit(t, filepath.Join(dir, "src")) })

			assert.Equal(t, tt.want, got)
			// Well before the slow poll: a notification brought it.
			assert.Less(t, took, pollSlow/2)
		})
	}
}

func TestSources_Run_IgnoredFiles(t *testing.T) {
	dir := testApp(t)
	src := filepath.Join(dir, "src")

	got, _ := watchFor(t, dir, func() {
		write(t, filepath.Join(src, "a.css~"), "backup")
		write(t, filepath.Join(src, ".a.css.swp"), "swap")
		write(t, filepath.Join(src, "notes.txt"), "notes")
		write(t, filepath.Join(src, "4913"), "") // vim's write test
		// Files beside the page are not sources, whatever their extension.
		write(t, filepath.Join(dir, "js.importmap.json"), "{}")
		write(t, filepath.Join(dir, "config.js"), "export default {}")
		write(t, filepath.Join(dir, ".env.production"), "VITE_A=4") // not read by dev
		// Then one source, so that something is reported.
		write(t, filepath.Join(src, "z.css"), "p {}")
	})

	assert.Equal(t, "src/z.css", got)
}

func TestSources_Run_Polling(t *testing.T) {
	dir := testApp(t)
	// No notifications, as when the system has none.
	s := &sources{dir: dir, fsys: os.DirFS(dir), log: slog.New(slog.DiscardHandler), modified: map[string]stamp{}, watched: map[string]bool{}}
	s.scan(nil)

	got, _ := runFor(t, s, func() {
		write(t, filepath.Join(dir, "src", "a.css"), "p { color: blue }")
	})

	assert.Equal(t, "src/a.css", got)
}

func TestSources_Run_Unreported(t *testing.T) {
	tests := map[string]struct {
		silent   bool // the watches are accepted, but nothing is reported
		want     bool
		interval time.Duration // between scans, from then on
	}{
		"notifications that arrive":       {silent: false, want: false, interval: pollSlow},
		"notifications that never arrive": {silent: true, want: true, interval: pollFast},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := testApp(t)
			s := newSources(dir, nil, os.DirFS(dir), slog.New(slog.DiscardHandler))
			require.NotNil(t, s.notify)
			defer func() { assert.NoError(t, s.Close()) }()
			if tt.silent {
				// As on a network drive: still watched, as far as s knows. A
				// watcher with no watches, not Remove: on Windows, watching a
				// directory makes the watch of the one above report it as
				// written, and those reports still arrive after Remove.
				require.NoError(t, s.notify.Close())
				notify, err := fsnotify.NewWatcher()
				require.NoError(t, err)
				s.notify = notify
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			changed := make(chan string, 100)
			polling := make(chan struct{}, 100)
			done := make(chan struct{})
			go func() {
				defer close(done)
				s.run(ctx, func(name string) { changed <- name }, func() { polling <- struct{}{} })
			}()
			defer func() { cancel(); <-done }()

			write(t, filepath.Join(dir, "src", "a.css"), "p { color: blue }")
			select {
			case <-changed:
			case <-ctx.Done():
				t.Fatal("no change reported")
			}
			got := false
			select {
			case <-polling:
				got = true
			case <-time.After(pollSlow + 500*time.Millisecond): // a scan came and went
			}
			cancel()
			<-done

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.interval, s.interval())
		})
	}
}

func TestSources_Look(t *testing.T) {
	tests := map[string]struct {
		file    string
		content string
		want    []string
	}{
		"edited source":                    {file: "src/a.css", content: "p { color: blue }", want: []string{"src/a.css"}},
		"emptied source, maybe half saved": {file: "src/a.css", content: "", want: nil},
		"not a source":                     {file: "src/notes.txt", content: "notes", want: nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := testApp(t)
			s := &sources{dir: dir, fsys: os.DirFS(dir), log: slog.New(slog.DiscardHandler), modified: map[string]stamp{}, watched: map[string]bool{}}
			s.scan(nil)
			file := filepath.Join(dir, filepath.FromSlash(tt.file))
			write(t, file, tt.content)

			var got []string
			s.look(file, func(name string) { got = append(got, name) })

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSources_Scan_AfterLook(t *testing.T) {
	dir := testApp(t)
	s := &sources{dir: dir, fsys: os.DirFS(dir), log: slog.New(slog.DiscardHandler), modified: map[string]stamp{}, watched: map[string]bool{}}
	s.scan(nil)
	file := filepath.Join(dir, "src", "a.css")
	var got []string
	changed := func(name string) { got = append(got, name) }

	write(t, file, "")
	s.look(file, changed)
	s.scan(changed) // the scan reports what the look left
	write(t, file, "p {}")
	s.look(file, changed)
	s.scan(changed) // and not again what it reported

	assert.Equal(t, []string{"src/a.css", "src/a.css"}, got)
}

func TestSources_Scan_SameTimeOtherSize(t *testing.T) {
	dir := testApp(t)
	s := &sources{dir: dir, fsys: os.DirFS(dir), log: slog.New(slog.DiscardHandler), modified: map[string]stamp{}, watched: map[string]bool{}}
	s.scan(nil)
	file := filepath.Join(dir, "src", "a.css")
	info, err := os.Stat(file)
	require.NoError(t, err)
	// The rest of a save, within the tick of the clock of the first part.
	write(t, file, "p { color: blue }")
	require.NoError(t, os.Chtimes(file, info.ModTime(), info.ModTime()))

	var got []string
	s.scan(func(name string) { got = append(got, name) })

	assert.Equal(t, []string{"src/a.css"}, got)
}

// testApp makes an app whose sources were last modified an hour ago, so that
// an edit always gives a new modification time.
func testApp(tb testing.TB) string {
	tb.Helper()
	dir := tb.TempDir()
	old := time.Now().Add(-time.Hour)
	for _, name := range []string{"index.html", ".env", "src/a.css", "src/A.tsx", "src/deep/d.js"} {
		file := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(tb, os.MkdirAll(filepath.Dir(file), 0o755))
		write(tb, file, "old")
		require.NoError(tb, os.Chtimes(file, old, old))
	}
	return dir
}

func write(tb testing.TB, file, content string) {
	tb.Helper()
	require.NoError(tb, os.WriteFile(file, []byte(content), 0o644))
}

// watchFor watches the app in dir with notifications, makes the edit, and
// returns the first source reported and how long after the edit it was.
func watchFor(tb testing.TB, dir string, edit func()) (string, time.Duration) {
	tb.Helper()
	s := newSources(dir, nil, os.DirFS(dir), slog.New(slog.DiscardHandler))
	require.NotNil(tb, s.notify)
	defer func() { assert.NoError(tb, s.Close()) }()
	return runFor(tb, s, edit)
}

// runFor runs s, makes the edit, and returns the first source reported and
// how long after the edit it was.
func runFor(tb testing.TB, s *sources, edit func()) (string, time.Duration) {
	tb.Helper()
	ctx, cancel := context.WithTimeout(tb.Context(), 10*time.Second)
	defer cancel()
	changed := make(chan string, 100)
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.run(ctx, func(name string) { changed <- name }, func() {})
	}()
	defer func() { cancel(); <-done }()

	edit()
	edited := time.Now()

	select {
	case name := <-changed:
		return name, time.Since(edited)
	case <-ctx.Done():
		tb.Fatal("no change reported")
		return "", 0
	}
}

func TestSources_Run_Globbed(t *testing.T) {
	tests := map[string]struct {
		change func(t *testing.T, dir string)
		want   string
	}{
		"a matched file changes": {
			change: func(t *testing.T, dir string) {
				write(t, filepath.Join(dir, "content", "posts", "a.md"), "# A, again\n")
			},
			want: "content/posts/a.md",
		},
		"a file comes that the glob matches": {
			change: func(t *testing.T, dir string) { write(t, filepath.Join(dir, "content", "posts", "b.md"), "# B\n") },
			want:   "content/posts/b.md",
		},
		"a matched file goes": {
			change: func(t *testing.T, dir string) {
				require.NoError(t, os.Remove(filepath.Join(dir, "content", "posts", "a.md")))
			},
			want: "content/posts/a.md",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := testApp(t)
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "content", "posts"), 0o755))
			write(t, filepath.Join(dir, "content", "posts", "a.md"), "# A\n")
			// Polling only, so that the test does not wait on notifications.
			s := &sources{dir: dir, fsys: os.DirFS(dir), log: slog.New(slog.DiscardHandler), modified: map[string]stamp{}, watched: map[string]bool{},
				globs: func() []string { return []string{"content/posts/*.md"} }}
			s.scan(nil)

			got, _ := runFor(t, s, func() { tt.change(t, dir) })

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSources_ScanGlobs_Skips(t *testing.T) {
	dir := testApp(t)
	for _, d := range []string{"node_modules/pkg", ".git/objects", "dist", "docs"} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, filepath.FromSlash(d)), 0o755))
	}
	write(t, filepath.Join(dir, "docs", "a.md"), "# A\n")
	write(t, filepath.Join(dir, "node_modules", "pkg", "b.md"), "# B\n")
	s := newSources(dir, nil, os.DirFS(dir), slog.New(slog.DiscardHandler))
	defer func() { assert.NoError(t, s.Close()) }()
	s.globs = func() []string { return []string{"**/*.md"} } // a walk from the app's root

	s.scan(nil)

	assert.True(t, s.watched["docs"], "a folder the glob may match is watched")
	for _, d := range []string{"node_modules", "node_modules/pkg", ".git", "dist"} {
		assert.False(t, s.watched[d], d+" is never matched, so never watched")
	}
	assert.Contains(t, s.modified, "docs/a.md")
	assert.NotContains(t, s.modified, "node_modules/pkg/b.md")
	assert.False(t, s.globDir("node_modules/pkg/c.md"), "a file coming under node_modules is not one a glob matches")
}
