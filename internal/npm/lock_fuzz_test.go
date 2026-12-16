package npm

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The fuzz targets hold the Go answers to the resolver's on inputs no one
// wrote down. go test runs only their seeds; .github/workflows/fuzz.yml
// fuzzes them.

// FuzzNormalizeRange_AsResolver checks each range normalizeRange takes
// against how the resolver writes it in the lock it makes.
func FuzzNormalizeRange_AsResolver(f *testing.F) {
	for _, r := range []string{
		"", "*", "x", "1", "^1", "~1", "1.x", "1.2", "^1.2", "~1.2", "1.2.x", "^1.x", "~1.x", "1.2.*",
		"1.2.3", "^1.2.3", "~1.2.3", "^1.0.0", "~1.0.0", "^1.2.0", "~1.2.0", "1.0.0", "^10.4.0", "~10.4.2",
		"0", "^0", "~0", "0.2", "^0.2", "~0.2", "^0.2.0", "^0.2.5", "~0.2.5", "0.2.5",
		"0.0", "^0.0", "~0.0", "^0.0.3", "~0.0.3", "^0.0.0", "~0.0.0", "0.0.0", "2.x.x", "^2.x",
	} {
		f.Add(r)
	}
	f.Fuzz(func(t *testing.T, r string) {
		normalized, ok := normalizeRange(r)
		if !ok {
			return // the resolver answers
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first call may compile the WASM
		defer cancel()
		// The registry has one version, the lowest the range takes.
		registry := map[string]any{"p": packument("p", map[string]map[string]any{lowest(r): {}})}

		made := ask(t, ctx, map[string]any{"reqs": []string{"p@" + r}, "packuments": registry})

		var lock lockFile
		require.NoError(t, json.Unmarshal([]byte(made.Lock), &lock))
		require.Len(t, lock.Specifiers, 1)
		for key := range lock.Specifiers {
			assert.Equal(t, key, "npm:p@"+normalized)
		}
	})
}

// lowest is the lowest version a range rangeForm takes allows: its numbers,
// with 0 for those missing or x.
func lowest(r string) string {
	parts := strings.Split(strings.TrimLeft(r, "^~"), ".")
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	for i, p := range parts {
		if !number.MatchString(p) {
			parts[i] = "0"
		}
	}
	return strings.Join(parts, ".")
}

var number = regexp.MustCompile(`^[0-9]+$`)

// FuzzLockAnswer_AsResolver checks that a lock lockAnswer answers is one the
// resolver answers the same way. reqs are separated by newlines.
func FuzzLockAnswer_AsResolver(f *testing.F) {
	for _, dir := range []string{"demos/react", "examples/preact", "examples/solid", "site"} {
		manifest, err := os.ReadFile(filepath.Join("..", "..", dir, "package.json"))
		require.NoError(f, err)
		declared, err := ParseManifest(manifest)
		require.NoError(f, err)
		lock, err := os.ReadFile(filepath.Join("..", "..", dir, "js.lock"))
		require.NoError(f, err)
		f.Add(strings.Join(declared.Reqs(), "\n"), strings.ReplaceAll(string(lock), "\r\n", "\n"))
	}
	f.Fuzz(func(t *testing.T, reqs, lock string) {
		list := strings.Split(reqs, "\n")
		packages, written, ok := lockAnswer(list, []byte(lock), Public.JSR)
		if !ok {
			return // the resolver answers
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
		defer cancel()

		want := frozen(t, ctx, list, lock)

		assert.Equal(t, want.Packages, packages)
		assert.Equal(t, want.Lock, string(written))
	})
}
