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
	"time"
)

// Where Chrome, Edge and Chromium install, by GOOS. Each path starts with
// the environment variable it is below, if any, as $NAME.
var installed = map[string][]string{
	"windows": {
		`$ProgramFiles\Google\Chrome\Application\chrome.exe`,
		`$ProgramFiles(x86)\Google\Chrome\Application\chrome.exe`,
		`$LocalAppData\Google\Chrome\Application\chrome.exe`,
		`$ProgramFiles(x86)\Microsoft\Edge\Application\msedge.exe`,
		`$ProgramFiles\Microsoft\Edge\Application\msedge.exe`,
	},
	"darwin": {
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	},
}

// onPath are the names Chrome, Chromium and Edge go by on the PATH.
var onPath = []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable", "chrome", "msedge"}

// candidates are the paths a browser may be installed at on goos, in the
// order they are tried, with the variables of getenv expanded. A path below
// a variable that is not set is left out.
func candidates(goos string, getenv func(string) string) []string {
	var paths []string
	for _, p := range installed[goos] {
		if rest, ok := strings.CutPrefix(p, "$"); ok {
			name, below, _ := strings.Cut(rest, `\`)
			dir := getenv(name)
			if dir == "" {
				continue
			}
			p = dir + `\` + below
		}
		paths = append(paths, p)
	}
	return paths
}

// findBrowser is the executable of the browser named, a path or a name on
// the PATH, or, when name is empty, of the first Chrome, Edge or Chromium
// installed.
func findBrowser(name, goos string, getenv func(string) string, stat func(string) error, lookPath func(string) (string, error)) (string, error) {
	if name != "" {
		if stat(name) == nil {
			return name, nil
		}
		found, err := lookPath(name)
		if err != nil {
			return "", fmt.Errorf("-browser %s: no such file, and none of that name on the PATH", name)
		}
		return found, nil
	}
	for _, p := range candidates(goos, getenv) {
		if stat(p) == nil {
			return p, nil
		}
	}
	for _, n := range onPath {
		if found, err := lookPath(n); err == nil {
			return found, nil
		}
	}
	return "", errors.New("no Chrome, Edge or Chromium found: install one, or pass -browser with the path of its executable")
}

// FindBrowser is findBrowser on this machine.
func FindBrowser(name, goos string) (string, error) {
	return findBrowser(name, goos, os.Getenv, func(p string) error {
		info, err := os.Stat(p)
		if err == nil && info.IsDir() {
			return errors.New("a directory")
		}
		return err
	}, exec.LookPath)
}

// browser is a headless Chromium with a profile of its own, driven over
// the DevTools protocol.
type browser struct {
	cmd     *exec.Cmd
	exited  chan struct{} // closed once the process has ended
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
func browserArgs(dir string) []string {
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
	if os.Geteuid() == 0 { // in a container as root, as Playwright's image runs
		args = append(args, "--no-sandbox")
	}
	args = append(args, strings.Fields(os.Getenv("UDONE_BROWSER_ARGS"))...)
	return append(args, "about:blank")
}

// startBrowser starts the browser at exe, headless with a new profile, and
// connects to it. stop ends it and removes the profile, also when it fails
// to start.
func startBrowser(ctx context.Context, exe string) (*browser, error) {
	profile, err := os.MkdirTemp("", "udone-browser-*")
	if err != nil {
		return nil, err
	}
	b := &browser{profile: profile, exited: make(chan struct{})}
	// Not CommandContext: stop asks the browser to close first, so that it
	// lets go of the profile.
	b.cmd = exec.Command(exe, browserArgs(profile)...)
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
			return "", fmt.Errorf("the browser exited (%s) before it listened", b.cmd.ProcessState)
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
// profile, failing if it cannot.
func (b *browser) stop() error {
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
