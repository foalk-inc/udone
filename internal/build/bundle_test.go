package build

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeCompiler compiles every file to code, and has no CacheKey method.
type fakeCompiler struct{ code string }

var _ compiler = fakeCompiler{}

func (f fakeCompiler) Compile(context.Context, string, []byte) (string, error) {
	return f.code, nil
}

func TestCachedCompiler_Compile(t *testing.T) {
	c := jsx.Compiler{ImportSource: "react", Production: true}
	dir := t.TempDir()
	source := []byte(`export const App = (props: { n: number }) => <p>{props.n}</p>;`)
	uncached, err := c.Compile(t.Context(), "App.tsx", source)
	require.NoError(t, err)

	first, err := (&cachedCompiler{c: c, dir: dir, esbuild: "v1"}).Compile(t.Context(), "App.tsx", source)

	require.NoError(t, err)
	assert.Equal(t, uncached, first, "keeping it changes nothing")
	kept, err := filepath.Glob(filepath.Join(dir, "*.js"))
	require.NoError(t, err)
	require.Len(t, kept, 1)
	require.NoError(t, os.WriteFile(kept[0], []byte("from the cache"), 0o644))
	again, err := (&cachedCompiler{c: c, dir: dir, esbuild: "v1"}).Compile(t.Context(), "App.tsx", source)
	require.NoError(t, err)
	assert.Equal(t, "from the cache", again, "a later build reads the same file, not compiles it")
	tests := map[string]struct {
		cc     *cachedCompiler
		name   string
		source []byte
	}{
		"another source":  {cc: &cachedCompiler{c: c, dir: dir, esbuild: "v1"}, name: "App.tsx", source: append(source, ' ')},
		"another name":    {cc: &cachedCompiler{c: c, dir: dir, esbuild: "v1"}, name: "Other.tsx", source: source},
		"other options":   {cc: &cachedCompiler{c: jsx.Compiler{ImportSource: "preact", Production: true}, dir: dir, esbuild: "v1"}, name: "App.tsx", source: source},
		"another esbuild": {cc: &cachedCompiler{c: c, dir: dir, esbuild: "v2"}, name: "App.tsx", source: source},
		"no esbuild":      {cc: &cachedCompiler{c: c, dir: dir}, name: "App.tsx", source: source},
		"no directory":    {cc: &cachedCompiler{c: c, esbuild: "v1"}, name: "App.tsx", source: source},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code, err := tt.cc.Compile(t.Context(), tt.name, tt.source)

			require.NoError(t, err)
			assert.NotEqual(t, "from the cache", code)
		})
	}
}

func TestCachedCompiler_Compile_NoCacheKey(t *testing.T) {
	dir := t.TempDir()
	cc := &cachedCompiler{c: fakeCompiler{code: "compiled"}, dir: dir, esbuild: "v1"}

	code, err := cc.Compile(t.Context(), "App.tsx", []byte("source"))

	require.NoError(t, err)
	assert.Equal(t, "compiled", code)
	kept, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, kept, "what a compiler without a cache key gives is not kept")
}
