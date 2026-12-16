package compat

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// On Windows, t.TempDir() may be named in the 8.3 short form, which Real must
// keep as it is: filepath.EvalSymlinks would not.
func TestReal_KeepsSpelling(t *testing.T) {
	dir := t.TempDir()

	assert.Equal(t, filepath.Clean(dir), Real(dir))
}

func TestReal_FollowsLinks(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("cannot make a link here:", err)
	}

	tests := map[string]struct {
		path string
		want string
	}{
		"the link":             {path: link, want: target},
		"a file in the link":   {path: filepath.Join(link, "a.ts"), want: filepath.Join(target, "a.ts")},
		"a file not there yet": {path: filepath.Join(link, "new", "a.ts"), want: filepath.Join(target, "new", "a.ts")},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, Real(tt.path))
		})
	}
}

func TestReal_Empty(t *testing.T) {
	require.Equal(t, "", Real(""))
}
