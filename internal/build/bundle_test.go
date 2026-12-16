package build

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/wasm"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeCompiler compiles every file to code, and has no CacheKey method.
type fakeCompiler struct{ code string }

var _ compiler = fakeCompiler{}

func (f fakeCompiler) Compile(context.Context, string, []byte) (string, error) {
	return f.code, nil
}

// fakeKeyedCompiler compiles every file to code, and says its output depends
// on key.
type fakeKeyedCompiler struct{ code, key string }

var (
	_ compiler = fakeKeyedCompiler{}
	_ keyed    = fakeKeyedCompiler{}
)

func (f fakeKeyedCompiler) Compile(context.Context, string, []byte) (string, error) {
	return f.code, nil
}

func (f fakeKeyedCompiler) CacheKey() string { return f.key }

// compileAll compiles each file with cc, as a build does, then keeps what it
// compiled, and returns what each compiled to.
func compileAll(tb testing.TB, cc *cachedCompiler, names ...string) []string {
	tb.Helper()
	codes := make([]string, len(names))
	for i, name := range names {
		code, err := cc.Compile(tb.Context(), name, []byte("source of "+name))
		require.NoError(tb, err)
		codes[i] = code
	}
	cc.keep()
	return codes
}

func TestCachedCompiler_Compile(t *testing.T) {
	c := jsx.Compiler{ImportSource: "react", Production: true}
	source := []byte(`export const App = (props: { n: number }) => <p>{props.n}</p>;`)
	uncached, err := c.Compile(t.Context(), "App.tsx", source)
	require.NoError(t, err)

	code, err := (&cachedCompiler{c: c, pack: filepath.Join(t.TempDir(), "app.pack"), esbuild: "v1"}).Compile(t.Context(), "App.tsx", source)

	require.NoError(t, err)
	assert.Equal(t, uncached, code, "keeping it changes nothing")
}

func TestCachedCompiler_Compile_Kept(t *testing.T) {
	pack := filepath.Join(t.TempDir(), "compiled", "app.pack")
	compileAll(t, &cachedCompiler{c: fakeKeyedCompiler{code: "first", key: "k"}, pack: pack, esbuild: "v1"}, "App.tsx")
	again := fakeKeyedCompiler{code: "again", key: "k"}
	tests := map[string]struct {
		cc       *cachedCompiler
		name     string
		expected string
	}{
		"same file":       {cc: &cachedCompiler{c: again, pack: pack, esbuild: "v1"}, name: "App.tsx", expected: "first"},
		"another file":    {cc: &cachedCompiler{c: again, pack: pack, esbuild: "v1"}, name: "Other.tsx", expected: "again"},
		"another key":     {cc: &cachedCompiler{c: fakeKeyedCompiler{code: "again", key: "other"}, pack: pack, esbuild: "v1"}, name: "App.tsx", expected: "again"},
		"no key":          {cc: &cachedCompiler{c: fakeKeyedCompiler{code: "again"}, pack: pack, esbuild: "v1"}, name: "App.tsx", expected: "again"},
		"another esbuild": {cc: &cachedCompiler{c: again, pack: pack, esbuild: "v2"}, name: "App.tsx", expected: "again"},
		"no esbuild":      {cc: &cachedCompiler{c: again, pack: pack}, name: "App.tsx", expected: "again"},
		"no pack":         {cc: &cachedCompiler{c: again, esbuild: "v1"}, name: "App.tsx", expected: "again"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code, err := tt.cc.Compile(t.Context(), tt.name, []byte("source of App.tsx"))

			require.NoError(t, err)
			assert.Equal(t, tt.expected, code)
		})
	}
}

func TestCachedCompiler_Compile_Solid(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	path, _ := wasmtest.Paths(t)
	binary, err := os.ReadFile(path)
	require.NoError(t, err)
	source := []byte(`export const App = (props: { n: number }) => <p>{props.n}</p>;`)
	pack := filepath.Join(t.TempDir(), "app.pack")
	first := &cachedCompiler{c: wasmtest.Helper(t).Production(), pack: pack, esbuild: "v1"}
	compiled, err := first.Compile(ctx, "App.tsx", source)
	require.NoError(t, err)
	first.keep()
	// A closed helper compiles nothing: what it gives, it read from the pack.
	closed := func(binary []byte) wasm.Production {
		h := wasm.New(ctx, binary, "", slog.New(slog.DiscardHandler))
		require.NoError(t, h.Close(ctx))
		return h.Production()
	}
	tests := map[string]struct {
		c       wasm.Production
		name    string
		wantErr bool
	}{
		"same module":    {c: closed(binary), name: "App.tsx"},
		"another module": {c: closed(append(binary[:len(binary):len(binary)], 0)), name: "App.tsx", wantErr: true},
		"another file":   {c: closed(binary), name: "Other.tsx", wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code, err := (&cachedCompiler{c: tt.c, pack: pack, esbuild: "v1"}).Compile(ctx, tt.name, source)

			if tt.wantErr {
				assert.Error(t, err, "nothing kept for it, so the closed helper must compile")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, compiled, code)
		})
	}
}

func TestCachedCompiler_Keep(t *testing.T) {
	tests := map[string]struct {
		second   []string // what the second build compiles
		expected string   // what B.tsx compiles to in the third
	}{
		"nothing compiled keeps the pack": {second: []string{"A.tsx"}, expected: "first"},
		"a new file drops what is unused": {second: []string{"A.tsx", "C.tsx"}, expected: "third"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pack := filepath.Join(t.TempDir(), "app.pack")
			compileAll(t, &cachedCompiler{c: fakeKeyedCompiler{code: "first", key: "k"}, pack: pack, esbuild: "v1"}, "A.tsx", "B.tsx")
			compileAll(t, &cachedCompiler{c: fakeKeyedCompiler{code: "second", key: "k"}, pack: pack, esbuild: "v1"}, tt.second...)

			third := compileAll(t, &cachedCompiler{c: fakeKeyedCompiler{code: "third", key: "k"}, pack: pack, esbuild: "v1"}, "A.tsx", "B.tsx")

			assert.Equal(t, []string{"first", tt.expected}, third)
		})
	}
}

func TestCachedCompiler_Compile_BrokenPack(t *testing.T) {
	dir := t.TempDir()
	whole := filepath.Join(dir, "whole.pack")
	compileAll(t, &cachedCompiler{c: fakeKeyedCompiler{code: "first", key: "k"}, pack: whole, esbuild: "v1"}, "App.tsx")
	data, err := os.ReadFile(whole)
	require.NoError(t, err)
	tests := map[string][]byte{
		"cut short":      data[:len(data)-1],
		"another header": append([]byte("udone compiled 0"), data[len(packHeader)-1:]...),
		"no length":      []byte(packHeader + "abc\nfirst"),
		"empty":          {},
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			pack := filepath.Join(dir, name+".pack")
			require.NoError(t, os.WriteFile(pack, content, 0o644))

			code := compileAll(t, &cachedCompiler{c: fakeKeyedCompiler{code: "again", key: "k"}, pack: pack, esbuild: "v1"}, "App.tsx")

			assert.Equal(t, []string{"again"}, code, "a pack that is not whole is not read")
		})
	}
}

func TestCachedCompiler_Compile_NoCacheKey(t *testing.T) {
	dir := t.TempDir()
	cc := &cachedCompiler{c: fakeCompiler{code: "compiled"}, pack: filepath.Join(dir, "app.pack"), esbuild: "v1"}

	code := compileAll(t, cc, "App.tsx")

	assert.Equal(t, []string{"compiled"}, code)
	kept, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, kept, "what a compiler without a cache key gives is not kept")
}
