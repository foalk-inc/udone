package compat

import (
	"encoding/json"

	"github.com/foalk-inc/udone/internal/tsconfig"
)

// Tsconfig is what esbuild is to take as the tsconfig.json of the app at
// appDir: the aliases of the app's tsconfig.json, which is all udone reads of
// it. What else it says is for the editor.
func Tsconfig(appDir string) string {
	raw, _ := tsconfigRaw(appDir)
	return raw
}

// tsconfigRaw is Tsconfig, and whether it has any alias.
func tsconfigRaw(appDir string) (raw string, aliases bool) {
	// not actionable: udone reports it as each command starts
	paths, _ := tsconfig.Aliases(appDir)
	// not actionable: strings always marshal
	out, _ := json.Marshal(map[string]any{"compilerOptions": map[string]any{"paths": paths}})
	return string(out), len(paths) > 0
}
