package compat

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCSSModule(t *testing.T) {
	app := t.TempDir()
	for name, content := range map[string]string{
		"src/a/card.module.css": `@import "./base.css"; .title { background: url(./bg.png) } .big { composes: title; } :global(.keep) {}`,
		"src/b/card.module.css": `.title {}`,
	} {
		file := filepath.Join(app, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}

	css, classes, err := CSSModule(app, "src/a/card.module.css", false)
	require.NoError(t, err)
	_, other, err := CSSModule(app, "src/b/card.module.css", false)
	require.NoError(t, err)

	assert.Regexp(t, `\.card_[0-9a-f]{8}_title \{`, css)
	assert.Contains(t, css, `@import "./base.css";`, "what the sheet imports stays for the browser")
	assert.Contains(t, css, `url(./bg.png)`, "what the sheet refers to stays as written")
	assert.Contains(t, css, `.keep`, "a global name is kept")
	assert.Regexp(t, `title: "card_[0-9a-f]{8}_title"`, classes)
	assert.Regexp(t, `big: "card_[0-9a-f]{8}_title card_[0-9a-f]{8}_big"`, classes)
	assert.Contains(t, classes, "export {")
	assert.NotEqual(t, classes, other, "two files of one name keep their classes apart")
}

func TestCSSModule_ComposesFromAnotherFile(t *testing.T) {
	app := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "card.module.css"), []byte(`.a { composes: b from "./other.module.css"; }`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "other.module.css"), []byte(`.b {}`), 0o644))

	_, _, err := CSSModule(app, "src/card.module.css", false)

	assert.ErrorContains(t, err, "src/card.module.css: composes from another file is not supported")
}
