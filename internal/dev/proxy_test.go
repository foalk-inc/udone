package dev

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func noEnv(string) string { return "" }

// origins is udone.proxy with each origin written as a string.
func origins(declared map[string]string) map[string]json.RawMessage {
	raw := map[string]json.RawMessage{}
	for prefix, origin := range declared {
		raw[prefix], _ = json.Marshal(origin)
	}
	return raw
}

func TestNewProxy(t *testing.T) {
	env := map[string]string{"API": "http://127.0.0.1:9000", "BAD": "127.0.0.1:9000"}
	tests := map[string]struct {
		declared map[string]string
		want     map[string]string // prefix to origin, longest prefix first
		wantErr  string
	}{
		"none": {declared: nil, want: map[string]string{}},
		"origin": {
			declared: map[string]string{"/api": "http://127.0.0.1:8080"},
			want:     map[string]string{"/api": "http://127.0.0.1:8080"},
		},
		"origin with a slash": {
			declared: map[string]string{"/api": "https://api.test/"},
			want:     map[string]string{"/api": "https://api.test"},
		},
		"from the environment": {
			declared: map[string]string{"/api": "$API"},
			want:     map[string]string{"/api": "http://127.0.0.1:9000"},
		},
		"unset variable leaves the prefix out": {
			declared: map[string]string{"/api": "$UNSET", "/health": "http://127.0.0.1:8080"},
			want:     map[string]string{"/health": "http://127.0.0.1:8080"},
		},
		"not a path":        {declared: map[string]string{"api": "http://127.0.0.1:8080"}, wantErr: `"api": a prefix is a path, starting with /`},
		"root":              {declared: map[string]string{"/": "http://127.0.0.1:8080"}, wantErr: `"/": udone dev serves /src/ itself`},
		"src":               {declared: map[string]string{"/src": "http://127.0.0.1:8080"}, wantErr: `"/src": udone dev serves /src/ itself`},
		"below src":         {declared: map[string]string{"/src/api": "http://127.0.0.1:8080"}, wantErr: `"/src/api": udone dev serves /src/ itself`},
		"udone's":           {declared: map[string]string{"/@udone/npm": "http://127.0.0.1:8080"}, wantErr: `"/@udone/npm": udone dev serves /@udone/ itself`},
		"no scheme":         {declared: map[string]string{"/api": "127.0.0.1:8080"}, wantErr: `"/api": "127.0.0.1:8080" is not an origin`},
		"with a path":       {declared: map[string]string{"/api": "http://127.0.0.1:8080/v1"}, wantErr: `"/api": "http://127.0.0.1:8080/v1" is not an origin`},
		"WebSocket scheme":  {declared: map[string]string{"/api": "ws://127.0.0.1:8080"}, wantErr: `"/api": "ws://127.0.0.1:8080" is not an origin`},
		"bad from variable": {declared: map[string]string{"/api": "$BAD"}, wantErr: `"/api": $BAD, "127.0.0.1:9000", is not an origin`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p, err := newProxy(origins(tt.declared), func(name string) string { return env[name] }, slog.New(slog.DiscardHandler))
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			got := map[string]string{}
			for _, r := range p {
				got[r.prefix] = r.origin
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewProxy_ViteOptions(t *testing.T) {
	env := map[string]string{"API": "http://127.0.0.1:9000"}
	tests := map[string]struct {
		written  string // the prefix /api's value
		want     string // the origin
		keepHost bool
		wantErr  string
	}{
		"target":                    {written: `{"target": "http://127.0.0.1:8080"}`, want: "http://127.0.0.1:8080"},
		"changeOrigin and ws":       {written: `{"target": "http://127.0.0.1:8080", "changeOrigin": true, "ws": true}`, want: "http://127.0.0.1:8080"},
		"target from variable":      {written: `{"target": "$API"}`, want: "http://127.0.0.1:9000"},
		"rewrite":                   {written: `{"target": "http://127.0.0.1:8080", "rewrite": "x"}`, wantErr: `"/api": udone takes target, changeOrigin and ws, not rewrite;`},
		"several unknown":           {written: `{"target": "http://127.0.0.1:8080", "secure": false, "headers": {}}`, wantErr: `not headers, secure;`},
		"no target":                 {written: `{"changeOrigin": true}`, wantErr: `"/api": target is the origin, a string`},
		"target not a string":       {written: `{"target": {"host": "x"}}`, wantErr: `"/api": target is the origin, a string`},
		"target not an origin":      {written: `{"target": "127.0.0.1:8080"}`, wantErr: `"/api": "127.0.0.1:8080" is not an origin`},
		"changeOrigin false":        {written: `{"target": "http://127.0.0.1:8080", "changeOrigin": false}`, want: "http://127.0.0.1:8080", keepHost: true},
		"changeOrigin not boolean":  {written: `{"target": "http://127.0.0.1:8080", "changeOrigin": "yes"}`, wantErr: `"/api": changeOrigin is "yes": write true, for the backend's own Host, or false, for the page's`},
		"ws false":                  {written: `{"target": "http://127.0.0.1:8080", "ws": false}`, wantErr: `"/api": ws is false: WebSocket upgrades always pass through; take it out`},
		"neither string nor object": {written: `8080`, wantErr: `"/api": 8080 is not an origin, such as "http://127.0.0.1:8080"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			declared := map[string]json.RawMessage{"/api": json.RawMessage(tt.written)}
			p, err := newProxy(declared, func(name string) string { return env[name] }, slog.New(slog.DiscardHandler))
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Len(t, p, 1)
			assert.Equal(t, tt.want, p[0].origin)
			assert.Equal(t, tt.keepHost, p[0].keepHost)
		})
	}
}

func TestReverseProxy_Host(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Host+" "+r.Header.Get("X-Forwarded-Host"))
	}))
	defer backend.Close()
	target, err := url.Parse(backend.URL)
	require.NoError(t, err)
	tests := map[string]struct {
		keepHost bool
		want     string
	}{
		"the backend's own": {keepHost: false, want: target.Host + " page.test:5199"},
		"the page's":        {keepHost: true, want: "page.test:5199 page.test:5199"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://page.test:5199/api/me", nil)
			rec := httptest.NewRecorder()
			reverseProxy("/api", target, tt.keepHost, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.want, rec.Body.String())
		})
	}
}

func TestProxy_Match(t *testing.T) {
	p, err := newProxy(origins(map[string]string{
		"/api":    "http://127.0.0.1:8080",
		"/api/v2": "http://127.0.0.1:8082",
	}), noEnv, slog.New(slog.DiscardHandler))
	require.NoError(t, err)

	tests := map[string]struct {
		path string
		want string // the origin; empty: not proxied
	}{
		"prefix":           {path: "/api/users", want: "http://127.0.0.1:8080"},
		"longest prefix":   {path: "/api/v2/users", want: "http://127.0.0.1:8082"},
		"prefix itself":    {path: "/api", want: "http://127.0.0.1:8080"},
		"longer name":      {path: "/apix", want: "http://127.0.0.1:8080"}, // as Vite matches
		"other path":       {path: "/about", want: ""},
		"the app's source": {path: "/src/main.tsx", want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r, ok := p.match(tt.path)
			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, r.origin)
		})
	}
}

// testServeProxy runs Serve for an app with no packages whose /api goes to
// backend, and returns the base URL.
func testServeProxy(t *testing.T, ctx context.Context, backend string) string {
	t.Helper()
	app := apptest.App(t, map[string]string{
		"index.html":   `<html><!-- importmap --><script type="module" src="/src/main.ts"></script></html>`,
		"src/main.ts":  `export const one = 1;`,
		"package.json": `{}`,
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		declared := npm.Manifest{}
		declared.Udone.Proxy = origins(map[string]string{"/api": backend})
		done <- Serve(ctx, ln, Options{
			Compiler: wasmtest.Helper(t), Production: wasmtest.Helper(t).Production(), Fetcher: npmtest.Client(t, ""), AppDir: app, LockID: "lock-1",
			Declared: declared, CDN: "https://cdn.test/npm/", Log: slog.New(slog.DiscardHandler),
		})
	}()
	t.Cleanup(func() {
		stop()
		assert.NoError(t, <-done)
	})
	return "http://" + ln.Addr().String()
}

func TestServe_Proxy(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = io.WriteString(w, strings.Join([]string{r.Method, r.URL.RequestURI(), r.Host, r.Header.Get("X-Forwarded-Host"), string(body)}, " "))
	}))
	defer backend.Close()
	base := testServeProxy(t, ctx, backend.URL)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/users?page=2", strings.NewReader("hi"))
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { assert.NoError(t, res.Body.Close()) }()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, res.StatusCode)
	page := strings.TrimPrefix(base, "http://")
	assert.Equal(t, "POST /api/users?page=2 "+strings.TrimPrefix(backend.URL, "http://")+" "+page+" hi", string(body))

	status, _, source := testGet(t, ctx, base+"/src/main.ts")
	assert.Equal(t, http.StatusOK, status, "the app is still served")
	assert.Contains(t, source, "one")
}

func TestServe_ProxyWebSocket(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		typ, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		_ = conn.Write(r.Context(), typ, append([]byte("echo "), data...))
	}))
	defer backend.Close()
	base := testServeProxy(t, ctx, backend.URL)

	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(base, "http")+"/api/live", nil)
	require.NoError(t, err)
	defer func() { _ = conn.CloseNow() }()
	require.NoError(t, conn.Write(ctx, websocket.MessageText, []byte("hi")))
	_, data, err := conn.Read(ctx)
	require.NoError(t, err)

	assert.Equal(t, "echo hi", string(data))
}

func TestServe_ProxyBackendDown(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	down := "http://" + ln.Addr().String()
	require.NoError(t, ln.Close()) // nothing listens there now
	base := testServeProxy(t, ctx, down)

	status, _, body := testGet(t, ctx, base+"/api/users")

	assert.Equal(t, http.StatusBadGateway, status)
	assert.Contains(t, body, "udone dev proxies /api to "+down+", which did not answer")
}
