package build

import (
	"context"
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
		"src/main.tsx":  `import "greet"; import "./index.css"; import "./plain.css";`,
		"src/style.css": `@import "tailwindcss";`,
		"src/index.css": `@import "./style.css";`,
		"src/plain.css": `p { color: red }`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(t, ctx, wasmtest.Helper(t).Production(), fakeStyles{}, app, out, importmap.LockID([]byte(testLock)), nil))

	_, compiled := readHashed(t, out, "src/style.css")
	assert.Equal(t, "/* tailwind of src/style.css */", compiled)
	_, importing := readHashed(t, out, "src/index.css")
	assert.Equal(t, "/* tailwind of src/index.css */", importing, "a sheet that reaches Tailwind through its own @import")
	_, plain := readHashed(t, out, "src/plain.css")
	assert.Equal(t, "p{color:red}\n", plain)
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
