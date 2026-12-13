package compat

import (
	"encoding/json"
	"path/filepath"
)

// Tsconfig is the tsconfig.json esbuild is to take for the app at appDir:
// an import that starts with / starts at the app's root, as the browser
// takes it from the page. udone reads no tsconfig.json of the app's.
func Tsconfig(appDir string) string {
	root := filepath.ToSlash(appDir)
	out, err := json.Marshal(map[string]any{"compilerOptions": map[string]any{"paths": map[string][]string{"/*": {root + "/*"}}}})
	if err != nil {
		panic(err) // strings always marshal
	}
	return string(out)
}
