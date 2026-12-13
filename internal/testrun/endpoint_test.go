package testrun

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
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
// every command, counting Browser.close.
type fakeBrowser struct {
	server *httptest.Server
	closed chan struct{}
}

func newFakeBrowser(t *testing.T) *fakeBrowser {
	t.Helper()
	f := &fakeBrowser{closed: make(chan struct{}, 1)}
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
			if call.Method == "Browser.close" {
				f.closed <- struct{}{}
			}
			if wsjson.Write(r.Context(), conn, map[string]any{"id": call.ID, "result": map[string]any{"product": "HeadlessChrome/159.0.8154.59"}}) != nil {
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
