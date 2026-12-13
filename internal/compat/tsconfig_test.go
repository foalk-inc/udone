package compat_test

import (
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An import from the root is the app's file; tsconfig.json's paths are not
// read.
func TestTsconfig(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		"src/util.ts":   `export const x = 1;`,
	})
	tests := map[string]struct {
		code, want string
	}{
		"from the root":           {code: `import { x } from "/src/util"; console.log(x);`, want: `"./util.ts"`},
		"an alias, left as it is": {code: `import { x } from "@/util"; console.log(x);`, want: `"@/util"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := compat.Rewrite(app, "src/main.ts", tt.code, false)

			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
		})
	}
}
