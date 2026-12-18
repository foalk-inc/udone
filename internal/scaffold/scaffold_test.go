package scaffold

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWrite(t *testing.T) {
	for _, name := range Templates() {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "app")

			require.NoError(t, Write(dir, name))

			assert.FileExists(t, filepath.Join(dir, "package.json"))
			page, err := os.ReadFile(filepath.Join(dir, "index.html"))
			require.NoError(t, err)
			assert.Contains(t, string(page), "<!-- importmap -->")
			script := regexp.MustCompile(`<script type="module" src="/([^"]+)"`).FindStringSubmatch(string(page))
			require.NotNil(t, script, "the page loads a module")
			assert.FileExists(t, filepath.Join(dir, filepath.FromSlash(script[1])))
		})
	}
}

func TestWrite_Refused(t *testing.T) {
	tests := map[string]struct {
		existing string // a file already in the directory
		template string
		want     string
	}{
		"directory not empty": {existing: "notes.txt", template: "react", want: "is not empty"},
		"unknown template":    {template: "vue", want: `unknown template "vue"; the templates are: lit, preact, react, solid, vanilla`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.existing != "" {
				require.NoError(t, os.WriteFile(filepath.Join(dir, tt.existing), []byte("mine"), 0o644))
			}

			err := Write(dir, tt.template)

			assert.ErrorContains(t, err, tt.want)
			if tt.existing != "" {
				content, err := os.ReadFile(filepath.Join(dir, tt.existing))
				require.NoError(t, err)
				assert.Equal(t, "mine", string(content), "nothing of the user's is overwritten")
			}
		})
	}
}
