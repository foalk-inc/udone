package dev

import (
	"context"
	_ "embed"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/tailwind"
)

//go:embed client.js
var clientJS []byte

//go:embed refresh.js
var refreshJS string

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

// withHotContext gives a module the import.meta.hot that its code expects.
func withHotContext(id, code string) string {
	if !strings.Contains(code, "import.meta.hot") {
		return code
	}
	return `import { createHotContext as __udoneHot } from "/@udone/client";` +
		`import.meta.hot = __udoneHot(` + quote(id) + `);` + code
}

// quote renders s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}

// watch reports what changes under src/, and index.html, to the pages until
// ctx is done.
func (s *server) watch(ctx context.Context) {
	src := newSources(s.dir, s.app, s.log)
	defer func() {
		if err := src.Close(); err != nil {
			s.log.Debug("watch", "err", err) // not actionable: the server is stopping
		}
	}()
	broken := false // the last refresh failed, so the page may be stale
	src.run(ctx, func(name string) {
		m, code, read := s.change(ctx, name)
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
		// Tailwind's CSS holds the classes the sources use, so any change
		// to them can change it. A reload fetches it anyway.
		if s.styles != nil && (m.Type == "update" || m.Type == "css") {
			for _, id := range s.tailwindSheets() {
				if id != m.ID {
					s.clients.send(ctx, message{Type: "css", ID: id})
				}
			}
		}
	})
}

// tailwindSheets lists the style sheets under src that Tailwind compiles, as
// the page names them.
func (s *server) tailwindSheets() []string {
	names, err := tailwind.Sheets(s.app)
	if err != nil {
		s.log.Debug("tailwind", "err", err) // the next change tries again
	}
	ids := make([]string, len(names))
	for i, name := range names {
		ids[i] = "/" + name
	}
	return ids
}

// change is the message for the pages after the source named name changed,
// with its module as the import map walk reads it, if read.
func (s *server) change(ctx context.Context, name string) (m message, code string, read bool) {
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
	case (ext == ".js" || ext == ".mjs") && strings.HasPrefix(name, "src/"):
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
