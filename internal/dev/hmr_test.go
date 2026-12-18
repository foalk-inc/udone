package dev

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/viteenv"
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

// A style sheet that Tailwind watches is reported when it is ready, but an
// error in it, such as a CSS module that uses Tailwind, is reported at once:
// there is nothing for Tailwind to build.
func TestServer_Watch_TrackedSheetError(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o755))
	file := filepath.Join(dir, "src", "card.module.css")
	require.NoError(t, os.WriteFile(file, []byte(`.title { color: green }`), 0o644))
	log := slog.New(slog.DiscardHandler)
	s := &server{dir: dir, app: os.DirFS(dir), log: log, imports: &mapping{}, clients: &hub{log: log, conns: map[*websocket.Conn]bool{}}}
	s.sheets = testSheets(ctx, &fakeStyles{}, nil)
	defer s.sheets.wait()
	pages := httptest.NewServer(s.clients)
	defer pages.Close()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(pages.URL, "http"), nil)
	require.NoError(t, err)
	defer func() { _ = conn.CloseNow() }() // not actionable: the test is over
	require.Eventually(t, func() bool {
		s.clients.mu.Lock()
		defer s.clients.mu.Unlock()
		return len(s.clients.conns) == 1
	}, 5*time.Second, 10*time.Millisecond)
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		s.watch(ctx)
	}()
	defer func() { cancel(); <-watched }()

	sent := make(chan message, 1)
	go func() {
		var m message
		if wsjson.Read(ctx, conn, &m) == nil {
			sent <- m
		}
	}()

	// The watch first notes the files as they are, so an edit made before
	// that is no change: it is made again, a little longer each time, until
	// the page is told.
	var m message
	for edit := ""; m.Type == ""; edit += " " {
		require.NoError(t, os.WriteFile(file, []byte(`@import "tailwindcss"; .title {}`+edit), 0o644))
		select {
		case m = <-sent:
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			require.Fail(t, "the page was not told")
		}
	}

	assert.Equal(t, "error", m.Type)
	assert.Contains(t, m.Message, "a CSS module that uses Tailwind is not supported")
}

// An edit to an env file reloads the page with the vite-env plugin, which
// reads it, and tells the page nothing without.
func TestServer_Watch_EnvFile(t *testing.T) {
	tests := map[string]struct {
		plugins []string
		want    string
	}{
		"with vite-env": {plugins: []string{viteenv.Plugin}, want: "reload"},
		"without":       {want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o755))
			env := filepath.Join(dir, ".env")
			require.NoError(t, os.WriteFile(env, []byte("VITE_A=1"), 0o644))
			log := slog.New(slog.DiscardHandler)
			s := &server{dir: dir, app: os.DirFS(dir), log: log, plugins: tt.plugins, imports: &mapping{}, clients: &hub{log: log, conns: map[*websocket.Conn]bool{}}}
			pages := httptest.NewServer(s.clients)
			defer pages.Close()
			conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(pages.URL, "http"), nil)
			require.NoError(t, err)
			defer func() { _ = conn.CloseNow() }() // not actionable: the test is over
			require.Eventually(t, func() bool {
				s.clients.mu.Lock()
				defer s.clients.mu.Unlock()
				return len(s.clients.conns) == 1
			}, 5*time.Second, 10*time.Millisecond)
			watched := make(chan struct{})
			go func() {
				defer close(watched)
				s.watch(ctx)
			}()
			defer func() { cancel(); <-watched }()
			sent := make(chan message, 1)
			go func() {
				var m message
				if wsjson.Read(ctx, conn, &m) == nil {
					sent <- m
				}
			}()

			// The watch first notes the files as they are, so an edit made
			// before that is no change: it is made again, a little longer each
			// time, for longer than a scan takes to come.
			var m message
			for edit, deadline := "", time.Now().Add(pollSlow+time.Second); m.Type == "" && time.Now().Before(deadline); edit += "1" {
				require.NoError(t, os.WriteFile(env, []byte("VITE_A=2"+edit), 0o644))
				select {
				case m = <-sent:
				case <-time.After(200 * time.Millisecond):
				}
			}

			assert.Equal(t, tt.want, m.Type)
		})
	}
}
