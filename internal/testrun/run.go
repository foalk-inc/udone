// Package testrun is udone test: it serves the app and its tests as udone
// dev does, opens each test file in a page of a headless browser, and
// prints how the tests went as go test does.
package testrun

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/url"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/testapi"
)

// Options say what to test and how.
type Options struct {
	// Dev is the app, as udone dev serves it; its Tests are set by Run.
	Dev   dev.Options
	Files []string // the test files, relative to the app, slash-separated
	Run   string   // a regular expression the names of the tests to run match
	// Browser is UDONE_BROWSER, the DevTools endpoint of a running browser
	// to run the tests in. Empty: udone starts chrome-headless-shell, which
	// it keeps in Dev.CacheDir.
	Browser string
	// Timeout ends a test file's page that has not finished by then; 0, never.
	Timeout  time.Duration
	Parallel int // pages at once; 0: up to 4, fewer on fewer CPUs
	Verbose  bool
	Out      io.Writer // for the results
	Log      io.Writer // for the timings, with Verbose
}

// ErrFailed is what Run returns when a test failed, once it has said so.
var ErrFailed = errors.New("tests failed")

// Find lists the test files of the app at appDir, relative to it and
// slash-separated, in order.
func Find(appDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(filepath.Join(appDir, "src"), func(name string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && name == filepath.Join(appDir, "src") {
			return fs.SkipAll
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(appDir, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if compat.HiddenAppPath(rel) {
				return fs.SkipDir
			}
			return nil
		}
		if compat.IsTest(rel) && !compat.HiddenAppPath(rel) {
			files = append(files, rel)
		}
		return nil
	})
	return files, err
}

// page holds what the page of one test file has said.
type page struct {
	mu     sync.Mutex
	events []testapi.Event
	ended  chan struct{} // closed on done or closed
	once   sync.Once
}

func (p *page) add(e testapi.Event) {
	p.mu.Lock()
	p.events = append(p.events, e)
	p.mu.Unlock()
	if e.Type == "done" || e.Type == "closed" {
		p.once.Do(func() { close(p.ended) })
	}
}

func (p *page) said() []testapi.Event {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.events)
}

// Run runs the tests of o.Files, printing how each file went to o.Out in
// order, and returns ErrFailed if one failed.
func Run(ctx context.Context, o Options) (err error) {
	if _, err := regexp.Compile(o.Run); err != nil {
		return fmt.Errorf("-run: %w", err)
	}
	var endpoint *url.URL
	if o.Browser != "" {
		if endpoint, err = parseEndpoint(o.Browser); err != nil {
			return err
		}
	}
	parallel := o.Parallel
	if parallel <= 0 {
		parallel = min(4, runtime.NumCPU())
	}
	pages := make(map[string]*page, len(o.Files))
	for _, file := range o.Files {
		pages[file] = &page{ended: make(chan struct{})}
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	origin := "http://" + ln.Addr().String()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ready := make(chan struct{})
	served := make(chan error, 1)
	start := time.Now()
	serveOptions := o.Dev
	serveOptions.Tests = &dev.Tests{
		Files:  o.Files,
		Report: func(file string, e testapi.Event) { pages[file].add(e) },
		Ready:  func() { close(ready) },
	}
	go func() { served <- dev.Serve(ctx, ln, serveOptions) }()
	defer func() {
		cancel()
		if e := <-served; !errors.Is(e, context.Canceled) { // canceled just above
			err = errors.Join(err, e)
		}
	}()

	// The browser starts while the server makes its import map.
	b, err := o.browser(ctx, endpoint)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, b.stop()) }()
	if o.Verbose {
		var version struct {
			Product string `json:"product"`
		}
		_ = b.cdp.call(ctx, "Browser.getVersion", nil, &version) // not actionable: only for the log
		o.logf("browser %s ready in %s", version.Product, time.Since(start).Round(time.Millisecond))
	}
	select {
	case <-ready:
		o.logf("server ready in %s", time.Since(start).Round(time.Millisecond))
	case err := <-served:
		served <- err // for the deferred wait
		return err
	case <-ctx.Done():
		return ctx.Err()
	}

	results := make([]chan fileResult, len(o.Files))
	for i := range results {
		results[i] = make(chan fileResult, 1)
	}
	slots := make(chan struct{}, parallel)
	go func() {
		for i, file := range o.Files {
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			go func() {
				defer func() { <-slots }()
				results[i] <- o.runFile(ctx, b, origin, file, pages[file])
			}()
		}
	}()
	failed := false
	for i := range o.Files {
		var r fileResult
		select {
		case r = <-results[i]:
		case <-ctx.Done():
			return ctx.Err()
		}
		text, ok := report(r, origin, o.Verbose)
		failed = failed || !ok
		if _, err := io.WriteString(o.Out, text); err != nil {
			return err
		}
	}
	o.logf("%d files in %s", len(o.Files), time.Since(start).Round(time.Millisecond))
	if failed {
		_, err := fmt.Fprintln(o.Out, "FAIL")
		return errors.Join(err, ErrFailed)
	}
	return nil
}

// browser connects to the browser at endpoint, or, if it is nil, starts
// chrome-headless-shell, fetching it first if the cache lacks it.
func (o Options) browser(ctx context.Context, endpoint *url.URL) (*browser, error) {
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
	exe, err := s.fetch(ctx, o.Dev.CacheDir, func() {
		fetched = true
		o.notef("downloading chrome-headless-shell %s for %s (about 130 MB, once)", s.version, s.platform)
	})
	if err != nil {
		return nil, err
	}
	if fetched {
		o.logf("chrome-headless-shell downloaded, checked and unpacked in %s", time.Since(start).Round(time.Millisecond))
	}
	extra, why := sandboxArgs(runtime.GOOS)
	if why != "" {
		o.notef("the browser runs without its sandbox: %s", why)
	}
	return startBrowser(ctx, exe, extra)
}

// runFile runs the test file named file in a page of b, and waits until it
// ends, times out or ctx is done.
func (o Options) runFile(ctx context.Context, b *browser, origin, file string, p *page) fileResult {
	start := time.Now()
	q := url.Values{"file": {file}}
	if o.Run != "" {
		q.Set("run", o.Run)
	}
	r := fileResult{file: file}
	select {
	case <-p.ended: // the server could not serve it
		r.events = p.said()
		return r
	default:
	}
	closePage, err := b.open(ctx, origin+dev.PagePath+"?"+q.Encode())
	if err != nil {
		r.ended = "the browser did not open the page: " + err.Error()
	} else {
		var timedOut <-chan time.Time // never, with no timeout
		if o.Timeout > 0 {
			timeout := time.NewTimer(o.Timeout)
			defer timeout.Stop()
			timedOut = timeout.C
		}
		select {
		case <-p.ended:
		case <-timedOut:
			r.ended = fmt.Sprintf("timed out after %s", o.Timeout)
		case <-ctx.Done():
			r.ended = "stopped"
		}
		closePage()
	}
	r.elapsed = time.Since(start)
	r.events = p.said()
	return r
}

// notef says what the user should know however the tests go.
func (o Options) notef(format string, args ...any) {
	if o.Log != nil {
		_, _ = fmt.Fprintf(o.Log, "udone test: "+format+"\n", args...) // not actionable: only a note
	}
}

func (o Options) logf(format string, args ...any) {
	if o.Verbose && o.Log != nil {
		_, _ = fmt.Fprintf(o.Log, "udone test: "+format+"\n", args...) // not actionable: only timings
	}
}
