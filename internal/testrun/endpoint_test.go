package testrun

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/offline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseEndpoint(t *testing.T) {
	tests := map[string]struct {
		value   string
		want    string
		wantErr string
	}{
		"websocket":      {value: "ws://127.0.0.1:9222/devtools/browser/0d6c", want: "ws://127.0.0.1:9222/devtools/browser/0d6c"},
		"secure":         {value: "wss://browsers.example/devtools/browser/0d6c", want: "wss://browsers.example/devtools/browser/0d6c"},
		"http":           {value: "http://chrome:9222", want: "http://chrome:9222"},
		"https":          {value: "https://browsers.example", want: "https://browsers.example"},
		"no scheme":      {value: "localhost:9222", wantErr: `the scheme "localhost" is neither ws nor http`},
		"a path":         {value: "/usr/bin/chromium", wantErr: `the scheme "" is neither ws nor http`},
		"no host":        {value: "http:///json", wantErr: "no host"},
		"another scheme": {value: "ftp://host:21", wantErr: `the scheme "ftp" is neither ws nor http`},
		"not a URL":      {value: "http://[::1", wantErr: "UDONE_BROWSER=http://[::1 is not a DevTools endpoint"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parseEndpoint(tt.value)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.String())
		})
	}
}

// fakeBrowser answers /json/version as Chrome does, naming the host it
// listens at, and takes a CDP connection at /devtools/browser/1 that answers
// every command, counting Browser.close and keeping the parameters of
// each. Its pages load nothing: Page.navigate answers with navigateError.
// Before it answers a command, it sends the events of the page that sent
// names for the command's method.
type fakeBrowser struct {
	server        *httptest.Server
	closed        chan struct{}
	navigateError string
	sent          map[string][]json.RawMessage // by method

	mu     sync.Mutex
	params map[string][]json.RawMessage // by method
}

func (f *fakeBrowser) called(method string) []json.RawMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.params[method]
}

func newFakeBrowser(t *testing.T) *fakeBrowser {
	t.Helper()
	f := &fakeBrowser{closed: make(chan struct{}, 1), params: map[string][]json.RawMessage{}}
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
				ID     int64           `json:"id"`
				Method string          `json:"method"`
				Params json.RawMessage `json:"params"`
			}
			if wsjson.Read(r.Context(), conn, &call) != nil {
				return
			}
			f.mu.Lock()
			f.params[call.Method] = append(f.params[call.Method], call.Params)
			f.mu.Unlock()
			if call.Method == "Browser.close" {
				f.closed <- struct{}{}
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

func TestConnectBrowser(t *testing.T) {
	f := newFakeBrowser(t)
	tests := map[string]string{
		"http, at the host it was reached at": f.server.URL,
		"websocket":                           "ws" + strings.TrimPrefix(f.server.URL, "http") + "/devtools/browser/1",
	}
	for name, endpoint := range tests {
		t.Run(name, func(t *testing.T) {
			u, err := parseEndpoint(endpoint)
			require.NoError(t, err)

			b, err := connectBrowser(t.Context(), u)

			require.NoError(t, err)
			var version struct {
				Product string `json:"product"`
			}
			require.NoError(t, b.cdp.call(t.Context(), "Browser.getVersion", nil, &version))
			assert.Equal(t, "HeadlessChrome/159.0.8154.59", version.Product)
			require.NoError(t, b.stop())
			select {
			case <-f.closed:
				t.Fatal("stop closed a browser udone did not start")
			case <-time.After(50 * time.Millisecond):
			}
		})
	}
}

func TestBrowser_Open_DisposedOnDetach(t *testing.T) {
	f := newFakeBrowser(t)
	u, err := parseEndpoint(f.server.URL)
	require.NoError(t, err)
	b, err := connectBrowser(t.Context(), u)
	require.NoError(t, err)
	defer func() { assert.NoError(t, b.stop()) }()

	page, err := b.open(t.Context(), "http://127.0.0.1:1/page", func(string) {})

	require.NoError(t, err)
	page.close()
	assert.JSONEq(t, `{"disposeOnDetach":true}`, string(f.called("Target.createBrowserContext")[0]), "Ctrl-C leaves no pages in the browser")
	assert.JSONEq(t, `{"url":"http://127.0.0.1:1/page"}`, string(f.called("Page.navigate")[0]))
}

// TestTab_Settle hears a request fail that the page tells of only just
// before it answers: a test whose module did not load ends, over udone's
// own socket, before the browser says why.
func TestTab_Settle(t *testing.T) {
	f := newFakeBrowser(t)
	f.sent = map[string][]json.RawMessage{"Runtime.evaluate": {
		json.RawMessage(`{"method":"Network.requestWillBeSent","sessionId":"1","params":{"requestId":"7","request":{"url":"http://127.0.0.1:1/gone.js"}}}`),
		json.RawMessage(`{"method":"Network.loadingFailed","sessionId":"1","params":{"requestId":"7","errorText":"net::ERR_UNSAFE_PORT"}}`),
	}}
	u, err := parseEndpoint(f.server.URL)
	require.NoError(t, err)
	b, err := connectBrowser(t.Context(), u)
	require.NoError(t, err)
	defer func() { assert.NoError(t, b.stop()) }()
	var failed []string
	page, err := b.open(t.Context(), "http://127.0.0.1:1/page", func(request string) { failed = append(failed, request) })
	require.NoError(t, err)
	defer page.close()

	err = page.settle(t.Context())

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
			start := time.Now()

			err := Run(t.Context(), Options{
				Dev: dev.Options{
					Compiler: jsx.Compiler{}, Fetcher: npmtest.Client(t, ""), AppDir: app, CacheDir: cache, PkgDir: filepath.Join(cache, "tree"),
					LockID: "lock-1", Packages: []npm.Package{}, Log: slog.New(slog.DiscardHandler),
				},
				Files: []string{"src/a_test.ts", "src/b_test.ts"}, Browser: f.server.URL, Timeout: 30 * time.Second, Parallel: 1, Out: &out,
			})

			assert.ErrorContains(t, err, "the browser did not reach udone's test server at http://127.0.0.1:")
			assert.ErrorContains(t, err, "the browser UDONE_BROWSER names, at "+strings.TrimPrefix(f.server.URL, "http://")+", must run on this machine")
			assert.Less(t, time.Since(start), reachTimeout+10*time.Second, "not the timeout of each file in turn")
		})
	}
}

func TestConnectBrowser_Offline(t *testing.T) {
	f := newFakeBrowser(t)
	saved := http.DefaultTransport
	http.DefaultTransport = offline.Transport{}
	defer func() { http.DefaultTransport = saved }()
	u, err := parseEndpoint(f.server.URL)
	require.NoError(t, err)

	b, err := connectBrowser(t.Context(), u)

	require.NoError(t, err, "-offline fetches nothing, and connecting to a browser is not fetching")
	require.NoError(t, b.stop())
}

func TestConnectBrowser_NotListening(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()

	_, err = connectBrowser(ctx, u)

	assert.ErrorContains(t, err, "UDONE_BROWSER: "+server.URL+"/json/version: ")
}
