package dev

import (
	"context"
	"errors"
	"html"
	"io"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strconv"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/testapi"
)

// Tests make Serve the server of udone test: it serves the test files too,
// and a page that runs one, with an import map that covers what the tests
// import. It neither watches the app nor writes its js.importmap.json.
type Tests struct {
	// Files are the test files, relative to the app and slash-separated.
	Files []string
	// Report receives what the page running file says, as the page says it,
	// from the goroutine of that page's WebSocket.
	Report func(file string, e testapi.Event)
	// Ready is called once the server answers.
	Ready func()
}

// PagePath is the page that runs the test file named by its query's file:
// only its tests whose names match the regular expression run, if any, and
// of those only the ones with browser: true, unless all is set.
const PagePath = "/@udone/test/page"

// HeadPath answers with what the page has in its head before its own script:
// the import map and the scripts it needs, for udone's engine to load the
// modules as the page does.
const HeadPath = "/@udone/test/head"

// forTests makes the import map the tests need, from the packages of the
// lock unpacked in pkgDir, which it fetches first. A test it cannot cover
// is reported as one that does not load.
func (m *mapping) forTests(ctx context.Context, t *Tests) error {
	if m.pkgDir == "" {
		return errors.New("udone test needs the cache: the browser loads every package from it")
	}
	if err := m.fetcher.Fetch(ctx, m.cacheDir, m.pkgDir, m.packages); err != nil {
		return err
	}
	made, skipped, err := importmap.MakeTests(ctx, m.c, m.appDir, m.pkgDir, m.packages, m.declared.Udone.Plugins, t.Files)
	if err != nil {
		return err
	}
	for file, err := range skipped {
		t.Report(file, testapi.Event{Type: "load", Error: &testapi.Error{Message: err.Error()}})
		t.Report(file, testapi.Event{Type: "done"})
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.made.Map = *made
	return nil
}

// handleTests adds what udone test needs to mux.
func (s *server) handleTests(mux *http.ServeMux, t *Tests, prefix string) {
	mux.HandleFunc("GET /@udone/"+testapi.Path, func(w http.ResponseWriter, _ *http.Request) {
		module(w, string(testapi.JS))
	})
	mux.HandleFunc("GET "+PagePath, func(w http.ResponseWriter, r *http.Request) {
		file := r.URL.Query().Get("file")
		if !slices.Contains(t.Files, file) {
			http.Error(w, quote(file)+" is not a test udone test runs", http.StatusNotFound)
			return
		}
		head, err := s.imports.head(prefix, "/@udone/")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		q := r.URL.Query()
		_, _ = io.WriteString(w, testPage(head, file, q.Get("run"), q.Has("all"))) // not actionable: the page has gone
	})
	mux.HandleFunc("GET "+HeadPath, func(w http.ResponseWriter, _ *http.Request) {
		head, err := s.imports.head(prefix, "/@udone/")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, head) // not actionable: udone test has gone
	})
	mux.HandleFunc("GET /@udone/test/ws", func(w http.ResponseWriter, r *http.Request) {
		file := r.URL.Query().Get("file")
		if !slices.Contains(t.Files, file) {
			http.Error(w, quote(file)+" is not a test udone test runs", http.StatusNotFound)
			return
		}
		conn, err := websocket.Accept(w, r, nil) // rejects other origins
		if err != nil {
			return // Accept has answered the request
		}
		defer conn.CloseNow() //nolint:errcheck // the page has gone either way
		conn.SetReadLimit(-1) // a stack, or what a test logs, can be long
		for {
			var e testapi.Event
			if err := wsjson.Read(r.Context(), conn, &e); err != nil {
				t.Report(file, testapi.Event{Type: "closed"})
				return
			}
			t.Report(file, e)
			if e.Type == "done" {
				_ = conn.Close(websocket.StatusNormalClosure, "") // not actionable: every result is in
				return
			}
		}
	})
}

// testPage is the page that runs the test file named file, with head, the
// import map, in its head: all its tests, or those with browser: true.
func testPage(head, file, run string, all bool) string {
	return "<!doctype html>\n<html><head><meta charset=\"utf-8\"><link rel=\"icon\" href=\"data:,\"><title>" + html.EscapeString(file) + "</title>" + head +
		`<script type="module">import { runFile } from "/@udone/` + testapi.Path + `"; runFile(` + quote(file) + `, ` + quote(run) + `, ` + strconv.FormatBool(all) + `);</script>` +
		"</head><body></body></html>\n"
}

// servesTest reports whether the server serves name, a test, as udone
// test's does.
func (s *server) servesTest(name string) bool {
	return s.tests != nil && compat.IsTest(name) && slices.Contains(s.tests.Files, path.Clean(name))
}

// failures logs the requests answered with an error.
type failures struct {
	http.ResponseWriter
	log  *slog.Logger
	path string
}

func (f *failures) WriteHeader(status int) {
	if status >= http.StatusBadRequest {
		f.log.Warn("request failed", "path", f.path, "status", status)
	}
	f.ResponseWriter.WriteHeader(status)
}

// Unwrap lets the WebSocket take the connection over.
func (f *failures) Unwrap() http.ResponseWriter { return f.ResponseWriter }
