package dev

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_Change(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	h := wasmtest.Helper(t)

	tests := map[string]struct {
		file    string
		content string
		want    string
	}{
		"component is swapped":              {file: "src/A.tsx", content: `export default function A() { return <p>a</p>; }`, want: "update"},
		"module without components reloads": {file: "src/a.tsx", content: `export const a = 1;`, want: "reload"},
		"syntax error is shown":             {file: "src/A.tsx", content: `export default function A() { return <p></q>; }`, want: "error"},
		"jsx component is swapped":          {file: "src/A.jsx", content: `export default function A() { return <p>a</p>; }`, want: "update"},
		"ts module reloads":                 {file: "src/a.ts", content: `export const a: number = 1;`, want: "reload"},
		"ts syntax error is shown":          {file: "src/a.ts", content: `export const a: = 1;`, want: "error"},
		"plain js reloads":                  {file: "src/a.js", content: `export const a = 1;`, want: "reload"},
		"style sheet is swapped":            {file: "src/a.css", content: `p { color: red }`, want: "css"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{c: h, app: fstest.MapFS{tt.file: {Data: []byte(tt.content)}}, log: slog.New(slog.DiscardHandler)}

			got, code, read := s.change(ctx, tt.file)

			assert.Equal(t, tt.want, got.Type, got.Message)
			// The walk of the import map reads the module as compiled.
			assert.Equal(t, tt.want == "update" || tt.want == "reload", read)
			if read {
				assert.NotEmpty(t, code)
			}
		})
	}
}

func TestWithHotContext(t *testing.T) {
	tests := map[string]struct {
		code string
		want string
	}{
		"no HMR code is left alone": {
			code: `export const a = 1;`,
			want: `export const a = 1;`,
		},
		"HMR code gets a context": {
			code: `import.meta.hot.accept();`,
			want: `import { createHotContext as __udoneHot } from "/@udone/client";` +
				`import.meta.hot = __udoneHot("/src/a.tsx");import.meta.hot.accept();`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, withHotContext("/src/a.tsx", tt.code))
		})
	}
}

// An edit to a CSS module swaps its sheet, unless the classes it gives
// changed, which the module that imports it has.
func TestServer_Change_CSSModule(t *testing.T) {
	tests := map[string]struct {
		served bool
		edited string
		want   string
	}{
		"same classes are swapped":   {served: true, edited: `.title { color: red }`, want: "css"},
		"a new class reloads":        {served: true, edited: `.title {} .more {}`, want: "reload"},
		"one the page has not had":   {edited: `.title {} .more {}`, want: "css"},
		"composes from a file fails": {edited: `.title { composes: a from "./b.module.css"; }`, want: "error"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o755))
			file := filepath.Join(dir, "src", "card.module.css")
			require.NoError(t, os.WriteFile(file, []byte(`.title { color: green }`), 0o644))
			s := &server{dir: dir, app: os.DirFS(dir), log: slog.New(slog.DiscardHandler)}
			if tt.served {
				_, _, err := s.cssModule("src/card.module.css")
				require.NoError(t, err)
			}
			require.NoError(t, os.WriteFile(file, []byte(tt.edited), 0o644))

			got, _, read := s.change(t.Context(), "src/card.module.css")

			assert.Equal(t, tt.want, got.Type, got.Message)
			assert.False(t, read)
		})
	}
}
