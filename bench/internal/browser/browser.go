// Package browser drives a headless Chrome over the DevTools protocol, to time
// how a page loads. It is for the benchmarks only.
package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// DefaultPath finds an installed Chrome, or returns "".
func DefaultPath() string {
	for _, name := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		"/usr/bin/google-chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if _, err := os.Stat(name); err == nil {
			return name
		}
	}
	return ""
}

// Sample is one load.
type Sample struct {
	Ready float64 `json:"ready"` // ms from navigation until the load event has ended and #root has content
	LCP   float64 `json:"lcp"`   // ms to the largest contentful paint
	// Interactive is ms until a click on the first button in #root changed
	// its text, with Network.Click; 0 without.
	Interactive float64 `json:"interactive,omitempty"`
	Requests    int     `json:"requests"`
	Bytes       float64 `json:"bytes"` // transferred
	Waves       int     `json:"waves"` // round trips in a row, by when requests start
}

// Browser is a headless Chrome, driven over the DevTools protocol.
type Browser struct {
	cmd  *exec.Cmd
	conn *websocket.Conn
	// Version is the product, such as Chrome/158.0.8127.108.
	Version string
	dir     string

	next    atomic.Int64
	mu      sync.Mutex
	waiting map[int64]chan reply
	done    chan struct{} // closed when the connection is
}

// reply is the browser's answer to a call: its result, or its error.
type reply struct {
	result json.RawMessage
	err    string
}

// closeTimeout bounds closing a page, which a stuck browser may never answer.
const closeTimeout = 10 * time.Second

// Launch starts the browser at the path chrome, with flags added to its own.
func Launch(ctx context.Context, chrome string, flags ...string) (*Browser, error) {
	dir, err := os.MkdirTemp("", "udone-chrome-*")
	if err != nil {
		return nil, err
	}
	args := append([]string{"--headless=new", "--remote-debugging-port=0", "--user-data-dir=" + dir,
		"--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-background-networking",
		"--disable-component-update", "--disable-sync", "--mute-audio", "--window-size=1280,800"}, flags...)
	cmd := exec.Command(chrome, append(args, "about:blank")...)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	if err := cmd.Start(); err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	endpoint := make(chan string, 1)
	go func() {
		defer close(endpoint) // with no endpoint when the browser exits first
		buf := make([]byte, 0, 4096)
		chunk := make([]byte, 1024)
		for {
			n, err := stderr.Read(chunk)
			buf = append(buf, chunk[:n]...)
			if i := strings.Index(string(buf), "ws://"); i >= 0 {
				if j := strings.IndexAny(string(buf[i:]), "\r\n"); j > 0 {
					endpoint <- string(buf[i : i+j])
					break
				}
			}
			if err != nil {
				break
			}
		}
		go func() { _, _ = io.Copy(io.Discard, stderr) }() // not actionable: keeps Chrome from blocking on a full pipe
	}()
	b := &Browser{cmd: cmd, dir: dir, waiting: map[int64]chan reply{}, done: make(chan struct{})}
	var url string
	select {
	case u, ok := <-endpoint:
		if !ok {
			b.Close()
			return nil, errors.New("the browser exited before it started")
		}
		url = u
	case <-ctx.Done():
		b.Close()
		return nil, ctx.Err()
	case <-time.After(30 * time.Second):
		b.Close()
		return nil, errors.New("the browser did not start")
	}
	b.conn, _, err = websocket.Dial(ctx, url, nil)
	if err != nil {
		b.Close()
		return nil, err
	}
	b.conn.SetReadLimit(64 << 20)
	go b.read()
	var v struct {
		Product string `json:"product"`
	}
	if err := b.call(ctx, "", "Browser.getVersion", nil, &v); err != nil {
		b.Close()
		return nil, err
	}
	b.Version = v.Product
	return b, nil
}

// Close ends the browser and removes its profile.
func (b *Browser) Close() {
	if b.conn != nil {
		_ = b.conn.CloseNow() // not actionable: closing
	}
	if b.cmd.Process != nil {
		_ = b.cmd.Process.Kill() // not actionable: it may have exited already
		_ = b.cmd.Wait()         // not actionable: reports the kill
	}
	_ = os.RemoveAll(b.dir) // not actionable: a temporary directory
}

// read hands each answer to the call that waits for it; events are ignored.
// When the connection ends, it closes done for the calls still waiting.
func (b *Browser) read() {
	defer close(b.done)
	for {
		var m struct {
			ID     int64           `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := wsjson.Read(context.Background(), b.conn, &m); err != nil {
			return
		}
		if m.ID == 0 {
			continue
		}
		b.mu.Lock()
		ch := b.waiting[m.ID]
		delete(b.waiting, m.ID)
		b.mu.Unlock()
		if ch == nil {
			continue
		}
		if m.Error != nil {
			ch <- reply{err: m.Error.Message}
			continue
		}
		ch <- reply{result: m.Result}
	}
}

func (b *Browser) call(ctx context.Context, session, method string, params, result any) error {
	id := b.next.Add(1)
	ch := make(chan reply, 1)
	b.mu.Lock()
	b.waiting[id] = ch
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.waiting, id)
		b.mu.Unlock()
	}()
	msg := map[string]any{"id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	if session != "" {
		msg["sessionId"] = session
	}
	if err := wsjson.Write(ctx, b.conn, msg); err != nil {
		return err
	}
	var r reply
	select {
	case r = <-ch:
	case <-b.done:
		select {
		case r = <-ch: // answered just before the connection ended
		default:
			return fmt.Errorf("%s: the browser closed the connection", method)
		}
	case <-ctx.Done():
		return ctx.Err()
	}
	if r.err != "" {
		return fmt.Errorf("%s: %s", method, r.err)
	}
	if result != nil {
		return json.Unmarshal(r.result, result)
	}
	return nil
}

// Network is the connection to emulate.
type Network struct {
	Latency        int     // round trip time, ms
	BytesPerSecond float64 // -1 for no limit
	// Click times when the page answers a click (see clickScript): a load
	// then also waits for that.
	Click bool
}

// Records, from the start of the page, when #root first has content. A page
// may put content there before its scripts run, so the load event, which waits
// for the module scripts and what they import, counts too.
const readyScript = `
performance.setResourceTimingBufferSize(1e6); // the default, 250, cuts a large app's count
window.__ready = null;
new MutationObserver((_, o) => {
  const r = document.querySelector('#root');
  if (r && r.childElementCount > 0) { window.__ready = performance.now(); o.disconnect(); }
}).observe(document, {childList: true, subtree: true});
window.__lcp = 0;
new PerformanceObserver(l => { for (const e of l.getEntries()) window.__lcp = e.startTime; })
  .observe({type: 'largest-contentful-paint', buffered: true});
`

// Clicks the first button in #root every 4 ms or so, from when there is one,
// until its text changes, and records when it has: the page has answered.
// What a page shows before its scripts run, as prerendered HTML, does not
// answer; the button its scripts draw in its place does. The text is read
// again at the next round, after React's microtask has drawn the change.
const clickScript = `
window.__interactive = 0;
(() => {
  let before = null;
  const poll = () => {
    const b = document.querySelector('#root button');
    if (b && before !== null && b.textContent !== before) { window.__interactive = performance.now(); return; }
    if (b) { before = b.textContent; b.click(); }
    setTimeout(poll, 0);
  };
  poll();
})();
`

const collectScript = `(() => {
  const res = performance.getEntriesByType('resource');
  const starts = res.map(e => e.startTime).sort((a, b) => a - b);
  let waves = 0, last = -1e9;
  for (const s of starts) { if (s - last > 0.6 * ` + "%d" + `) waves++; last = s; }
  const nav = performance.getEntriesByType('navigation')[0];
  return JSON.stringify({
    ready: Math.max(window.__ready, nav.loadEventEnd), lcp: window.__lcp, interactive: window.__interactive || 0, waves,
    requests: res.length + 1,
    bytes: res.reduce((n, e) => n + e.transferSize, nav.transferSize),
  });
})()`

// Page is a tab in a browser context of its own, so it shares no cache or
// storage with another page.
type Page struct {
	b       *Browser
	context string
	session string
}

// newPage opens about:blank in a new context.
func (b *Browser) newPage(ctx context.Context) (*Page, error) {
	var created struct {
		ID string `json:"browserContextId"`
	}
	if err := b.call(ctx, "", "Target.createBrowserContext", nil, &created); err != nil {
		return nil, err
	}
	p := &Page{b: b, context: created.ID}
	var target struct {
		ID string `json:"targetId"`
	}
	if err := b.call(ctx, "", "Target.createTarget", map[string]any{"url": "about:blank", "browserContextId": created.ID}, &target); err != nil {
		p.Close()
		return nil, err
	}
	var attached struct {
		Session string `json:"sessionId"`
	}
	if err := b.call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": target.ID, "flatten": true}, &attached); err != nil {
		p.Close()
		return nil, err
	}
	p.session = attached.Session
	return p, nil
}

// Open opens url in a new page and waits for #root to have content.
func (b *Browser) Open(ctx context.Context, url string) (*Page, error) {
	p, err := b.newPage(ctx)
	if err != nil {
		return nil, err
	}
	for _, step := range []struct {
		method string
		params any
	}{
		{"Page.enable", nil},
		{"Page.navigate", map[string]any{"url": url}},
	} {
		if err := b.call(ctx, p.session, step.method, step.params, nil); err != nil {
			p.Close()
			return nil, err
		}
	}
	if err := p.Wait(ctx, `document.querySelector('#root')?.childElementCount > 0`); err != nil {
		p.Close()
		return nil, fmt.Errorf("%s never showed content: %w", url, err)
	}
	return p, nil
}

// Close closes the page and its context.
func (p *Page) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)
	defer cancel()
	// not actionable: the context only holds this page, and the browser ends with the run
	_ = p.b.call(ctx, "", "Target.disposeBrowserContext", map[string]any{"browserContextId": p.context}, nil)
}

// Eval evaluates the JavaScript expr in the page and returns its value as a
// string.
func (p *Page) Eval(ctx context.Context, expr string) (string, error) {
	var out struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		Exception *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if err := p.b.call(ctx, p.session, "Runtime.evaluate", map[string]any{"expression": expr, "returnByValue": true}, &out); err != nil {
		return "", err
	}
	if out.Exception != nil {
		return "", fmt.Errorf("%s: %s", expr, out.Exception.Text)
	}
	return fmt.Sprint(out.Result.Value), nil
}

// Wait polls until the JavaScript expression cond is true, or ctx is done.
// A page that is navigating fails to evaluate for a moment; that counts as
// not yet.
func (p *Page) Wait(ctx context.Context, cond string) error {
	for {
		if v, err := p.Eval(ctx, "Boolean("+cond+")"); err == nil && v == "true" {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// Load loads url in a new context with an empty cache, and waits for content in #root.
func (b *Browser) Load(ctx context.Context, url string, n Network) (Sample, error) {
	return b.load(ctx, url, n, false, nil)
}

// Revisit loads url in a new context once, leaves it, and loads it again,
// as a returning visitor would: the second load, which it measures, has the
// cache the first one filled, kept as the server's headers allow.
func (b *Browser) Revisit(ctx context.Context, url string, n Network) (Sample, error) {
	return b.load(ctx, url, n, true, nil)
}

// RevisitAfter is Revisit with change run while the page is left, such as a
// deploy of a new build at url: the second load finds the first one's cache
// and the server's new files.
func (b *Browser) RevisitAfter(ctx context.Context, url string, n Network, change func()) (Sample, error) {
	return b.load(ctx, url, n, true, change)
}

// load loads url, and with revisit loads it again after leaving it, calling
// between, if not nil, in between.
func (b *Browser) load(ctx context.Context, url string, n Network, revisit bool, between func()) (Sample, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	p, err := b.newPage(ctx)
	if err != nil {
		return Sample{}, err
	}
	defer p.Close()
	script := readyScript
	if n.Click {
		script += clickScript
	}
	for _, step := range []struct {
		method string
		params any
	}{
		{"Page.enable", nil},
		{"Network.enable", nil},
		{"Network.setCacheDisabled", map[string]any{"cacheDisabled": !revisit}},
		{"Network.emulateNetworkConditions", map[string]any{
			"offline": false, "latency": n.Latency, "downloadThroughput": n.BytesPerSecond, "uploadThroughput": n.BytesPerSecond,
		}},
		{"Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": script}},
		{"Page.navigate", map[string]any{"url": url}},
	} {
		if err := b.call(ctx, p.session, step.method, step.params, nil); err != nil {
			return Sample{}, err
		}
	}
	loaded := `document.readyState === 'complete' && window.__ready !== null && performance.getEntriesByType('navigation')[0].loadEventEnd > 0`
	if n.Click {
		loaded += ` && window.__interactive > 0`
	}
	if err := p.Wait(ctx, loaded); err != nil {
		return Sample{}, fmt.Errorf("%s never showed content: %w", url, err)
	}
	if revisit {
		// Away and back: a new document, so the timings are the second load's.
		for _, step := range []struct {
			url, cond string
			then      func()
		}{
			{"about:blank", `location.href === 'about:blank'`, between},
			{url, loaded, nil},
		} {
			if err := b.call(ctx, p.session, "Page.navigate", map[string]any{"url": step.url}, nil); err != nil {
				return Sample{}, err
			}
			if err := p.Wait(ctx, step.cond); err != nil {
				return Sample{}, fmt.Errorf("%s never showed content again: %w", url, err)
			}
			if step.then != nil {
				step.then()
			}
		}
	}
	// The largest paint may still come; the last requests too.
	time.Sleep(500 * time.Millisecond)
	raw, err := p.Eval(ctx, fmt.Sprintf(collectScript, n.Latency))
	if err != nil {
		return Sample{}, err
	}
	var out Sample
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return Sample{}, fmt.Errorf("%s: %w", raw, err)
	}
	if out.Ready == 0 {
		return Sample{}, errors.New("no content in #root")
	}
	return out, nil
}
