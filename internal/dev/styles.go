package dev

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"sync"
)

// styleWatcher runs Tailwind on a style sheet in its watch mode until ctx is
// done, calling built with the CSS of each build and failed with the error of
// each that fails. With poll, Tailwind polls for changes.
type styleWatcher interface {
	Watch(ctx context.Context, file string, poll bool, built func(css []byte), failed func(error)) error
}

// sheets keeps one Tailwind running in watch mode for each style sheet a page
// has asked for, and the CSS it made last. Tailwind finds the changes to the
// app itself; a sheet whose CSS changes is passed to changed, for the pages to
// load it again. A page asks again for a sheet when it reloads, which then
// costs nothing.
type sheets struct {
	ctx     context.Context // the server's: Tailwind outlives the request that started it
	watcher styleWatcher
	changed func(name string)
	log     *slog.Logger

	mu      sync.Mutex
	running map[string]*sheet
	poll    bool // file notifications do not arrive, so Tailwind polls
	wg      sync.WaitGroup
}

// sheet is one Tailwind running on a style sheet.
type sheet struct {
	stop    context.CancelFunc
	ready   chan struct{} // closed at the end of the first build, failed or not
	settled bool          // ready is closed
	css     []byte        // of the last build that did not fail
	err     error         // of the first build, if it failed and none has done since
}

// css returns the CSS of the sheet named name, starting Tailwind on it if
// none is running, and waiting for its first build.
func (ss *sheets) css(ctx context.Context, name string) ([]byte, error) {
	for {
		ss.mu.Lock()
		sh := ss.running[name]
		if sh == nil {
			sh = ss.start(name, nil)
		}
		ss.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-sh.ready:
		}
		ss.mu.Lock()
		// Stopped before its first build, as when Tailwind starts again to
		// poll: the one in its place builds the sheet.
		if now := ss.running[name]; now != nil && now != sh {
			ss.mu.Unlock()
			continue
		}
		css, err := sh.css, sh.err
		ss.mu.Unlock()
		return css, err
	}
}

// start runs Tailwind on the sheet named name. With last, the sheet is one
// started again, whose CSS is served until its first build. ss.mu is held.
func (ss *sheets) start(name string, last *sheet) *sheet {
	ctx, stop := context.WithCancel(ss.ctx)
	sh := &sheet{stop: stop, ready: make(chan struct{})}
	if last != nil && last.settled {
		sh.css, sh.err, sh.settled = last.css, last.err, true
		close(sh.ready)
	}
	ss.running[name] = sh
	ss.log.Info("tailwind: watching", "file", name, "poll", ss.poll)
	poll := ss.poll
	ss.wg.Go(func() {
		err := ss.watcher.Watch(ctx, name, poll, func(css []byte) { ss.built(name, sh, css) }, func(err error) { ss.failed(name, sh, err) })
		if ctx.Err() != nil {
			// Stopped. A request that waits for the first build asks the
			// Tailwind in its place, if there is one, or has this error.
			ss.mu.Lock()
			defer ss.mu.Unlock()
			if !sh.settled {
				sh.err = fmt.Errorf("tailwindcss %s stopped", name)
				sh.settle()
			}
			return
		}
		// Tailwind ended by itself, or never started: the next request starts it again.
		ss.failed(name, sh, err)
		ss.mu.Lock()
		defer ss.mu.Unlock()
		if ss.running[name] == sh {
			delete(ss.running, name)
		}
	})
	return sh
}

// built takes the CSS of a build of the sheet named name.
func (ss *sheets) built(name string, sh *sheet, css []byte) {
	ss.mu.Lock()
	if ss.running[name] != sh {
		ss.mu.Unlock()
		return // of a Tailwind that was stopped
	}
	if sh.settled && sh.err == nil && bytes.Equal(css, sh.css) {
		ss.mu.Unlock()
		return // Tailwind builds after any change, but the classes may be the same
	}
	pages := sh.settled // they have had it already, or its error
	sh.css, sh.err = css, nil
	sh.settle()
	ss.mu.Unlock()
	if pages {
		ss.changed(name)
	}
}

// failed takes the error of a build of the sheet named name. The CSS of the
// last build is served still; a page does not show why a style sheet failed.
func (ss *sheets) failed(name string, sh *sheet, err error) {
	ss.log.Error("tailwind", "file", name, "err", err)
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if !sh.settled {
		sh.err = err
		sh.settle()
	}
}

func (sh *sheet) settle() {
	if !sh.settled {
		sh.settled = true
		close(sh.ready)
	}
}

// keep stops Tailwind on each sheet that uses reports no longer needs it,
// such as one that was removed.
func (ss *sheets) keep(uses func(name string) bool) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	for name, sh := range ss.running {
		if !uses(name) {
			ss.log.Info("tailwind: stopped", "file", name)
			sh.stop()
			delete(ss.running, name)
		}
	}
}

// usePolling has Tailwind poll for changes from now on, starting again each
// that is running, as file notifications do not arrive. It warns once.
func (ss *sheets) usePolling() {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if ss.poll {
		return
	}
	ss.poll = true
	ss.log.Warn("tailwind: polling, as file notifications do not arrive here; on WSL, an app in the Linux file system (such as ~/) gets them")
	for name, sh := range ss.running {
		sh.stop()
		ss.start(name, sh)
	}
}

// wait waits for each Tailwind to end, once the server's context is done.
func (ss *sheets) wait() {
	ss.wg.Wait()
}
