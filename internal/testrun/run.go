// Package testrun is udone test: it serves the app and its tests as udone
// dev does, runs each test file in udone's own JavaScript engine, and the
// tests that ask for the browser (browser: true) in a page of a headless
// browser, and prints how the tests went as go test does.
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
	Dev     dev.Options
	Files   []string // the test files, relative to the app, slash-separated
	Run     string   // a regular expression the names of the tests to run match
	Browser string   // the executable; empty: found, if any
	// AllBrowser runs every test in the browser, not only those that ask
	// for it.
	AllBrowser bool
	// Timeout ends a test file's run in the engine, or its page, that has
	// not finished by then.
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
// order, and returns ErrFailed if one failed. Without a browser, the tests
// that ask for one are skipped, unless o.Browser or o.AllBrowser asks for
// it.
func Run(ctx context.Context, o Options) (err error) {
	if _, err := regexp.Compile(o.Run); err != nil {
		return fmt.Errorf("-run: %w", err)
	}
	exe, noBrowser := FindBrowser(o.Browser, runtime.GOOS)
	if noBrowser != nil && (o.Browser != "" || o.AllBrowser) {
		return noBrowser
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
		err = errors.Join(err, <-served)
	}()

	browsers := &lazyBrowser{ctx: ctx, exe: exe, noBrowser: noBrowser, log: o.logf}
	defer func() { err = errors.Join(err, browsers.stop()) }()
	if o.AllBrowser {
		// It starts while the server makes its import map.
		if _, err := browsers.get(); err != nil {
			return err
		}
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
	var eng *engine
	if !o.AllBrowser {
		if eng, err = newEngine(ctx, origin); err != nil {
			return err
		}
	}

	results := make([]chan fileResult, len(o.Files))
	for i := range results {
		results[i] = make(chan fileResult, 1)
	}
	run := runner{o: o, origin: origin, eng: eng, browsers: browsers,
		engines: make(chan struct{}, runtime.NumCPU()), slots: make(chan struct{}, parallel)}
	for i, file := range o.Files {
		go func() { results[i] <- run.file(ctx, file, pages[file]) }()
	}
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

// runner runs test files, each in the engine, then what is left of it in
// the browser.
type runner struct {
	o        Options
	origin   string
	eng      *engine // nil with AllBrowser
	browsers *lazyBrowser
	engines  chan struct{} // engines at once
	slots    chan struct{} // pages at once
}

// acquire takes one of slots, or reports false when ctx ends first.
func acquire(ctx context.Context, slots chan struct{}) bool {
	select {
	case slots <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

// file runs the test file named file: in the engine, then, if it has tests
// that ask for the browser, or with AllBrowser, in a page.
func (r runner) file(ctx context.Context, file string, p *page) fileResult {
	res := fileResult{file: file}
	select {
	case <-p.ended: // the server could not serve it
		res.events = p.said()
		return res
	default:
	}
	var forBrowser []string
	if r.eng != nil {
		if !acquire(ctx, r.engines) {
			res.ended = "stopped"
			return res
		}
		start := time.Now()
		fileCtx, cancel := context.WithTimeout(ctx, r.o.Timeout)
		err := r.eng.run(fileCtx, file, r.o.Run, func(e testapi.Event) {
			switch e.Type {
			case "browser":
				forBrowser = append(forBrowser, e.Name)
				return
			case "start":
				e.Where = "engine"
			}
			res.events = append(res.events, browserHint(e, r.origin))
		})
		cancel()
		<-r.engines
		res.elapsed = time.Since(start)
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			res.ended = fmt.Sprintf("timed out after %s in udone's engine", r.o.Timeout)
			return res
		case err != nil:
			res.ended = "udone's engine failed: " + err.Error()
			return res
		case len(forBrowser) == 0 || slices.ContainsFunc(res.events, func(e testapi.Event) bool { return e.Type == "load" }):
			return res
		}
		if r.browsers.exe == "" {
			for _, name := range forBrowser {
				res.events = append(res.events, testapi.Event{Type: "skip", Name: name,
					Text: "it asks for the browser, and there is none: " + r.browsers.noBrowser.Error()})
			}
			return res
		}
		// The page's events follow; its done ends the file.
		res.events = slices.DeleteFunc(res.events, func(e testapi.Event) bool { return e.Type == "done" })
	}
	if !acquire(ctx, r.slots) {
		res.ended = "stopped"
		return res
	}
	defer func() { <-r.slots }()
	b, err := r.browsers.get()
	if err != nil {
		res.ended = "the browser did not start: " + err.Error()
		return res
	}
	page := r.o.runPage(ctx, b, r.origin, file, p, r.eng == nil)
	res.events = append(res.events, page.events...)
	res.elapsed += page.elapsed
	res.ended = page.ended
	return res
}

// runPage runs the test file named file in a page of b, every test with
// all, else those that ask for the browser, and waits until it ends, times
// out or ctx is done.
func (o Options) runPage(ctx context.Context, b *browser, origin, file string, p *page, all bool) fileResult {
	start := time.Now()
	q := url.Values{"file": {file}}
	if o.Run != "" {
		q.Set("run", o.Run)
	}
	if all {
		q.Set("all", "")
	}
	r := fileResult{file: file}
	closePage, err := b.open(ctx, origin+dev.PagePath+"?"+q.Encode())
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
	for _, e := range p.said() {
		if e.Type == "start" {
			e.Where = "browser"
		}
		r.events = append(r.events, e)
	}
	return r
}

// lazyBrowser starts the browser when a test first needs it.
type lazyBrowser struct {
	ctx       context.Context
	exe       string // empty: none found
	noBrowser error  // why none was found
	log       func(format string, args ...any)

	once sync.Once
	b    *browser
	err  error
}

func (l *lazyBrowser) get() (*browser, error) {
	l.once.Do(func() {
		if l.exe == "" {
			l.err = l.noBrowser
			return
		}
		start := time.Now()
		l.b, l.err = startBrowser(l.ctx, l.exe)
		if l.err == nil {
			l.log("browser %s started in %s", filepath.Base(l.exe), time.Since(start).Round(time.Millisecond))
		}
	})
	return l.b, l.err
}

// stop stops the browser, if it started.
func (l *lazyBrowser) stop() error {
	l.once.Do(func() { l.err = errors.New("udone test has ended") }) // none starts after
	if l.b == nil {
		return nil
	}
	return l.b.stop()
}

func (o Options) logf(format string, args ...any) {
	if o.Verbose && o.Log != nil {
		_, _ = fmt.Fprintf(o.Log, "udone test: "+format+"\n", args...) // not actionable: only timings
	}
}
