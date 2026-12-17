package testrun

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/browser"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeBrowser answers /json/version as Chrome does, naming the host it
// listens at, and takes a CDP connection at /devtools/browser/1 that answers
// every command. Its pages load nothing: Page.navigate answers with navigateError.
// Before it answers a command, it sends the events of the page that sent
// names for the command's method.
type fakeBrowser struct {
	server        *httptest.Server
	navigateError string
	sent          map[string][]json.RawMessage // by method
}

func newFakeBrowser(t *testing.T) *fakeBrowser {
	t.Helper()
	f := &fakeBrowser{}
	mux := http.NewServeMux()
	mux.HandleFunc("/json/version", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"Browser":"HeadlessChrome/159.0.8154.59","webSocketDebuggerUrl":"ws://0.0.0.0:9222/devtools/browser/1"}`))
	})
	mux.HandleFunc("/devtools/browser/1", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		for {
			var call struct {
				ID     int64  `json:"id"`
				Method string `json:"method"`
			}
			if wsjson.Read(r.Context(), conn, &call) != nil {
				return
			}
			result := map[string]any{"product": "HeadlessChrome/159.0.8154.59", "sessionId": "1"}
			if call.Method == "Page.navigate" && f.navigateError != "" {
				result = map[string]any{"frameId": "1", "errorText": f.navigateError}
			}
			for _, event := range f.sent[call.Method] {
				if wsjson.Write(r.Context(), conn, event) != nil {
					return
				}
			}
			if wsjson.Write(r.Context(), conn, map[string]any{"id": call.ID, "result": result}) != nil {
				return
			}
		}
	})
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

// TestRequestFailures_Settle hears a request fail that the page tells of
// only just before it answers: a test whose module did not load ends, over
// udone's own socket, before the browser says why.
func TestRequestFailures_Settle(t *testing.T) {
	f := newFakeBrowser(t)
	f.sent = map[string][]json.RawMessage{"Runtime.evaluate": {
		json.RawMessage(`{"method":"Network.requestWillBeSent","sessionId":"1","params":{"requestId":"7","request":{"url":"http://127.0.0.1:1/gone.js"}}}`),
		json.RawMessage(`{"method":"Network.loadingFailed","sessionId":"1","params":{"requestId":"7","errorText":"net::ERR_UNSAFE_PORT"}}`),
	}}
	u, err := browser.ParseEndpoint(f.server.URL)
	require.NoError(t, err)
	b, err := browser.Launch(t.Context(), browser.Options{Endpoint: u})
	require.NoError(t, err)
	defer func() { assert.NoError(t, b.Stop()) }()
	var failed []string
	page, err := b.Open(t.Context(), "http://127.0.0.1:1/page", "", requestFailures(func(request string) { failed = append(failed, request) }))
	require.NoError(t, err)
	defer func() { assert.NoError(t, page.Close()) }()

	err = page.Eval(t.Context(), "0", nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"http://127.0.0.1:1/gone.js: net::ERR_UNSAFE_PORT"}, failed)
}

// TestRun_Unreached runs with a browser whose pages never reach udone's
// test server, as one in another container: the run stops at once, saying
// why, rather than each file timing out.
func TestRun_Unreached(t *testing.T) {
	tests := map[string]string{
		"the page does not load": "net::ERR_CONNECTION_REFUSED",
		"the page never answers": "",
	}
	for name, navigateError := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFakeBrowser(t)
			f.navigateError = navigateError
			app := apptest.App(t, map[string]string{
				"index.html":    `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`,
				"src/main.ts":   ``,
				"src/a_test.ts": `import { test } from "udone:test"; test("a", () => {});`,
				"src/b_test.ts": `import { test } from "udone:test"; test("b", () => {});`,
			})
			cache := t.TempDir()
			var out bytes.Buffer
			u, err := browser.ParseEndpoint(f.server.URL)
			require.NoError(t, err)
			start := time.Now()

			err = Run(t.Context(), Options{
				Dev: dev.Options{
					Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
					LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
				},
				Files: []string{"src/a_test.ts", "src/b_test.ts"}, Browser: browser.Options{Endpoint: u}, Timeout: 30 * time.Second, Parallel: 1, Out: &out,
			})

			assert.ErrorContains(t, err, "the browser did not reach udone's test server at http://127.0.0.1:")
			assert.ErrorContains(t, err, "the browser UDONE_BROWSER names, at "+strings.TrimPrefix(f.server.URL, "http://")+", must run on this machine")
			assert.Less(t, time.Since(start), reachTimeout+10*time.Second, "not the timeout of each file in turn")
		})
	}
}
