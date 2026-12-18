package dev

import (
	"context"
	_ "embed"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/hot"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/viteenv"
)

//go:embed client.js
var devClient string

// clientJS is the page's HMR client: hot.js, then what is the dev server's
// own, which reaches the server by a WebSocket.
var clientJS = []byte(hot.Module + "\n" + devClient)

type message struct {
	Type    string `json:"type"` // update, css, reload, error
	ID      string `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

// hub holds the pages connected for HMR.
type hub struct {
	log *slog.Logger

	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

func (h *hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil) // rejects other origins
	if err != nil {
		return // Accept has answered the request
	}
	h.add(conn)
	defer h.remove(conn)
	<-conn.CloseRead(r.Context()).Done()
}

func (h *hub) add(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns[conn] = true
}

func (h *hub) remove(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, conn)
}

func (h *hub) send(ctx context.Context, m message) {
	h.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(h.conns))
	for conn := range h.conns {
		conns = append(conns, conn)
	}
	h.mu.Unlock()
	for _, conn := range conns {
		wctx, cancel := context.WithTimeout(ctx, time.Second)
		if err := wsjson.Write(wctx, conn, m); err != nil {
			h.log.Warn("hmr: send failed", "err", err)
		}
		cancel()
	}
}

// quote renders s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}

// watch reports what changes under src/, in the local packages, index.html
// and the env files to the pages until ctx is done.
func (s *server) watch(ctx context.Context) {
	src := newSources(s.dir, s.locals, s.app, s.log)
	src.globs = s.globPatterns
	defer func() {
		if err := src.Close(); err != nil {
			s.log.Debug("watch", "err", err) // not actionable: the server is stopping
		}
	}()
	broken := false // the last refresh failed, so the page may be stale
	// The .env files are in the app's own directory, not under src/.
	src.onEvent = func(name string) {
		if !strings.HasPrefix(name, "src/") {
			s.envChanges.Add(1)
		}
		// The resolver keeps what package.json's "exports" and "imports" gave.
		if name == "package.json" || name == "" {
			s.files.Store(nil)
		}
	}
	defer s.envWatched.Store(false)
	s.envWatched.Store(src.notified())
	polling := func() {
		s.envWatched.Store(false)
		if s.sheets != nil {
			s.sheets.usePolling()
		}
	}
	src.run(ctx, func(name string) {
		if envFile(name) {
			// A scan may find the change with no notification for it: the
			// files are looked at again before the reload asks for modules.
			s.envChanges.Add(1)
			// Every module may read import.meta.env, as served before.
			if slices.Contains(s.plugins, viteenv.Plugin) {
				s.log.Info("hmr: reload", "id", "/"+name)
				s.clients.send(ctx, message{Type: "reload"})
			}
			return
		}
		if src.globbed(name) {
			// What a glob gives, a module, text or URL, and which files it lists,
			// is written into the modules that call it, which only a reload reruns.
			s.files.Store(nil) // the file may be new, or gone, as in change
			s.log.Info("hmr: reload", "id", "/"+name)
			s.clients.send(ctx, message{Type: "reload"})
			return
		}
		m, code, read := s.change(ctx, name)
		if path.Ext(name) == ".css" && s.sheets != nil {
			s.sheets.keep(func(name string) bool {
				uses, err := tailwind.UsesFile(s.app, name)
				return err == nil && uses
			})
			// Tailwind sees the change too, and the page is told when its CSS
			// is ready; told now, the page would load the CSS before it. An
			// error, as of a CSS module, Tailwind does not build.
			if tracked, err := tailwind.TrackedSheets(s.app); err == nil && tracked[name] && m.Type != "error" {
				return
			}
		}
		if path.Ext(name) == ".css" && m.Type != "error" {
			// A page cannot gain import map entries, so it is reloaded.
			switch updated, err := s.imports.sheetEdited(ctx, s.app, name); {
			case err != nil:
				s.log.Error("hmr: import map", "err", err)
				m, broken = message{Type: "error", Message: err.Error()}, true
			case updated:
				s.log.Info("hmr: reload")
				m, broken = message{Type: "reload"}, false
			}
		}
		if path.Ext(name) != ".css" && m.Type != "error" {
			var updated bool
			var err error
			if read {
				updated, err = s.imports.edited(ctx, name, code)
			} else {
				updated, err = s.imports.refresh(ctx)
			}
			// A page cannot gain import map entries, so it is reloaded.
			switch {
			case err != nil:
				s.log.Error("hmr: import map", "err", err)
				m, broken = message{Type: "error", Message: err.Error()}, true
			case updated || broken:
				s.log.Info("hmr: reload")
				m, broken = message{Type: "reload"}, false
			}
		}
		s.clients.send(ctx, m)
		if path.Ext(name) != ".css" {
			ask(s.checks)
		}
	}, polling)
}

// change is the message for the pages after the source named name changed,
// with its module as the import map walk reads it, if read.
func (s *server) change(ctx context.Context, name string) (m message, code string, read bool) {
	s.files.Store(nil) // a file may be new, or gone: the folders are listed anew
	start := time.Now()
	id := "/" + name
	switch ext := path.Ext(name); {
	case compat.IsCSSModule(name):
		// The page swaps the sheet, unless the classes it gives changed,
		// which only the module that imports it has.
		served, ok := s.cssClasses.Load(name)
		if _, classes, err := s.cssModule(name); err != nil {
			s.log.Error("hmr: css module", "id", id, "err", err)
			return message{Type: "error", ID: id, Message: id + "\n" + err.Error()}, "", false
		} else if ok && served != classes {
			s.log.Info("hmr: reload", "id", id)
			return message{Type: "reload"}, "", false
		}
		s.log.Info("hmr: css", "id", id)
		return message{Type: "css", ID: id}, "", false
	case ext == ".css":
		s.log.Info("hmr: css", "id", id)
		return message{Type: "css", ID: id}, "", false
	case (ext == ".js" || ext == ".mjs") && (strings.HasPrefix(name, "src/") || isLocal(name)):
		if source, err := fs.ReadFile(s.app, name); err == nil {
			code, read = string(source), true
			if _, err := s.module(name, code); err != nil {
				s.log.Error("hmr: import", "id", id, "err", err)
				return message{Type: "error", ID: id, Message: id + "\n" + err.Error()}, "", false
			}
			if strings.Contains(code, "import.meta.hot") {
				s.log.Info("hmr: update", "id", id, "took", time.Since(start).Round(time.Millisecond))
				return message{Type: "update", ID: id}, code, true
			}
		}
	case importmap.Compiled(ext):
		source, err := fs.ReadFile(s.app, name)
		if err != nil {
			return message{Type: "reload"}, "", false
		}
		code, err = s.c.Compile(ctx, path.Base(name), source)
		if err == nil {
			// For its errors, which the page then shows.
			_, err = s.module(name, code)
		}
		if err != nil {
			s.log.Error("hmr: compile", "id", id, "err", err)
			return message{Type: "error", ID: id, Message: id + "\n" + err.Error()}, "", false
		}
		if strings.Contains(code, "import.meta.hot") {
			s.log.Info("hmr: update", "id", id, "took", time.Since(start).Round(time.Millisecond))
			return message{Type: "update", ID: id}, code, true
		}
		read = true
	}
	s.log.Info("hmr: reload", "id", id)
	return message{Type: "reload"}, code, read
}
