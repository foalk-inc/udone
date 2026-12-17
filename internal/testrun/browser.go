package testrun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// browser is a headless Chromium driven over the DevTools protocol: one
// udone started, with a profile of its own, or one it connected to.
type browser struct {
	cmd     *exec.Cmd     // nil for a browser udone connected to
	exited  chan struct{} // closed once the process has ended
	stderr  *prefix       // what the browser printed first
	profile string
	cdp     *cdp
	untie   func() // ends what is left of the browser's processes
}

// browserArgs start a headless browser with the profile in dir that
// listens for the DevTools protocol on a port of its choice, which it writes
// to dir/DevToolsActivePort. Audio may start without a click, and pages in
// the background are not slowed, since tests run in several at once. The
// language is English whatever the machine's, so that what a test gets of
// Intl and navigator.language does not change from one machine to another.
// extra come last, such as the sandbox's.
func browserArgs(dir string, extra []string) []string {
	args := []string{
		"--headless",
		"--user-data-dir=" + dir,
		"--remote-debugging-port=0",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-background-networking",
		"--disable-component-update",
		"--disable-sync",
		"--disable-background-timer-throttling",
		"--disable-backgrounding-occluded-windows",
		"--disable-renderer-backgrounding",
		"--autoplay-policy=no-user-gesture-required",
		"--lang=en-US",
	}
	return append(append(args, extra...), "about:blank")
}

// startBrowser starts the browser at exe, headless with a new profile and
// the arguments extra, and connects to it. stop ends it and removes the
// profile, also when it fails to start.
func startBrowser(ctx context.Context, exe string, extra []string) (*browser, error) {
	profile, err := os.MkdirTemp("", "udone-browser-*")
	if err != nil {
		return nil, err
	}
	b := &browser{profile: profile, exited: make(chan struct{}), stderr: &prefix{max: 4 << 10}}
	// Not CommandContext: stop asks the browser to close first, so that it
	// lets go of the profile.
	b.cmd = exec.Command(exe, browserArgs(profile, extra)...)
	b.cmd.Stderr = b.stderr       // a library the system lacks, say
	b.cmd.WaitDelay = time.Second // for its helpers, which share stderr
	if err := b.cmd.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("start %s: %w", exe, err), b.stop())
	}
	go func() {
		_ = b.cmd.Wait() // not actionable: a browser that ends early fails below
		close(b.exited)
	}()
	b.untie, err = tie(b.cmd.Process)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("tie the browser to udone: %w", err), b.stop())
	}
	endpoint, err := b.endpoint(ctx)
	if err == nil {
		b.cdp, err = dialCDP(ctx, endpoint)
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("%s: %w", exe, err), b.stop())
	}
	return b, nil
}

// launch connects to the browser at endpoint, or, if it is nil, starts
// chrome-headless-shell, which it keeps in cacheDir, fetching it first if
// the cache lacks it. note says what the user should know, such as that
// the shell is being downloaded; log, how long that took.
func launch(ctx context.Context, endpoint *url.URL, cacheDir string, note, log func(format string, args ...any)) (*browser, error) {
	if endpoint != nil {
		return connectBrowser(ctx, endpoint)
	}
	platform, err := shellPlatform(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return nil, err
	}
	s := shell{base: shellBase, version: shellVersion, platform: platform, sha256: shellSHA256[platform]}
	start := time.Now()
	fetched := false
	exe, err := s.fetch(ctx, cacheDir, func() {
		fetched = true
		note("downloading chrome-headless-shell %s for %s (about 130 MB, once)", s.version, s.platform)
	})
	if err != nil {
		return nil, err
	}
	if fetched {
		log("chrome-headless-shell downloaded, checked and unpacked in %s", time.Since(start).Round(time.Millisecond))
	}
	extra, why := sandboxArgs(runtime.GOOS)
	if why != "" {
		note("the browser runs without its sandbox: %s", why)
	}
	return startBrowser(ctx, exe, extra)
}

// browserStartTimeout is how long a browser has to start listening.
const browserStartTimeout = 30 * time.Second

// endpoint waits for the browser to write the address of its DevTools
// endpoint into the profile.
func (b *browser) endpoint(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, browserStartTimeout)
	defer cancel()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		content, err := os.ReadFile(filepath.Join(b.profile, "DevToolsActivePort"))
		if err == nil {
			if url, ok := activePort(string(content)); ok {
				return url, nil
			}
		}
		select {
		case <-b.exited:
			return "", exitedEarly(b.cmd.ProcessState.String(), b.stderr.String())
		case <-ctx.Done():
			return "", fmt.Errorf("the browser did not listen for the DevTools protocol: %w", ctx.Err())
		case <-tick.C:
		}
	}
}

// exitedEarly is the error of a browser that exited, as state says, before
// it listened, having printed stderr.
func exitedEarly(state, stderr string) error {
	said := strings.TrimSpace(stderr)
	hint := ""
	if strings.Contains(said, "No usable sandbox") {
		hint = "\n" + noSandboxHint
	}
	if said != "" {
		said = ":\n" + said
	}
	return fmt.Errorf("the browser exited (%s) before it listened%s%s", state, said, hint)
}

// activePort is the WebSocket URL of the browser in the content of
// DevToolsActivePort: its port on the first line, its path on the second.
func activePort(content string) (string, bool) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) != 2 {
		return "", false // being written
	}
	port, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	path := strings.TrimSpace(lines[1])
	if err != nil || port <= 0 || !strings.HasPrefix(path, "/devtools/browser/") {
		return "", false
	}
	return "ws://127.0.0.1:" + strconv.Itoa(port) + path, true
}

// open opens url in a page of a browser context of its own, so that pages
// share no storage, and returns the page. failed is told
// of each request of the page that fails in the browser, as
// "url: net::ERR_…", which says why a module did not load when the server
// saw nothing wrong. A page that does not load at all is an error.
func (b *browser) open(ctx context.Context, url string, failed func(string)) (*tab, error) {
	t, err := b.newTab(ctx, requestFailures(failed))
	if err != nil {
		return nil, err
	}
	if _, err := t.navigate(ctx, url); err != nil {
		t.close()
		return nil, err
	}
	return t, nil
}

// tab is a blank page in a browser context of its own, attached to.
type tab struct {
	b       *browser
	session string
	close   func() // closes the page and its context
}

// newTab opens a blank page in a browser context of its own, and hands
// listener the events of the page, from its Network domain on, until it is
// closed, one at a time.
//
// The browser disposes of the context when udone's connection ends, so that
// a browser UDONE_BROWSER names keeps no pages of a run stopped by Ctrl-C.
func (b *browser) newTab(ctx context.Context, listener func(method string, params json.RawMessage)) (*tab, error) {
	var bc struct {
		BrowserContextID string `json:"browserContextId"`
	}
	if err := b.cdp.call(ctx, "Target.createBrowserContext", map[string]any{"disposeOnDetach": true}, &bc); err != nil {
		return nil, err
	}
	unlisten := func() {}
	dispose := func() {
		unlisten()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = b.cdp.call(ctx, "Target.disposeBrowserContext", map[string]any{"browserContextId": bc.BrowserContextID}, nil) // closes its pages; not actionable
	}
	// The page starts blank, so that its requests are heard from the first.
	var target struct {
		TargetID string `json:"targetId"`
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	err := b.cdp.call(ctx, "Target.createTarget", map[string]any{"url": "about:blank", "browserContextId": bc.BrowserContextID}, &target)
	if err == nil {
		err = b.cdp.call(ctx, "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached)
	}
	if err == nil {
		unlisten = b.cdp.listen(attached.SessionID, listener)
		err = b.cdp.callIn(ctx, attached.SessionID, "Network.enable", nil, nil)
	}
	if err != nil {
		dispose()
		return nil, err
	}
	return &tab{b: b, session: attached.SessionID, close: dispose}, nil
}

// call sends the command method with params to the page.
func (t *tab) call(ctx context.Context, method string, params, result any) error {
	return t.b.cdp.callIn(ctx, t.session, method, params, result)
}

// navigate loads url in the page, and returns the ID of the loader that
// loads it. A page that does not load at all is an error.
func (t *tab) navigate(ctx context.Context, url string) (string, error) {
	var navigated struct {
		LoaderID  string `json:"loaderId"`
		ErrorText string `json:"errorText"`
	}
	if err := t.call(ctx, "Page.navigate", map[string]any{"url": url}, &navigated); err != nil {
		return "", err
	}
	if navigated.ErrorText != "" {
		return "", &loadError{text: navigated.ErrorText}
	}
	return navigated.LoaderID, nil
}

// settle returns once the events the page sent before it was called have
// been heard. The page tells udone's test server that its tests ended over
// a socket of its own, so a test that failed because a module did not load
// can end before the browser says why over this connection: the page sends
// its events and replies in order, so once a reply comes, the events before
// it have been heard.
func (t *tab) settle(ctx context.Context) error {
	return t.call(ctx, "Runtime.evaluate", map[string]any{"expression": "0"}, nil)
}

// loadError is why the browser could not load a page, as net::ERR_….
type loadError struct{ text string }

func (e *loadError) Error() string { return "the browser could not load the page: " + e.text }

// requestFailures is a listener of a page's Network events that tells
// failed of each request that fails, but those the page canceled.
func requestFailures(failed func(string)) func(method string, params json.RawMessage) {
	urls := map[string]string{} // by request; the listener is called one event at a time
	return func(method string, params json.RawMessage) {
		var e struct {
			RequestID string `json:"requestId"`
			Request   struct {
				URL string `json:"url"`
			} `json:"request"`
			ErrorText string `json:"errorText"`
			Canceled  bool   `json:"canceled"`
		}
		switch method {
		case "Network.requestWillBeSent":
			if json.Unmarshal(params, &e) == nil {
				urls[e.RequestID] = e.Request.URL
			}
		case "Network.loadingFinished":
			if json.Unmarshal(params, &e) == nil {
				delete(urls, e.RequestID)
			}
		case "Network.loadingFailed":
			if json.Unmarshal(params, &e) == nil && !e.Canceled {
				failed(urls[e.RequestID] + ": " + e.ErrorText)
				delete(urls, e.RequestID)
			}
		}
	}
}

// browserStopTimeout is how long a browser has to close by itself before
// it is killed.
const browserStopTimeout = 5 * time.Second

// stop closes the browser, kills it if it does not close, and removes its
// profile, failing if it cannot. A browser udone connected to is left
// running: stop only disconnects.
func (b *browser) stop() error {
	if b.cmd == nil {
		if b.cdp != nil {
			b.cdp.close()
		}
		return nil
	}
	if b.cmd.Process != nil {
		if b.cdp != nil {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			_ = b.cdp.call(ctx, "Browser.close", nil, nil) // the connection may end before the reply
			cancel()
			b.cdp.close()
		}
		select {
		case <-b.exited:
		case <-time.After(browserStopTimeout):
			_ = b.cmd.Process.Kill() // not actionable: nothing more to try
			<-b.exited
		}
	}
	if b.untie != nil {
		b.untie() // the helper processes, should one be left
	}
	return removeAll(b.profile)
}

// removeAll removes dir, retrying for a while: on Windows the browser's
// helper processes may hold its files for a moment after it has exited.
func removeAll(dir string) error {
	var err error
	for range 50 {
		if err = os.RemoveAll(dir); err == nil {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("remove the browser's profile: %w", err)
}

// prefix keeps the first max bytes written to it.
type prefix struct {
	mu  sync.Mutex
	max int
	buf []byte
}

func (p *prefix) Write(data []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if room := p.max - len(p.buf); room > 0 {
		p.buf = append(p.buf, data[:min(room, len(data))]...)
	}
	return len(data), nil
}

func (p *prefix) String() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return string(p.buf)
}
