package build

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/viteenv"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuild_ViteEnv(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	files := map[string]string{
		"index.html":      testPage,
		".env":            "VITE_API=https://a.example\n",
		".env.production": "VITE_API=https://prod.example\n",
		"src/main.tsx":    `import "greet"; console.log(import.meta.env.VITE_API, import.meta.env.PROD, import.meta.env.VITE_MISSING ?? "none");`,
		"src/plain.js":    `console.log(import.meta.env.MODE);`,
	}
	run := func(tb testing.TB, plugins []string) (string, []string, error) {
		tb.Helper()
		app := testBuildApp(tb, files)
		recordPath := filepath.Join(app, "js.importmap.json")
		made, err := importmap.Read(recordPath)
		require.NoError(tb, err)
		made.Plugins = plugins
		_, err = importmap.Write(recordPath, &made)
		require.NoError(tb, err)
		out := filepath.Join(app, "dist")
		warnings, err := Build(ctx, wasmtest.Helper(tb).Production(), nil, app, out, packageTree(tb, app, nil), "", made.Lock, plugins)
		return out, warnings, err
	}

	t.Run("with the plugin", func(t *testing.T) {
		out, warnings, err := run(t, []string{viteenv.Plugin})

		require.NoError(t, err)
		assert.Equal(t, []string{"src/main.tsx reads import.meta.env.VITE_MISSING, which has no value; it is undefined in this build"}, warnings)
		_, main := readHashed(t, out, "src/main.js")
		assert.Contains(t, main, `"https://prod.example"`)
		assert.NotContains(t, main, "import.meta.env")
		plain, err := os.ReadFile(filepath.Join(out, "src", "plain.js"))
		require.NoError(t, err)
		assert.Contains(t, string(plain), `"production"`, "a plain module, copied, gets it too")
	})

	t.Run("without it", func(t *testing.T) {
		_, _, err := run(t, nil)

		assert.ErrorContains(t, err, `src/main.tsx reads import.meta.env, which a browser does not have; add "vite-env"`)
	})
}
