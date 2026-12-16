package compat

import (
	"encoding/json"
	"path/filepath"
)

// Tsconfig is the tsconfig.json esbuild is to take for the app at appDir,
// with Paths. udone reads no tsconfig.json of the app's.
func Tsconfig(appDir string) string {
	out, err := json.Marshal(map[string]any{"compilerOptions": map[string]any{"paths": Paths(appDir)}})
	if err != nil {
		panic(err) // strings always marshal
	}
	return string(out)
}

// Paths are where the app's imports that name no file relative to the module
// lead, as tsconfig.json's paths: one that starts with / starts at the app's
// root, as the browser takes it from the page, and one that starts with @/
// starts at src, as shadcn/ui, Next.js and most apps an AI writes have it.
func Paths(appDir string) map[string][]string {
	root := filepath.ToSlash(appDir)
	return map[string][]string{"/*": {root + "/*"}, "@/*": {root + "/src/*"}}
}
