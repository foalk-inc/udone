package compat

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// On Windows, t.TempDir() may be named in the 8.3 short form, which Real must
// keep as it is: filepath.EvalSymlinks would not. Elsewhere the two agree;
// on macOS t.TempDir() is under /var, a link to /private/var.
func TestReal_KeepsSpelling(t *testing.T) {
	dir := t.TempDir()
	want, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	if runtime.GOOS == "windows" {
		want = filepath.Clean(dir)
	}

	assert.Equal(t, want, Real(dir))
}

func TestReal_FollowsLinks(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Skip("cannot make a link here:", err)
	}
	target := Real(dir) // t.TempDir() itself may be reached through a link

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
