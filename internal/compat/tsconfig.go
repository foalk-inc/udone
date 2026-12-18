package compat

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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

// experimentalDecorators matches the option turned on, once comments are out.
var experimentalDecorators = regexp.MustCompile(`"experimentalDecorators"\s*:\s*true\b`)

// ExperimentalDecorators reports whether the app's tsconfig.json turns on
// experimentalDecorators, as create-vite's Lit template does. udone compiles
// decorators as TC39 has them and reads no tsconfig.json, so such an app is
// told what to change. An unreadable tsconfig.json is none: this is a hint.
func ExperimentalDecorators(appDir string) bool {
	content, err := os.ReadFile(filepath.Join(appDir, "tsconfig.json"))
	return err == nil && experimentalDecorators.Match(withoutComments(content))
}

// withoutComments is the JSON with comments, as tsconfig.json may have, with
// its comments taken out. A string keeps what looks like one.
func withoutComments(content []byte) []byte {
	var out []byte
	for i := 0; i < len(content); i++ {
		switch {
		case content[i] == '"':
			end := i + 1
			for end < len(content) && content[end] != '"' {
				if content[end] == '\\' {
					end++
				}
				end++
			}
			end = min(end+1, len(content))
			out = append(out, content[i:end]...)
			i = end - 1
		case bytes.HasPrefix(content[i:], []byte("//")):
			next := bytes.IndexByte(content[i:], '\n')
			if next < 0 {
				return out
			}
			i += next - 1
		case bytes.HasPrefix(content[i:], []byte("/*")):
			end := bytes.Index(content[i+2:], []byte("*/"))
			if end < 0 {
				return out
			}
			i += 2 + end + 1
		default:
			out = append(out, content[i])
		}
	}
	return out
}
