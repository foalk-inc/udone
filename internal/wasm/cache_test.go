package wasm

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelper_machineCodeCached(t *testing.T) {
	validEntry := strings.Repeat("a", 64)
	otherID := strings.Repeat("b", 64)
	touch := func(t *testing.T, name string) {
		t.Helper()
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
		require.NoError(t, os.WriteFile(name, nil, 0o644))
	}

	tests := map[string]struct {
		setup func(t *testing.T, h *Helper)
		want  bool
	}{
		"empty cacheDir": {
			setup: func(_ *testing.T, h *Helper) { h.cacheDir = "" },
		},
		"missing cacheDir": {
			setup: func(t *testing.T, h *Helper) { h.cacheDir = filepath.Join(t.TempDir(), "missing") },
		},
		"empty wazero cache dir": {
			setup: func(t *testing.T, h *Helper) { require.NoError(t, os.MkdirAll(h.wazeroCacheDir(), 0o755)) },
		},
		"only tmp file in wazero cache dir": {
			setup: func(t *testing.T, h *Helper) { touch(t, filepath.Join(h.wazeroCacheDir(), validEntry+".123.tmp")) },
		},
		"stale marker without wazero entry": {
			setup: func(t *testing.T, h *Helper) { touch(t, h.cachedMark()) },
		},
		"entry only in different wazero version or arch dir": {
			setup: func(t *testing.T, h *Helper) {
				touch(t, filepath.Join(h.cacheDir, "wazero-v0.0.0-amd64-linux", validEntry))
			},
		},
		"valid entry with matching marker": {
			setup: func(t *testing.T, h *Helper) {
				touch(t, filepath.Join(h.wazeroCacheDir(), validEntry))
				touch(t, h.cachedMark())
			},
			want: true,
		},
		"valid entry without any marker": {
			setup: func(t *testing.T, h *Helper) { touch(t, filepath.Join(h.wazeroCacheDir(), validEntry)) },
			want:  true,
		},
		"valid entry with only another module marker": {
			setup: func(t *testing.T, h *Helper) {
				touch(t, filepath.Join(h.wazeroCacheDir(), validEntry))
				touch(t, filepath.Join(h.cacheDir, otherID+".cached"))
			},
		},
		"valid entry with both other and own markers": {
			setup: func(t *testing.T, h *Helper) {
				touch(t, filepath.Join(h.wazeroCacheDir(), validEntry))
				touch(t, filepath.Join(h.cacheDir, otherID+".cached"))
				touch(t, h.cachedMark())
			},
			want: true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := New(t.Context(), []byte("wasm"), t.TempDir(), slog.New(slog.DiscardHandler))
			tt.setup(t, h)
			assert.Equal(t, tt.want, h.machineCodeCached())
		})
	}
}
