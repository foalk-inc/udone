// Package browsertest gives tests a browser: chrome-headless-shell, as udone
// starts it, or a fake that answers the DevTools protocol.
package browsertest

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/browser"
	"github.com/foalk-inc/udone/internal/offline"
)

// Cache is udone's cache, where chrome-headless-shell is kept: UDONE_CACHE,
// or the user's. The test is skipped if there is none.
func Cache(tb testing.TB) string {
	tb.Helper()
	if cache := os.Getenv("UDONE_CACHE"); cache != "" {
		return cache
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		tb.Skip(err)
	}
	return filepath.Join(dir, "udone")
}

// Launch starts chrome-headless-shell as udone does, fetching it into Cache
// first if it is not there. The test is skipped if it cannot be fetched,
// offline or on a platform it has no build for, and fails if what it
// fetched is not the pinned zip or the browser does not start. The caller
// stops it.
func Launch(tb testing.TB) *browser.Browser {
	tb.Helper()
	cache := Cache(tb)
	b, err := browser.Launch(tb.Context(), browser.Options{CacheDir: cache, Notef: func(format string, args ...any) {
		tb.Logf(format+" into "+cache, args...)
	}})
	if Unreachable(err) || errors.Is(err, browser.ErrNoBuild) {
		tb.Skip(err)
	}
	if err != nil {
		tb.Fatal(err)
	}
	return b
}

// Unreachable reports whether err is the network's, not the download's.
func Unreachable(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) || errors.Is(err, offline.Err)
}

// FakeBrowser answers /json/version as Chrome does, naming the host it
// listens at, and takes a CDP connection at /devtools/browser/1 that answers
// every command, counting Browser.close and keeping the parameters of
// each. Its pages load nothing: Page.navigate answers with NavigateError.
type FakeBrowser struct {
	Server        *httptest.Server
	Closed        chan struct{}
	NavigateError string

	mu     sync.Mutex
	params map[string][]json.RawMessage // by method
}

// Called is the parameters of each call of method, in order.
func (f *FakeBrowser) Called(method string) []json.RawMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.params[method]
}

// NewFakeBrowser starts a FakeBrowser, which the test's end stops.
func NewFakeBrowser(tb testing.TB) *FakeBrowser {
	tb.Helper()
	f := &FakeBrowser{Closed: make(chan struct{}, 1), params: map[string][]json.RawMessage{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/json/version", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"Browser":"HeadlessChrome/159.0.8154.59","webSocketDebuggerUrl":"ws://0.0.0.0:9222/devtools/browser/1"}`)) // not actionable: the client sees it
	})
	mux.HandleFunc("/devtools/browser/1", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }() // not actionable: the test is done with it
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
				f.Closed <- struct{}{}
			}
			result := map[string]any{"product": "HeadlessChrome/159.0.8154.59"}
			if call.Method == "Page.navigate" && f.NavigateError != "" {
				result = map[string]any{"frameId": "1", "errorText": f.NavigateError}
			}
			if wsjson.Write(r.Context(), conn, map[string]any{"id": call.ID, "result": result}) != nil {
				return
			}
		}
	})
	f.Server = httptest.NewServer(mux)
	tb.Cleanup(f.Server.Close)
	return f
}
