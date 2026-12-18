package dev

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strings"
)

// ownPaths are the paths udone dev serves itself, which no proxy prefix may
// take.
var ownPaths = []string{"/src/", "/@udone/"}

// route sends the requests whose path starts with prefix to origin.
type route struct {
	prefix   string
	origin   string
	keepHost bool // the backend gets the page's Host
	proxy    *httputil.ReverseProxy
}

// proxy is package.json's udone.proxy, longest prefix first.
type proxy []route

// newProxy reads udone.proxy, which maps path prefixes to origins, each a
// string or Vite's object form (see readOrigin). An origin written "$NAME" is
// the environment variable NAME, as getenv gives it; when it is unset or
// empty, its prefix is not proxied.
func newProxy(declared map[string]json.RawMessage, getenv func(string) string, log *slog.Logger) (proxy, error) {
	var p proxy
	for _, prefix := range slices.Sorted(maps.Keys(declared)) {
		if !strings.HasPrefix(prefix, "/") {
			return nil, fmt.Errorf("package.json: udone.proxy %q: a prefix is a path, starting with /", prefix)
		}
		for _, own := range ownPaths {
			if strings.HasPrefix(own, prefix) || strings.HasPrefix(prefix, own) {
				return nil, fmt.Errorf("package.json: udone.proxy %q: udone dev serves %s itself; proxy paths outside %s", prefix, own, strings.Join(ownPaths, " and "))
			}
		}
		origin, keepHost, err := readOrigin(prefix, declared[prefix])
		if err != nil {
			return nil, err
		}
		what := fmt.Sprintf("%q", origin)
		if name, ok := strings.CutPrefix(origin, "$"); ok {
			origin = getenv(name)
			if origin == "" {
				log.Info("proxy: off", "prefix", prefix, "because", "$"+name+" is unset")
				continue
			}
			what = fmt.Sprintf("$%s, %q,", name, origin)
		}
		target, err := url.Parse(origin)
		if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" ||
			(target.Path != "" && target.Path != "/") || target.User != nil || target.RawQuery != "" || target.Fragment != "" {
			return nil, fmt.Errorf("package.json: udone.proxy %q: %s is not an origin, such as http://127.0.0.1:8080", prefix, what)
		}
		target.Path = ""
		p = append(p, route{prefix: prefix, origin: target.String(), keepHost: keepHost, proxy: reverseProxy(prefix, target, keepHost, log)})
	}
	slices.SortFunc(p, func(a, b route) int { return len(b.prefix) - len(a.prefix) })
	return p, nil
}

// viteOptions are the keys of Vite's proxy options that udone takes.
var viteOptions = []string{"target", "changeOrigin", "ws"}

// readOrigin reads a prefix's origin, written as a string, or as Vite writes
// it, {"target": origin}, with ws true if at all. keepHost is true when
// changeOrigin is false: the backend then gets the page's Host, as behind a
// reverse proxy that keeps it. Unset, as for a string, the backend gets its
// own. Any other key of Vite's, such as rewrite, is an error that names it.
func readOrigin(prefix string, raw json.RawMessage) (origin string, keepHost bool, err error) {
	if err := json.Unmarshal(raw, &origin); err == nil {
		return origin, false, nil
	}
	var options map[string]json.RawMessage
	if err := json.Unmarshal(raw, &options); err != nil || options == nil {
		return "", false, fmt.Errorf("package.json: udone.proxy %q: %s is not an origin, such as \"http://127.0.0.1:8080\"", prefix, bytes.TrimSpace(raw))
	}
	var unknown []string
	for _, key := range slices.Sorted(maps.Keys(options)) {
		if !slices.Contains(viteOptions, key) {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		return "", false, fmt.Errorf("package.json: udone.proxy %q: udone takes target, changeOrigin and ws, not %s; it sends the request as it came, path and all, to target", prefix, strings.Join(unknown, ", "))
	}
	if err := json.Unmarshal(options["target"], &origin); err != nil || origin == "" {
		return "", false, fmt.Errorf("package.json: udone.proxy %q: target is the origin, a string such as \"http://127.0.0.1:8080\"", prefix)
	}
	if value, ok := options["changeOrigin"]; ok {
		var change bool
		if json.Unmarshal(value, &change) != nil {
			return "", false, fmt.Errorf("package.json: udone.proxy %q: changeOrigin is %s: write true, for the backend's own Host, or false, for the page's", prefix, bytes.TrimSpace(value))
		}
		keepHost = !change
	}
	if value, ok := options["ws"]; ok {
		if on := false; json.Unmarshal(value, &on) != nil || !on {
			return "", false, fmt.Errorf("package.json: udone.proxy %q: ws is %s: WebSocket upgrades always pass through; take it out", prefix, bytes.TrimSpace(value))
		}
	}
	return origin, keepHost, nil
}

// reverseProxy sends requests to target with their path and query, as Vite's
// server.proxy does: Host is target's, as with changeOrigin, or the page's
// when keepHost is set, and the page's goes in X-Forwarded-Host either way.
// A WebSocket upgrade passes through.
func reverseProxy(prefix string, target *url.URL, keepHost bool, log *slog.Logger) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			if keepHost {
				r.Out.Host = r.In.Host
			}
			r.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() != nil {
				return // the page has gone
			}
			log.Warn("proxy", "path", r.URL.Path, "to", target.String(), "err", err)
			http.Error(w, "udone dev proxies "+prefix+" to "+target.String()+", which did not answer: "+err.Error(), http.StatusBadGateway)
		},
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
}

// match is the route for a request's path, if any.
func (p proxy) match(path string) (route, bool) {
	for _, r := range p {
		if strings.HasPrefix(path, r.prefix) {
			return r, true
		}
	}
	return route{}, false
}
