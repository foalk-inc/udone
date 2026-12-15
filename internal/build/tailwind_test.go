package build

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeStyles stands in for Tailwind.
type fakeStyles struct{}

var _ styleCompiler = fakeStyles{}

func (fakeStyles) Compile(_ context.Context, file string, minify bool) ([]byte, error) {
	if !minify {
		return []byte("/* not minified */"), nil
	}
	return []byte("/* tailwind of " + file + " */"), nil
}

func TestBuild_Tailwind(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":    testPage,
		"src/main.tsx":  `import "greet";`,
		"src/style.css": `@import "tailwindcss";`,
		"src/index.css": `@import "./style.css";`,
		"src/plain.css": `p { color: red }`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), fakeStyles{}, app, out, importmap.LockID([]byte(testLock)), nil))

	compiled, err := os.ReadFile(filepath.Join(out, "src", "style.css"))
	require.NoError(t, err)
	assert.Equal(t, "/* tailwind of src/style.css */", string(compiled))
	importing, err := os.ReadFile(filepath.Join(out, "src", "index.css"))
	require.NoError(t, err)
	assert.Equal(t, "/* tailwind of src/index.css */", string(importing), "a sheet that reaches Tailwind through its own @import")
	plain, err := os.ReadFile(filepath.Join(out, "src", "plain.css"))
	require.NoError(t, err)
	assert.Equal(t, "p{color:red}\n", string(plain))
}

// Without the plugin the page would be served unstyled with nothing said.
func TestBuild_TailwindWithoutThePlugin(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":    testPage,
		"src/main.tsx":  `import "greet";`,
		"src/style.css": `@import "tailwindcss";`,
	})

	err := build(t, ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), importmap.LockID([]byte(testLock)), nil)

	assert.ErrorContains(t, err, `add "tailwind" to udone.plugins`)
}
