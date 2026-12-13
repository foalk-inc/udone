package compat

import (
	"encoding/json"
	"maps"

	"github.com/foalk-inc/udone/internal/localpkg"
	"github.com/foalk-inc/udone/internal/tsconfig"
)

// Tsconfig is what esbuild is to take as the tsconfig.json of the app at
// appDir: its aliases, as Aliases has them, which is all udone reads of it.
// What else it says is for the editor.
func Tsconfig(appDir string) string {
	raw, _ := tsconfigRaw(appDir)
	return raw
}

// Aliases are those of the app's tsconfig.json, with absolute targets, and
// the names and subpaths of its local packages, mapped to the files they
// export. An alias of tsconfig.json comes first. Local packages udone cannot
// read give none; whoever reads them says what is wrong.
func Aliases(appDir string) map[string][]string {
	paths := map[string][]string{}
	packages, _ := localpkg.Read(appDir)
	for _, p := range packages {
		maps.Copy(paths, p.Aliases)
	}
	maps.Copy(paths, tsconfig.Aliases(appDir))
	if len(paths) == 0 {
		return nil
	}
	return paths
}

// tsconfigRaw is Tsconfig, and whether it has any alias.
func tsconfigRaw(appDir string) (raw string, aliases bool) {
	paths := Aliases(appDir)
	// not actionable: strings always marshal
	out, _ := json.Marshal(map[string]any{"compilerOptions": map[string]any{"paths": paths}})
	return string(out), len(paths) > 0
}
