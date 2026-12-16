package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func write(tb testing.TB, path string, size int) {
	tb.Helper()
	require.NoError(tb, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(tb, os.WriteFile(path, make([]byte, size), 0o644))
}

func TestFootprint(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, "cache")
	dir := filepath.Join(root, "wt")

	write(t, filepath.Join(dir, "own.txt"), 10)
	write(t, filepath.Join(dir, "src", "main.tsx"), 20)
	write(t, filepath.Join(dir, ".git"), 1000) // a worktree's pointer to its repository
	write(t, filepath.Join(cache, "pkg.tgz"), 5000)
	// A file of the cache linked into the worktree, as pnpm does: no disk of its own.
	require.NoError(t, os.Link(filepath.Join(cache, "pkg.tgz"), filepath.Join(dir, "linked.js")))
	// Two names for one new file count once.
	write(t, filepath.Join(dir, "a.js"), 300)
	require.NoError(t, os.Link(filepath.Join(dir, "a.js"), filepath.Join(dir, "b.js")))

	files, bytes, err := footprint(dir, cache)
	require.NoError(t, err)
	assert.Equal(t, 5, files, "own.txt, main.tsx, linked.js, a.js and b.js; not .git")
	assert.Equal(t, int64(10+20+300), bytes)
}

func TestFootprint_NoCache(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a"), 7)

	files, bytes, err := footprint(dir, filepath.Join(t.TempDir(), "missing"))
	require.NoError(t, err)
	assert.Equal(t, 1, files)
	assert.Equal(t, int64(7), bytes)
}

func TestSummarize(t *testing.T) {
	runs := []result{
		{Total: 100, Files: 4, Bytes: 10},
		{Total: 300, Files: 4, Bytes: 10},
		{Total: 200, Files: 4, Bytes: 10},
	}
	got := summarize("t", "warm", runs)

	assert.Equal(t, "t", got.Tool)
	assert.Equal(t, 3, got.Runs)
	assert.Equal(t, 200.0, got.Median.Total)
	assert.Equal(t, 300.0, got.Max)
	assert.InDelta(t, 50, got.CV, 1e-9) // standard deviation 100 over the mean 200
	assert.Equal(t, 4, got.Median.Files)
}

func TestTools(t *testing.T) {
	for _, tl := range tools() {
		t.Run(tl.name, func(t *testing.T) {
			for _, name := range tl.files {
				path := filepath.Join("..", "..", filepath.FromSlash(tl.fixture), filepath.FromSlash(name))
				assert.FileExists(t, path)
			}
		})
	}
}
