package upgrade_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/upgrade"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// release serves files as a release's, and returns its URL.
func release(tb testing.TB, files map[string]string) string {
	tb.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.URL.Path[1:]]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, err := w.Write([]byte(body))
		assert.NoError(tb, err)
	}))
	tb.Cleanup(server.Close)
	return server.URL
}

func sums(name, content string) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(content)), name)
}

// installed writes content as the binary to upgrade.
func installed(tb testing.TB, content string) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "udone")
	require.NoError(tb, os.WriteFile(path, []byte(content), 0o755))
	return path
}

func TestRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	exe := installed(t, "old")
	url := release(t, map[string]string{"SHA256SUMS": sums("udone-x", "new"), "udone-x": "new"})

	replaced, err := upgrade.Run(ctx, upgrade.Options{Release: url, Asset: "udone-x", Executable: exe})

	require.NoError(t, err)
	assert.True(t, replaced)
	got, err := os.ReadFile(exe)
	require.NoError(t, err)
	assert.Equal(t, "new", string(got))
	leftover, err := filepath.Glob(exe + ".*.new")
	require.NoError(t, err)
	assert.Empty(t, leftover)
}

func TestRun_AlreadyThatBinary(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	exe := installed(t, "new")
	// No binary to download: it must not be asked for.
	url := release(t, map[string]string{"SHA256SUMS": sums("udone-x", "new")})

	replaced, err := upgrade.Run(ctx, upgrade.Options{Release: url, Asset: "udone-x", Executable: exe})

	require.NoError(t, err)
	assert.False(t, replaced)
}

// What earlier upgrades moved aside, on Windows, goes at the next, as far as
// it can: one still running cannot go, and stops nothing.
func TestRun_RemovesTheOldBinaries(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	exe := installed(t, "old")
	require.NoError(t, os.WriteFile(exe+".old", []byte("0.5.0's name"), 0o755))
	require.NoError(t, os.WriteFile(exe+".123.old", []byte("aside"), 0o755))
	// A directory with a file in it cannot be removed, as a running program
	// cannot on Windows.
	require.NoError(t, os.MkdirAll(filepath.Join(exe+".7.old", "in"), 0o755))
	require.NoError(t, os.WriteFile(exe+"ls.old", []byte("another binary's"), 0o755))
	url := release(t, map[string]string{"SHA256SUMS": sums("udone-x", "new"), "udone-x": "new"})

	replaced, err := upgrade.Run(ctx, upgrade.Options{Release: url, Asset: "udone-x", Executable: exe})

	require.NoError(t, err)
	assert.True(t, replaced)
	assert.NoFileExists(t, exe+".old")
	assert.NoFileExists(t, exe+".123.old")
	assert.DirExists(t, exe+".7.old")
	assert.FileExists(t, exe+"ls.old")
}

func TestRun_Refused(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		want  string
	}{
		"not the binary the sums name": {
			files: map[string]string{"SHA256SUMS": sums("udone-x", "new"), "udone-x": "tampered"},
			want:  "checksum mismatch",
		},
		"no binary for this system": {
			files: map[string]string{"SHA256SUMS": sums("udone-y", "new")},
			want:  "no entry for udone-x",
		},
		"no such release": {files: map[string]string{}, want: "404"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			exe := installed(t, "old")

			replaced, err := upgrade.Run(ctx, upgrade.Options{Release: release(t, tt.files), Asset: "udone-x", Executable: exe})

			assert.ErrorContains(t, err, tt.want)
			assert.False(t, replaced)
			got, err := os.ReadFile(exe)
			require.NoError(t, err)
			assert.Equal(t, "old", string(got))
			leftover, err := filepath.Glob(exe + ".*.new")
			require.NoError(t, err)
			assert.Empty(t, leftover)
		})
	}
}

func TestRelease(t *testing.T) {
	assert.Equal(t, "https://github.com/udone-dev/udone/releases/latest/download", upgrade.Release(""))
	assert.Equal(t, "https://github.com/udone-dev/udone/releases/download/v0.2.0", upgrade.Release("0.2.0"))
	assert.Equal(t, "https://github.com/udone-dev/udone/releases/download/v0.2.0", upgrade.Release("v0.2.0"))
}

func TestDownload_Install(t *testing.T) {
	tests := map[string]struct {
		files   map[string]string
		wantErr string
	}{
		"checked": {files: map[string]string{"SHA256SUMS": sums("udonels-x", "ls"), "udonels-x": "ls"}},
		"altered": {
			files:   map[string]string{"SHA256SUMS": sums("udonels-x", "ls"), "udonels-x": "not ls"},
			wantErr: "checksum mismatch for udonels-x",
		},
		"not in the release": {files: map[string]string{"SHA256SUMS": sums("udone-x", "udone")}, wantErr: "no entry for udonels-x"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			file := filepath.Join(t.TempDir(), "udonels", "1.0.0", "udonels")

			binary, err := upgrade.Download(ctx, release(t, tt.files), "udonels-x")

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				assert.Nil(t, binary, "nothing that does not check")
				return
			}
			require.NoError(t, err)
			require.NoError(t, upgrade.Install(file, binary))
			got, err := os.ReadFile(file)
			require.NoError(t, err)
			assert.Equal(t, "ls", string(got))
		})
	}
}
