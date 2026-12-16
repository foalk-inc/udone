package check_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// client is an editor, as far as the tests need one: it answers what the
// server asks and hands on the rest.
type client struct {
	in   io.Writer // to the server
	out  *bufio.Reader
	next int
}

type message struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
}

func (c *client) send(tb testing.TB, m map[string]any) {
	tb.Helper()
	m["jsonrpc"] = "2.0"
	body, err := json.Marshal(m)
	require.NoError(tb, err)
	_, err = fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n%s", len(body), body)
	require.NoError(tb, err)
}

func (c *client) request(tb testing.TB, method string, params any) int {
	tb.Helper()
	c.next++
	c.send(tb, map[string]any{"id": c.next, "method": method, "params": params})
	return c.next
}

// read returns the next message the server sends that is no request of its
// own: those, such as workspace/configuration, it answers.
func (c *client) read(tb testing.TB) message {
	tb.Helper()
	for {
		length := 0
		for {
			line, err := c.out.ReadString('\n')
			require.NoError(tb, err)
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			if v, ok := strings.CutPrefix(line, "Content-Length: "); ok {
				length, err = strconv.Atoi(v)
				require.NoError(tb, err)
			}
		}
		body := make([]byte, length)
		_, err := io.ReadFull(c.out, body)
		require.NoError(tb, err)
		var m message
		require.NoError(tb, json.Unmarshal(body, &m))
		if m.Method == "" || m.ID == nil {
			return m
		}
		var result any // null, but for the configuration: one null per item
		if m.Method == "workspace/configuration" {
			var p struct{ Items []any }
			require.NoError(tb, json.Unmarshal(m.Params, &p))
			result = make([]any, len(p.Items))
		}
		c.send(tb, map[string]any{"id": m.ID, "result": result})
	}
}

// until reads until want takes a message, and returns it.
func (c *client) until(tb testing.TB, want func(message) bool) message {
	tb.Helper()
	for {
		if m := c.read(tb); want(m) {
			return m
		}
	}
}

func uri(path string) string { return "file:///" + strings.TrimPrefix(filepath.ToSlash(path), "/") }

func TestServe(t *testing.T) {
	tree := apptest.App(t, kit)
	// The last line puts a character of two UTF-16 units, and four bytes,
	// before console.log, as an editor counts the hover's position.
	main := "import { add } from \"kit\";\nconst n: string = add(1, 2);\nconsole.log(n);\nconst s = \"😀\"; console.log(s);\n"
	app := apptest.App(t, map[string]string{"src/main.ts": main})
	c := serve(t, check.Config{AppDir: app, PkgDir: tree, Features: features(t)})
	file := uri(filepath.Join(app, "src", "main.ts"))
	c.open(t, file, main)

	t.Run("the type errors, as check finds them", func(t *testing.T) {
		id := c.request(t, "textDocument/diagnostic", map[string]any{"textDocument": map[string]any{"uri": file}})
		m := c.until(t, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
		var report struct {
			Items []struct {
				Message string
				Range   struct{ Start struct{ Line, Character int } }
			}
		}
		require.NoError(t, json.Unmarshal(m.Result, &report), string(m.Result))
		require.Len(t, report.Items, 1, string(m.Result))
		assert.Equal(t, "Type 'number' is not assignable to type 'string'.", report.Items[0].Message)
		assert.Equal(t, 1, report.Items[0].Range.Start.Line)
	})
	t.Run("a package's types, from the cache", func(t *testing.T) {
		id := c.request(t, "textDocument/hover", map[string]any{
			"textDocument": map[string]any{"uri": file}, "position": map[string]any{"line": 1, "character": 19},
		})
		m := c.until(t, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
		assert.Contains(t, string(m.Result), "add(a: number, b: number): number")
		assert.NotContains(t, string(m.Result), "Baseline", "a package's function is no web feature")
	})
	for name, position := range map[string]map[string]any{
		"a web feature's Baseline, after TypeScript's hover": {"line": 2, "character": 8},
		"positions in UTF-16, as editors count them":         {"line": 3, "character": 24},
	} {
		t.Run(name, func(t *testing.T) {
			id := c.request(t, "textDocument/hover", map[string]any{"textDocument": map[string]any{"uri": file}, "position": position})
			m := c.until(t, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
			var hover struct{ Contents struct{ Value string } }
			require.NoError(t, json.Unmarshal(m.Result, &hover), string(m.Result))
			typescript, baseline, ok := strings.Cut(hover.Contents.Value, "\n\n---\n\n")
			require.True(t, ok, hover.Contents.Value)
			assert.Contains(t, typescript, "log(", "TypeScript's own hover first")
			assert.Contains(t, baseline, "**console.log** · api.console.log")
			assert.Contains(t, baseline, "widely available")
		})
	}

}

// serve starts the server for c's app, as an editor does, and stops it at the
// end of the test, as an editor does when it exits.
func serve(tb testing.TB, conf check.Config) *client {
	tb.Helper()
	serverIn, toServer := io.Pipe()
	fromServer, serverOut := io.Pipe()
	done := make(chan error, 1)
	// Not tb.Context, which ends before the cleanup that ends the server as
	// an editor does.
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		err := check.Serve(ctx, conf, serverIn, serverOut, io.Discard)
		done <- errors.Join(err, serverOut.Close())
	}()
	c := &client{in: toServer, out: bufio.NewReader(fromServer)}
	id := c.request(tb, "initialize", map[string]any{
		"processId": nil,
		"rootUri":   uri(conf.AppDir),
		"capabilities": map[string]any{
			"textDocument": map[string]any{
				"hover":      map[string]any{"contentFormat": []string{"markdown", "plaintext"}},
				"completion": map[string]any{"completionItem": map[string]any{"labelDetailsSupport": true}},
			},
		},
	})
	c.until(tb, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
	c.send(tb, map[string]any{"method": "initialized", "params": map[string]any{}})
	tb.Cleanup(func() {
		defer cancel()
		id := c.request(tb, "shutdown", nil)
		c.until(tb, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
		c.send(tb, map[string]any{"method": "exit"})
		drainErr := make(chan error, 1)
		go func() {
			// What the server still writes, which would otherwise block it.
			_, err := io.Copy(io.Discard, fromServer)
			drainErr <- err
		}()
		select {
		case err := <-done:
			assert.NoError(tb, err)
		case <-time.After(30 * time.Second):
			require.Fail(tb, "the server did not stop at exit")
		}
		assert.NoError(tb, <-drainErr)
	})
	return c
}

// open opens the document at uri, with text, as an editor does.
func (c *client) open(tb testing.TB, uri, text string) {
	tb.Helper()
	language := "typescript"
	if strings.HasSuffix(uri, ".tsx") {
		language = "typescriptreact"
	}
	c.send(tb, map[string]any{"method": "textDocument/didOpen", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "languageId": language, "version": 1, "text": text},
	}})
}

// availability is web-features' data.json with features of each level.
const availability = `{
  "browsers": {
    "chrome": {"name": "Chrome"}, "chrome_android": {"name": "Chrome Android"}, "edge": {"name": "Edge"},
    "firefox": {"name": "Firefox"}, "firefox_android": {"name": "Firefox for Android"},
    "safari": {"name": "Safari"}, "safari_ios": {"name": "Safari on iOS"}
  },
  "features": {
    "view-transitions": {"kind": "feature", "name": "View transitions", "status": {"by_compat_key": {
      "api.Document.startViewTransition": {"baseline": "low", "baseline_low_date": "2025-10-14", "support": {"chrome": "111"}}}}},
    "adopt": {"kind": "feature", "name": "Adopt", "status": {"by_compat_key": {
      "api.Document.adoptNode": {"baseline": false, "support": {"chrome": "1"}}}}},
    "create": {"kind": "feature", "name": "Create", "status": {"by_compat_key": {
      "api.Document.createElement": {"baseline": "high", "baseline_low_date": "2015-07-29", "support": {"chrome": "1"}}}}},
    "clone": {"kind": "feature", "name": "Clone", "status": {"by_compat_key": {
      "api.structuredClone": {"baseline": "low", "baseline_low_date": "2022-03-14", "support": {"chrome": "98"}}}}},
    "idle": {"kind": "feature", "name": "Idle", "status": {"by_compat_key": {
      "api.Window.requestIdleCallback": {"baseline": false, "support": {"chrome": "47"}}}}},
    "at": {"kind": "feature", "name": "At", "status": {"by_compat_key": {
      "javascript.builtins.Array.at": {"baseline": "low", "baseline_low_date": "2022-03-14", "support": {"chrome": "92"}}}}}
  }
}`

func TestServe_Completion(t *testing.T) {
	main := "document.\nexport {};\n"
	app := apptest.App(t, map[string]string{"src/main.ts": main})
	d, err := baseline.Parse([]byte(availability))
	require.NoError(t, err)
	c := serve(t, check.Config{AppDir: app, PkgDir: t.TempDir(), Features: d})
	file := uri(filepath.Join(app, "src", "main.ts"))
	c.open(t, file, main)

	id := c.request(t, "textDocument/completion", map[string]any{
		"textDocument": map[string]any{"uri": file}, "position": map[string]any{"line": 0, "character": 9},
		"context": map[string]any{"triggerKind": 2, "triggerCharacter": "."},
	})
	m := c.until(t, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })

	var list struct {
		Items []struct {
			Label        string
			LabelDetails *struct{ Description string }
		}
	}
	require.NoError(t, json.Unmarshal(m.Result, &list), string(m.Result))
	descriptions := map[string]string{}
	for _, item := range list.Items {
		if item.LabelDetails != nil {
			descriptions[item.Label] = item.LabelDetails.Description
		}
	}
	assert.Equal(t, "Baseline 2025", descriptions["startViewTransition"])
	assert.Equal(t, "Limited availability", descriptions["adoptNode"])
	assert.NotContains(t, descriptions, "createElement", "a feature widely available is left as it is")
}

func TestServe_StyleHover(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"ui/package.json": `{"name":"ui","exports":{"./jsx-runtime":{"types":"./jsx-runtime.d.ts"},"./jsx-dev-runtime":{"types":"./jsx-runtime.d.ts"}}}`,
		"ui/jsx-runtime.d.ts": `export namespace JSX { interface IntrinsicElements { div: { style?: { containerType?: string } } } type Element = unknown }
export declare function jsx(type: unknown, props: unknown): JSX.Element;
export declare function jsxs(type: unknown, props: unknown): JSX.Element;`,
	})
	main := `export const a = <div style={{ containerType: "inline-size" }} />;` + "\n"
	app := apptest.App(t, map[string]string{"src/main.tsx": main})
	c := serve(t, check.Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui", Features: features(t)})
	file := uri(filepath.Join(app, "src", "main.tsx"))
	c.open(t, file, main)
	tests := map[string]struct {
		at         string
		typescript string // what TypeScript's own hover holds, or empty for none
		want       string // the feature's name in the Baseline
	}{
		"a property, after TypeScript's hover":                {at: "containerType", typescript: "containerType", want: "container-type"},
		"a keyword of a value, where TypeScript has no hover": {at: "inline-size", want: "inline-size"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			position := map[string]int{"line": 0, "character": strings.Index(main, tt.at) + 1}

			id := c.request(t, "textDocument/hover", map[string]any{"textDocument": map[string]any{"uri": file}, "position": position})

			m := c.until(t, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
			var hover struct{ Contents struct{ Kind, Value string } }
			require.NoError(t, json.Unmarshal(m.Result, &hover), string(m.Result))
			assert.Equal(t, "markdown", hover.Contents.Kind)
			typescript, baseline, ok := strings.Cut(hover.Contents.Value, "\n\n---\n\n")
			if tt.typescript == "" {
				assert.False(t, ok, hover.Contents.Value)
				baseline = typescript
			} else {
				require.True(t, ok, hover.Contents.Value)
				assert.Contains(t, typescript, tt.typescript)
			}
			assert.Contains(t, baseline, tt.want)
			assert.Contains(t, baseline, "| Chrome |")
		})
	}
}

func TestServe_DocumentHover(t *testing.T) {
	// The emoji, of two UTF-16 units and four bytes, comes before :has, as
	// an editor counts the hover's position.
	const sheet = ".a { display: grid }\n/* 😀 */ .b:has(img) { color: red }\n"
	const page = "<!doctype html>\n<div style=\"container-type: inline-size\"></div>\n<dialog></dialog>\n"
	app := apptest.App(t, map[string]string{"src/main.ts": "export {};\n", "src/style.css": sheet, "index.html": page})
	c := serve(t, check.Config{AppDir: app, PkgDir: t.TempDir(), Features: features(t)})
	sheetURI, pageURI := uri(filepath.Join(app, "src", "style.css")), uri(filepath.Join(app, "index.html"))
	c.open(t, sheetURI, sheet)
	c.open(t, pageURI, page)
	hover := func(tb testing.TB, file string, line, character int) string {
		tb.Helper()
		id := c.request(tb, "textDocument/hover", map[string]any{
			"textDocument": map[string]any{"uri": file},
			"position":     map[string]int{"line": line, "character": character},
		})
		m := c.until(tb, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
		if string(m.Result) == "null" {
			return ""
		}
		var h struct{ Contents struct{ Kind, Value string } }
		require.NoError(tb, json.Unmarshal(m.Result, &h), string(m.Result))
		assert.Equal(tb, "markdown", h.Contents.Kind)
		return h.Contents.Value
	}
	tests := map[string]struct {
		file            string
		line, character int
		want            string // the feature's name, first in the hover, or empty for none
	}{
		"a property":                        {file: sheetURI, line: 0, character: 7, want: "**display**"},
		"just after a keyword of its value": {file: sheetURI, line: 0, character: 18, want: "**display: grid**"},
		"a pseudo-class, after an emoji":    {file: sheetURI, line: 1, character: 12, want: "**:has**"},
		"a class name, no feature":          {file: sheetURI, line: 0, character: 1},
		"a property of a style attribute":   {file: pageURI, line: 1, character: 14, want: "**container-type**"},
		"a keyword of a style attribute":    {file: pageURI, line: 1, character: 32, want: "**container-type: inline-size**"},
		"an element of the page":            {file: pageURI, line: 2, character: 3, want: `**\<dialog\>**`},
		"the page outside its features":     {file: pageURI, line: 1, character: 7},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := hover(t, tt.file, tt.line, tt.character)

			if tt.want == "" {
				assert.Empty(t, got)
				return
			}
			assert.True(t, strings.HasPrefix(got, tt.want), got)
			assert.Contains(t, got, "| Chrome |")
		})
	}
	t.Run("after an edit, the edited text", func(t *testing.T) {
		// "grid" becomes "block", which no feature of the data names.
		c.send(t, map[string]any{"method": "textDocument/didChange", "params": map[string]any{
			"textDocument": map[string]any{"uri": sheetURI, "version": 2},
			"contentChanges": []any{map[string]any{
				"range": map[string]any{"start": map[string]int{"line": 0, "character": 14}, "end": map[string]int{"line": 0, "character": 18}},
				"text":  "block",
			}},
		}})

		assert.Empty(t, hover(t, sheetURI, 0, 16))
		assert.True(t, strings.HasPrefix(hover(t, sheetURI, 0, 7), "**display**"))
	})
	t.Run("no diagnostics for a style sheet", func(t *testing.T) {
		id := c.request(t, "textDocument/diagnostic", map[string]any{"textDocument": map[string]any{"uri": sheetURI}})
		m := c.until(t, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
		assert.JSONEq(t, `{"kind":"full","items":[]}`, string(m.Result))
	})
}

func TestServe_BrowsersLens(t *testing.T) {
	const page = "<!doctype html>\n<script type=\"module\" src=\"/src/main.ts\"></script>\n"
	app := apptest.App(t, map[string]string{
		"src/main.ts":   "fetch(\"/\");\n",
		"src/style.css": ".a:has(img) {}\n",
		"index.html":    page,
	})
	c := serve(t, check.Config{AppDir: app, PkgDir: t.TempDir(), Features: features(t)})
	lens := func(tb testing.TB, file string) string {
		tb.Helper()
		id := c.request(tb, "textDocument/codeLens", map[string]any{"textDocument": map[string]any{"uri": file}})
		m := c.until(tb, func(m message) bool { return string(m.ID) == strconv.Itoa(id) })
		return string(m.Result)
	}
	pageURI, sheetURI := uri(filepath.Join(app, "index.html")), uri(filepath.Join(app, "src", "style.css"))
	c.open(t, pageURI, page)
	c.open(t, sheetURI, ".a:has(img) {}\n")

	t.Run("the page, the browsers the app needs", func(t *testing.T) {
		var got []struct {
			Range   struct{ Start struct{ Line, Character int } }
			Command struct{ Title, Command string }
		}
		require.NoError(t, json.Unmarshal([]byte(lens(t, pageURI)), &got))

		require.Len(t, got, 1)
		assert.Equal(t, "Runs in Chrome 1; not in Chrome Android, Edge, Firefox, Safari", got[0].Command.Title)
		assert.Empty(t, got[0].Command.Command)
		assert.Zero(t, got[0].Range.Start.Line)
	})
	t.Run("a style sheet, none", func(t *testing.T) {
		assert.JSONEq(t, `[]`, lens(t, sheetURI))
	})
}
