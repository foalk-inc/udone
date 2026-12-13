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
	"os"
	"strconv"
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
	Dev     dev.Options
	Files   []string // the test files, relative to the app, slash-separated
	Run     string   // a regular expression the names of the tests to run match
	Browser string   // the executable; empty: found
	// Timeout ends a test file's page that has not finished by then.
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
	remote := os.Getenv("UDONE_BROWSER")
	var exe string
	switch {
	case remote != "":
	case os.Getenv("UDONE_FETCH_SHELL") != "":
		exe, err = fetchShell(ctx, o.logf)
	default:
		exe, err = FindBrowser(o.Browser, runtime.GOOS)
	}
	if err != nil {
		return err
	}
	parallel := o.Parallel
	if parallel <= 0 {
		parallel = min(4, runtime.NumCPU())
	}
	pages := make(map[string]*page, len(o.Files))
	for _, file := range o.Files {
		pages[file] = &page{ended: make(chan struct{})}
	}

	ln, err := testListen()
	if err != nil {
		return err
	}
	local := "http://127.0.0.1:" + strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	origin := local
	if h := os.Getenv("UDONE_TEST_HOST"); h != "" {
		origin = "http://" + net.JoinHostPort(h, strconv.Itoa(ln.Addr().(*net.TCPAddr).Port))
	}
	push := os.Getenv("UDONE_PUSH") != ""
	if push {
		origin = pushedOrigin
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ready := make(chan struct{})
	served := make(chan error, 1)
	start := time.Now()
	serveOptions := o.Dev
	serveOptions.AllowHost = os.Getenv("UDONE_TEST_HOST")
	serveOptions.Tests = &dev.Tests{
		Files:  o.Files,
		Report: func(file string, e testapi.Event) { pages[file].add(e) },
		Ready:  func() { close(ready) },
	}
	go func() { served <- dev.Serve(ctx, ln, serveOptions) }()
	defer func() {
		cancel()
		err = errors.Join(err, <-served)
	}()

	// The browser starts while the server makes its import map.
	var b *browser
	if remote != "" {
		b, err = connectBrowser(ctx, remote)
		exe = remote
	} else {
		b, err = startBrowser(ctx, exe)
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, b.stop()) }()
	o.logf("browser %s started in %s", filepath.Base(exe), time.Since(start).Round(time.Millisecond))
	var version struct {
		Product string `json:"product"`
	}
	if b.cdp.call(ctx, "Browser.getVersion", nil, &version) == nil {
		o.logf("browser version %s", version.Product)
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
				results[i] <- o.runFile(ctx, b, origin, local, push, file, pages[file])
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

// runFile runs the test file named file in a page of b, and waits until it
// ends, times out or ctx is done.
func (o Options) runFile(ctx context.Context, b *browser, origin, local string, push bool, file string, p *page) fileResult {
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
	var closePage func()
	var err error
	if push {
		closePage, err = b.openPushed(ctx, origin+dev.PagePath+"?"+q.Encode(), local, p)
	} else {
		closePage, err = b.open(ctx, origin+dev.PagePath+"?"+q.Encode())
	}
	if err != nil {
		r.ended = "the browser did not open the page: " + err.Error()
	} else {
		timeout := time.NewTimer(o.Timeout)
		select {
		case <-p.ended:
		case <-timeout.C:
			r.ended = fmt.Sprintf("timed out after %s", o.Timeout)
		case <-ctx.Done():
			r.ended = "stopped"
		}
		timeout.Stop()
		closePage()
	}
	r.elapsed = time.Since(start)
	r.events = p.said()
	return r
}

func (o Options) logf(format string, args ...any) {
	if (o.Verbose || os.Getenv("UDONE_TIMINGS") != "") && o.Log != nil {
		_, _ = fmt.Fprintf(o.Log, "udone test: "+format+"\n", args...) // not actionable: only timings
	}
}
