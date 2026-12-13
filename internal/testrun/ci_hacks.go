package testrun

// Hacks for the ci-browser-options experiment: not for merging.
//
//	UDONE_BROWSER=ws://… or http://host:port  connect to a running browser
//	UDONE_FETCH_SHELL=1        fetch chrome-headless-shell (linux64) into the cache
//	UDONE_TEST_LISTEN=addr     where the test server listens (default 127.0.0.1:0)
//	UDONE_TEST_HOST=name       the host the browser reaches the server at
//	UDONE_PUSH=1               the browser never connects back: pages are served over CDP
//	UDONE_TIMINGS=1            print the timings without -v

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/foalk-inc/udone/internal/testapi"
)

// connectBrowser connects to a browser that is already running, at a
// ws:// endpoint or at http://host:port, whose /json/version names it.
func connectBrowser(ctx context.Context, endpoint string) (*browser, error) {
	if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
		ws, err := versionEndpoint(ctx, endpoint)
		if err != nil {
			return nil, err
		}
		endpoint = ws
	}
	c, err := dialCDP(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	return &browser{cdp: c, exited: make(chan struct{})}, nil
}

// versionEndpoint is the browser's WebSocket URL, with the host it was
// reached at, which the browser may not know.
func versionEndpoint(ctx context.Context, base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(base, "/")+"/json/version", nil)
		if err != nil {
			return "", err
		}
		var v struct {
			WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			err = json.NewDecoder(resp.Body).Decode(&v)
			_ = resp.Body.Close()
		}
		if err == nil && v.WebSocketDebuggerURL != "" {
			ws, err := url.Parse(v.WebSocketDebuggerURL)
			if err != nil {
				return "", err
			}
			ws.Host = u.Host
			return ws.String(), nil
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("%s/json/version: %v", base, err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// The chrome-headless-shell fetched, pinned with the SHA-256 of its zip.
const (
	shellVersion = "159.0.8154.59"
	shellURL     = "https://storage.googleapis.com/chrome-for-testing-public/" + shellVersion + "/linux64/chrome-headless-shell-linux64.zip"
	shellSHA256  = "175781202ddace36fc99c5f7ea3d610bb43a6e0bebe318ac61fd4480b0d3f693"
)

// fetchShell is the chrome-headless-shell in the cache, fetched and checked
// first if it is not there.
func fetchShell(ctx context.Context, log func(string, ...any)) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "udone", "chrome-headless-shell", shellVersion)
	exe := filepath.Join(dir, "chrome-headless-shell-linux64", "chrome-headless-shell")
	if _, err := os.Stat(exe); err == nil {
		log("chrome-headless-shell %s in the cache", shellVersion)
		return exe, nil
	}
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, shellURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close() //nolint:errcheck // read to the end
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", shellURL, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	if got := hex.EncodeToString(sum[:]); got != shellSHA256 {
		return "", fmt.Errorf("chrome-headless-shell: sha256 %s, want %s", got, shellSHA256)
	}
	log("chrome-headless-shell %s: fetched %d MB and checked in %s", shellVersion, len(body)>>20, time.Since(start).Round(time.Millisecond))
	start = time.Now()
	tmp := dir + ".tmp"
	if err := unzip(body, tmp); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dir); err != nil {
		return "", err
	}
	log("chrome-headless-shell unpacked in %s", time.Since(start).Round(time.Millisecond))
	return exe, nil
}

func unzip(body []byte, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		name := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(name, filepath.Clean(dir)+string(filepath.Separator)) {
			return fmt.Errorf("zip: %s is outside", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(name, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode()|0o600)
		if err == nil {
			_, err = io.Copy(w, r)
			err = errors.Join(err, w.Close())
		}
		_ = r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// testListen is where the test server listens.
func testListen() (net.Listener, error) {
	addr := os.Getenv("UDONE_TEST_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	return net.Listen("tcp", addr)
}

// pushedOrigin is the origin of the pages udone pushes: never on the
// network, and secure, as https.
const pushedOrigin = "https://udone.invalid"

// openPushed opens url, on pushedOrigin, in a page of a browser context of
// its own, answering each of its requests from the server at local and
// hearing what the page says over a binding, into p.
func (b *browser) openPushed(ctx context.Context, pageURL, local string, p *page) (func(), error) {
	var bc struct {
		BrowserContextID string `json:"browserContextId"`
	}
	if err := b.cdp.call(ctx, "Target.createBrowserContext", nil, &bc); err != nil {
		return nil, err
	}
	var off func()
	dispose := func() {
		if off != nil {
			off()
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = b.cdp.call(ctx, "Target.disposeBrowserContext", map[string]any{"browserContextId": bc.BrowserContextID}, nil)
	}
	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := b.cdp.call(ctx, "Target.createTarget", map[string]any{"url": "about:blank", "browserContextId": bc.BrowserContextID}, &target); err != nil {
		dispose()
		return nil, err
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := b.cdp.call(ctx, "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		dispose()
		return nil, err
	}
	session := attached.SessionID
	off = b.cdp.on(session, func(method string, params json.RawMessage) {
		switch method {
		case "Fetch.requestPaused":
			b.relay(ctx, session, local, params)
		case "Runtime.bindingCalled":
			var called struct {
				Name    string `json:"name"`
				Payload string `json:"payload"`
			}
			if json.Unmarshal(params, &called) != nil || called.Name != "__udoneReport" {
				return
			}
			var e testapi.Event
			if json.Unmarshal([]byte(called.Payload), &e) == nil {
				p.add(e)
			}
		}
	})
	steps := []struct {
		method string
		params any
	}{
		{"Fetch.enable", map[string]any{"patterns": []map[string]any{{"urlPattern": pushedOrigin + "/*"}}}},
		{"Runtime.addBinding", map[string]any{"name": "__udoneReport"}},
		{"Runtime.enable", nil},
		{"Page.navigate", map[string]any{"url": pageURL}},
	}
	for _, s := range steps {
		if err := b.cdp.callIn(ctx, session, s.method, s.params, nil); err != nil {
			dispose()
			return nil, err
		}
	}
	return dispose, nil
}

// relay answers a paused request from the server at local.
func (b *browser) relay(ctx context.Context, session, local string, params json.RawMessage) {
	var paused struct {
		RequestID string `json:"requestId"`
		Request   struct {
			URL    string `json:"url"`
			Method string `json:"method"`
		} `json:"request"`
	}
	if err := json.Unmarshal(params, &paused); err != nil {
		return
	}
	fail := func() {
		_ = b.cdp.callIn(ctx, session, "Fetch.failRequest", map[string]any{"requestId": paused.RequestID, "errorReason": "Failed"}, nil)
	}
	target := local + strings.TrimPrefix(paused.Request.URL, pushedOrigin)
	req, err := http.NewRequestWithContext(ctx, paused.Request.Method, target, nil)
	if err != nil {
		fail()
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fail()
		return
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		fail()
		return
	}
	var headers []map[string]string
	for name, values := range resp.Header {
		for _, v := range values {
			headers = append(headers, map[string]string{"name": name, "value": v})
		}
	}
	_ = b.cdp.callIn(ctx, session, "Fetch.fulfillRequest", map[string]any{
		"requestId":       paused.RequestID,
		"responseCode":    resp.StatusCode,
		"responseHeaders": headers,
		"body":            base64.StdEncoding.EncodeToString(body),
	}, nil)
}
