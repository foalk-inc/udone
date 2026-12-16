package app

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o755))
	for _, name := range []string{"Counter.tsx", "main.tsx", "style.css"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "src", name), []byte("old"), 0o644))
	}

	require.NoError(t, Generate(dir, 10))

	files, err := filepath.Glob(filepath.Join(dir, "src", "c", "*.tsx"))
	require.NoError(t, err)
	assert.Len(t, files, 10)
	assert.NoFileExists(t, filepath.Join(dir, "src", "Counter.tsx"))
	assert.FileExists(t, filepath.Join(dir, "src", "style.css"), "the stylesheet stays")
	main, err := os.ReadFile(filepath.Join(dir, "src", "main.tsx"))
	require.NoError(t, err)
	assert.Contains(t, string(main), `import C0 from "./c/C0.tsx";`)

	// Every component but the root is imported exactly once: one tree.
	imported := map[string]int{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		for _, m := range regexp.MustCompile(`import (C\d+) from`).FindAllStringSubmatch(string(b), -1) {
			imported[m[1]]++
		}
	}
	assert.Len(t, imported, 9)
	for name, n := range imported {
		assert.Equal(t, 1, n, name)
	}
}

func TestGenerate_NoModules(t *testing.T) {
	assert.Error(t, Generate(t.TempDir(), 0))
}

func TestComponent(t *testing.T) {
	tests := map[string]struct {
		i, n     int
		children []string
	}{
		"the root renders the first four": {i: 0, n: 100, children: []string{"C1", "C2", "C3", "C4"}},
		"a leaf renders none":             {i: 50, n: 100},
		"the tree ends at n":              {i: 1, n: 7, children: []string{"C5", "C6"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := regexp.MustCompile(`<(C\d+) />`).FindAllStringSubmatch(component(tt.i, tt.n), -1)
			var children []string
			for _, m := range got {
				children = append(children, m[1])
			}
			assert.Equal(t, tt.children, children)
		})
	}
}

func TestChange(t *testing.T) {
	tests := map[string]struct {
		modules int
		file    string
		want    string
	}{
		"the counter's heading":    {file: filepath.Join("src", "Counter.tsx"), want: "<h1>{props.title} (new)</h1>"},
		"the last generated label": {modules: 10, file: filepath.Join("src", "c", "C9.tsx"), want: `{props.label ?? "C9 (new)"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "examples", "react"))))
			if tt.modules > 0 {
				require.NoError(t, Generate(dir, tt.modules))
			}

			require.NoError(t, Change(dir, tt.modules))

			src, err := os.ReadFile(filepath.Join(dir, tt.file))
			require.NoError(t, err)
			assert.Contains(t, string(src), tt.want)
			assert.Error(t, Change(dir, tt.modules), "a second change finds nothing to change")
		})
	}
}

func TestChange_Missing(t *testing.T) {
	assert.Error(t, Change(t.TempDir(), 0))
}
