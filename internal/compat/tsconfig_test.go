package compat_test

import (
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An import from the root, or from src through @/, is the app's file;
// tsconfig.json's paths are not read.
func TestTsconfig(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"tsconfig.json":   `{"compilerOptions":{"paths":{"@/*":["./src/lib/*"]}}}`,
		"src/util.ts":     `export const x = 1;`,
		"src/lib/util.ts": `export const x = 2;`,
	})
	tests := map[string]struct {
		code, want, file string
	}{
		"from the root":        {code: `import { x } from "/src/util"; console.log(x);`, want: `"./util.ts"`},
		"from src":             {code: `import { x } from "@/util"; console.log(x);`, want: `"./util.ts"`},
		"from src, from below": {code: `import { x } from "@/util"; console.log(x);`, want: `"../util.ts"`, file: "src/lib/a.ts"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.file == "" {
				tt.file = "src/main.ts"
			}

			got, err := compat.Rewrite(compat.NewResolver(app), tt.file, tt.code, false)

			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
		})
	}
}
