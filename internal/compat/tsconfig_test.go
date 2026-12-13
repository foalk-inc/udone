package compat_test

import (
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The aliases are those of the app's tsconfig.json, as TypeScript reads them.
func TestTsconfig_Aliases(t *testing.T) {
	tests := map[string]map[string]string{
		"tsconfig.json": {
			"tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		},
		"with comments and trailing commas, beside the one udone writes": {
			"tsconfig.json": "{\n  // the editor's options\n  \"extends\": \"./base.json\",\n  \"compilerOptions\": { /* aliases */ \"paths\": { \"@/*\": [\"./src/*\",], }, },\n}",
		},
		"relative to a baseUrl": {
			"tsconfig.json": `{"compilerOptions":{"baseUrl":"./src","paths":{"@/*":["*"]}}}`,
		},
		"in a file it extends": {
			"tsconfig.json":    `{"extends":"./config/base.json"}`,
			"config/base.json": `{"compilerOptions":{"paths":{"@/*":["../src/*"]}}}`,
		},
		"in the project it references for src, as Vite's templates write it": {
			"tsconfig.json":      `{"files":[],"references":[{"path":"./tsconfig.app.json"},{"path":"./tsconfig.node.json"}]}`,
			"tsconfig.app.json":  `{"compilerOptions":{"paths":{"@/*":["./src/*"]}},"include":["src"]}`,
			"tsconfig.node.json": `{"include":["vite.config.ts"]}`,
		},
	}
	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			files["src/util.ts"] = `export const x = 1;`
			app := apptest.App(t, files)

			got, err := compat.Rewrite(app, "src/main.ts", `import { x } from "@/util"; console.log(x);`, false)

			require.NoError(t, err)
			assert.Contains(t, got, `"./util.ts"`)
		})
	}
}

// Without a tsconfig.json, an app has no aliases.
func TestTsconfig_None(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"package.json": `{"udone":{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}}`,
		"src/util.ts":  `export const x = 1;`,
	})

	got, err := compat.Rewrite(app, "src/main.ts", `import { x } from "@/util"; console.log(x);`, false)

	require.NoError(t, err)
	assert.Contains(t, got, `"@/util"`)
}
