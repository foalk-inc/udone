package check

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/foalk-inc/udone/internal/tsgo/json"
	"github.com/foalk-inc/udone/internal/tsgo/lsp"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// uriRemap maps the app's virtual node_modules, which the compiler sees, to
// the lock's package tree in the cache, where the files are, and back. An
// editor opens the files the server points it at, so a URI of a package's
// file goes out as the cache's and comes back as the virtual one.
type uriRemap struct {
	app, tree string // paths with slashes
	foldCase  bool
}

func (r *uriRemap) replace(path, from, to string) (string, bool) {
	if path == "" || from == "" || to == "" {
		return "", false
	}
	if r.same(path, from) {
		return to, true
	}
	if len(path) > len(from) && path[len(from)] == '/' && r.same(path[:len(from)], from) {
		return to + path[len(from):], true
	}
	return "", false
}

func (r *uriRemap) same(a, b string) bool {
	if r.foldCase {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func (r *uriRemap) outward(path string) (string, bool) {
	return r.replace(path, r.app+"/node_modules", r.tree)
}

func (r *uriRemap) inward(path string) (string, bool) {
	return r.replace(path, r.tree, r.app+"/node_modules")
}

// uri rewrites a file URI whose file is found by find.
func (r *uriRemap) uri(s string, find func(string) (string, bool)) string {
	u, err := url.Parse(s)
	if err != nil || !strings.EqualFold(u.Scheme, "file") {
		return s
	}
	path := u.Path
	if u.Host != "" {
		path = "//" + u.Host + path
	} else if rest, ok := strings.CutPrefix(path, "/"); ok && len(rest) >= 2 && isLetter(rest[0]) && rest[1] == ':' {
		path = rest // /C:/... is C:/... on Windows
	}
	to, ok := find(path)
	if !ok {
		return s
	}
	if u.Host != "" {
		rest, ok := strings.CutPrefix(to, "//"+u.Host)
		if !ok {
			return s
		}
		return "file://" + u.Host + escapedPath(rest)
	}
	if len(to) >= 2 && isLetter(to[0]) && to[1] == ':' {
		to = "/" + to
	}
	return "file://" + escapedPath(to)
}

func isLetter(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

func escapedPath(path string) string {
	return (&url.URL{Path: path}).EscapedPath()
}

// URIKeys are the fields of the protocol whose string value is a URI. A
// string anywhere else, such as hover text, is left as it is.
var uriKeys = map[string]bool{
	"uri":       true,
	"targetUri": true,
	"oldUri":    true,
	"newUri":    true,
	"rootUri":   true,
	"scopeUri":  true,
	"baseUri":   true,
}

// uriKeyedMaps are objects whose keys are URIs.
var uriKeyedMaps = map[string]bool{
	"changes":          true, // WorkspaceEdit
	"relatedDocuments": true, // diagnostic reports
}

func (r *uriRemap) rewriteJSON(data []byte, find func(string) (string, bool)) []byte {
	if len(data) == 0 {
		return data
	}
	dec := stdjson.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return data // let the message's unmarshal report it
	}
	nv, changed := r.rewriteValue(v, find)
	if !changed {
		return data
	}
	var buf bytes.Buffer
	enc := stdjson.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(nv); err != nil {
		return data
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

func (r *uriRemap) rewriteValue(v any, find func(string) (string, bool)) (any, bool) {
	switch x := v.(type) {
	case map[string]any:
		changed := false
		for k, val := range x {
			if uriKeys[k] {
				if s, ok := val.(string); ok {
					if ns := r.uri(s, find); ns != s {
						x[k] = ns
						changed = true
					}
				}
				continue
			}
			if uriKeyedMaps[k] {
				if m, ok := val.(map[string]any); ok {
					nm, c := r.rewriteURIMap(m, find)
					if c {
						x[k] = nm
						changed = true
					}
					continue
				}
			}
			if nv, c := r.rewriteValue(val, find); c {
				x[k] = nv
				changed = true
			}
		}
		return x, changed
	case []any:
		changed := false
		for i, val := range x {
			if nv, c := r.rewriteValue(val, find); c {
				x[i] = nv
				changed = true
			}
		}
		return x, changed
	}
	return v, false
}

func (r *uriRemap) rewriteURIMap(m map[string]any, find func(string) (string, bool)) (map[string]any, bool) {
	out := make(map[string]any, len(m))
	changed := false
	for k, val := range m {
		nk := r.uri(k, find)
		if nk != k {
			changed = true
		}
		if nv, c := r.rewriteValue(val, find); c {
			val = nv
			changed = true
		}
		out[nk] = val
	}
	if !changed {
		return m, false
	}
	return out, true
}

// remapReader reads protocol messages, mapping URIs from the editor back to
// the app's virtual node_modules.
type remapReader struct {
	r     *lsproto.BaseReader
	remap *uriRemap
}

var _ lsp.Reader = (*remapReader)(nil)

func (r *remapReader) Read() (*lsproto.Message, error) {
	data, err := r.r.Read()
	if err != nil {
		return nil, err
	}
	data = r.remap.rewriteJSON(data, r.remap.inward)
	req := &lsproto.Message{}
	if err := json.Unmarshal(data, req); err != nil {
		if errors.Is(err, lsproto.ErrorCodeInvalidParams) {
			return req, fmt.Errorf("%w: %w", lsproto.ErrorCodeInvalidParams, err)
		}
		return nil, fmt.Errorf("%w: %w", lsproto.ErrorCodeInvalidRequest, err)
	}
	return req, nil
}

// remapWriter receives the server's framed messages and maps the URIs of the
// app's virtual node_modules to the cache tree before they go out.
type remapWriter struct {
	w     io.Writer
	remap *uriRemap
	buf   []byte
}

var _ io.Writer = (*remapWriter)(nil)

func (w *remapWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	for {
		headerEnd := bytes.Index(w.buf, []byte("\r\n\r\n"))
		if headerEnd < 0 {
			break
		}
		length, err := contentLength(w.buf[:headerEnd])
		if err != nil {
			return 0, err
		}
		frameEnd := headerEnd + 4 + length
		if len(w.buf) < frameEnd {
			break
		}
		body := w.buf[headerEnd+4 : frameEnd]
		out := w.remap.rewriteJSON(body, w.remap.outward)
		if bytes.Equal(out, body) {
			if _, err := w.w.Write(w.buf[:frameEnd]); err != nil {
				return 0, err
			}
		} else {
			if _, err := io.WriteString(w.w, fmt.Sprintf("Content-Length: %d\r\n\r\n", len(out))); err != nil {
				return 0, err
			}
			if _, err := w.w.Write(out); err != nil {
				return 0, err
			}
		}
		n := copy(w.buf, w.buf[frameEnd:])
		w.buf = w.buf[:n]
	}
	return len(p), nil
}

func contentLength(header []byte) (int, error) {
	for _, line := range bytes.Split(header, []byte("\r\n")) {
		if key, value, ok := bytes.Cut(line, []byte(":")); ok && bytes.EqualFold(bytes.TrimSpace(key), []byte("Content-Length")) {
			length, err := strconv.Atoi(string(bytes.TrimSpace(value)))
			if err != nil {
				return 0, fmt.Errorf("invalid Content-Length: %w", err)
			}
			return length, nil
		}
	}
	return 0, errors.New("message has no Content-Length")
}
