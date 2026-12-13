package testrun

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
			said := strings.TrimSpace(b.stderr.String())
			if said != "" {
				said = ":\n" + said
			}
			return "", fmt.Errorf("the browser exited (%s) before it listened%s", b.cmd.ProcessState, said)
		case <-ctx.Done():
			return "", fmt.Errorf("the browser did not listen for the DevTools protocol: %w", ctx.Err())
		case <-tick.C:
		}
	}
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
// share no storage, and returns a function that closes both.
func (b *browser) open(ctx context.Context, url string) (func(), error) {
	var bc struct {
		BrowserContextID string `json:"browserContextId"`
	}
	if err := b.cdp.call(ctx, "Target.createBrowserContext", nil, &bc); err != nil {
		return nil, err
	}
	dispose := func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = b.cdp.call(ctx, "Target.disposeBrowserContext", map[string]any{"browserContextId": bc.BrowserContextID}, nil) // closes its pages; not actionable
	}
	if err := b.cdp.call(ctx, "Target.createTarget", map[string]any{"url": url, "browserContextId": bc.BrowserContextID}, nil); err != nil {
		dispose()
		return nil, err
	}
	return dispose, nil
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
	if b.cmd != nil && b.cmd.Process != nil {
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
