package check

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"fmt"
	"net/url"
	stdpath "path"
	"strings"

	"github.com/foalk-inc/udone/internal/tsgo/json"
	"github.com/foalk-inc/udone/internal/tsgo/lsp"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// uriRewrite rewrites the URIs of local files in protocol messages between
// the app's node_modules, which the compiler sees, and the lock's package
// tree in the cache, where the files are. An editor opens the files the
// server points it at, so a URI of a package's file goes out as the tree's
// and comes back as the one in node_modules.
type uriRewrite struct {
	// find is the path that a path stands for, or the path itself.
	find func(string) string
	// needle is in every message with a path that find maps, or empty when
	// any message may have one.
	needle string
	fold   bool // file names are compared case-insensitively
}

// outwardRewrite is the rewrite of the server's messages to the editor: from
// the app's node_modules, as o sees it, to the package tree.
func outwardRewrite(o *overlay) *uriRewrite {
	return &uriRewrite{find: o.real, needle: "node_modules", fold: !o.UseCaseSensitiveFileNames()}
}

// inwardRewrite is the rewrite of the editor's messages to the server: from
// the package tree back to the app's node_modules, as o sees it. The needle
// is the tree's last name, which a URI has as it is unless it has characters
// a URI escapes.
func inwardRewrite(o *overlay) *uriRewrite {
	needle := stdpath.Base(o.tree)
	if url.PathEscape(needle) != needle {
		needle = ""
	}
	return &uriRewrite{find: o.virtual, needle: needle, fold: !o.UseCaseSensitiveFileNames()}
}

// uri is s with its path mapped by find, if it is the URI of a local file.
func (r *uriRewrite) uri(s string) string {
	u, err := url.Parse(s)
	if err != nil || !strings.EqualFold(u.Scheme, "file") || u.Host != "" {
		return s
	}
	path := u.Path
	if rest, ok := strings.CutPrefix(path, "/"); ok && len(rest) >= 2 && isLetter(rest[0]) && rest[1] == ':' {
		path = rest // /C:/... is C:/... on Windows
	}
	to := r.find(path)
	if to == path {
		return s
	}
	if len(to) >= 2 && isLetter(to[0]) && to[1] == ':' {
		to = "/" + to
	}
	return "file://" + escapedPath(to)
}

// isLetter reports whether b is an ASCII letter, as a drive is named.
func isLetter(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

// escapedPath is path as a URI writes it.
func escapedPath(path string) string {
	return (&url.URL{Path: path}).EscapedPath()
}

// uriKeys are the fields of the protocol whose string value is a URI. A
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

// rewriteJSON is the message data with its URIs rewritten, or data itself
// when none changes. A message without the needle is not decoded at all:
// most, such as a keystroke's, have no URI to rewrite.
func (r *uriRewrite) rewriteJSON(data []byte) []byte {
	if len(data) == 0 || !r.mayHave(data) {
		return data
	}
	dec := stdjson.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return data // let the message's unmarshal report it
	}
	nv, changed := r.rewriteValue(v)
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

// mayHave reports whether data has the needle, as file names are compared.
func (r *uriRewrite) mayHave(data []byte) bool {
	if r.needle == "" {
		return true
	}
	needle := []byte(r.needle)
	if !r.fold {
		return bytes.Contains(data, needle)
	}
	for i := 0; i+len(needle) <= len(data); i++ {
		if bytes.EqualFold(data[i:i+len(needle)], needle) {
			return true
		}
	}
	return false
}

// rewriteValue is v, decoded JSON, with its URIs rewritten, and whether any
// was.
func (r *uriRewrite) rewriteValue(v any) (any, bool) {
	switch x := v.(type) {
	case map[string]any:
		changed := false
		for k, val := range x {
			if uriKeys[k] {
				if s, ok := val.(string); ok {
					if ns := r.uri(s); ns != s {
						x[k] = ns
						changed = true
					}
				}
				continue
			}
			if uriKeyedMaps[k] {
				if m, ok := val.(map[string]any); ok {
					if nm, c := r.rewriteURIMap(m); c {
						x[k] = nm
						changed = true
					}
					continue
				}
			}
			if nv, c := r.rewriteValue(val); c {
				x[k] = nv
				changed = true
			}
		}
		return x, changed
	case []any:
		changed := false
		for i, val := range x {
			if nv, c := r.rewriteValue(val); c {
				x[i] = nv
				changed = true
			}
		}
		return x, changed
	}
	return v, false
}

// rewriteURIMap is m, an object keyed by URIs, with its keys and values
// rewritten, and whether any was.
func (r *uriRewrite) rewriteURIMap(m map[string]any) (map[string]any, bool) {
	out := make(map[string]any, len(m))
	changed := false
	for k, val := range m {
		nk := r.uri(k)
		if nk != k {
			changed = true
		}
		if nv, c := r.rewriteValue(val); c {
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
// the app's node_modules.
type remapReader struct {
	r       *lsproto.BaseReader
	rewrite *uriRewrite
}

var _ lsp.Reader = (*remapReader)(nil)

// Read reads the next message. It is a copy of the Read of lsp.ToReader's
// reader, which is not exported, with the message's URIs rewritten before it
// is unmarshaled.
func (r *remapReader) Read() (*lsproto.Message, error) {
	data, err := r.r.Read()
	if err != nil {
		return nil, err
	}
	data = r.rewrite.rewriteJSON(data)
	req := &lsproto.Message{}
	if err := json.Unmarshal(data, req); err != nil {
		if errors.Is(err, lsproto.ErrorCodeInvalidParams) {
			return req, fmt.Errorf("%w: %w", lsproto.ErrorCodeInvalidParams, err)
		}
		return nil, fmt.Errorf("%w: %w", lsproto.ErrorCodeInvalidRequest, err)
	}
	return req, nil
}

// remapWriter writes protocol messages, mapping the URIs of the app's
// node_modules to the package tree before they go out.
type remapWriter struct {
	w *lsproto.BaseWriter
	// plain is lsp.ToWriter's writer, for a message that does not marshal:
	// it fails with the error the server answers such a response with, which
	// is not exported.
	plain   lsp.Writer
	rewrite *uriRewrite
}

var _ lsp.Writer = (*remapWriter)(nil)

// Write writes msg, with its URIs rewritten.
func (w *remapWriter) Write(msg *lsproto.Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return w.plain.Write(msg)
	}
	return w.w.Write(w.rewrite.rewriteJSON(data))
}
