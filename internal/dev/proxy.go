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
	prefix string
	origin string
	proxy  *httputil.ReverseProxy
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
		origin, err := readOrigin(prefix, declared[prefix])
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
		p = append(p, route{prefix: prefix, origin: target.String(), proxy: reverseProxy(prefix, target, log)})
	}
	slices.SortFunc(p, func(a, b route) int { return len(b.prefix) - len(a.prefix) })
	return p, nil
}

// viteOptions are the keys of Vite's proxy options that udone takes, with what
// it does for each; it always does what changeOrigin and ws turn on.
var viteOptions = map[string]string{
	"target":       "",
	"changeOrigin": "the backend always gets its own Host",
	"ws":           "WebSocket upgrades always pass through",
}

// readOrigin reads a prefix's origin, written as a string, or as Vite writes
// it, {"target": origin}, with changeOrigin and ws true if at all. Any other
// key of Vite's, such as rewrite, is an error that names it.
func readOrigin(prefix string, raw json.RawMessage) (string, error) {
	var origin string
	if err := json.Unmarshal(raw, &origin); err == nil {
		return origin, nil
	}
	var options map[string]json.RawMessage
	if err := json.Unmarshal(raw, &options); err != nil || options == nil {
		return "", fmt.Errorf("package.json: udone.proxy %q: %s is not an origin, such as \"http://127.0.0.1:8080\"", prefix, bytes.TrimSpace(raw))
	}
	var unknown []string
	for _, key := range slices.Sorted(maps.Keys(options)) {
		if _, ok := viteOptions[key]; !ok {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		return "", fmt.Errorf("package.json: udone.proxy %q: udone takes target, changeOrigin and ws, not %s; it sends the request as it came, path and all, to target", prefix, strings.Join(unknown, ", "))
	}
	if err := json.Unmarshal(options["target"], &origin); err != nil || origin == "" {
		return "", fmt.Errorf("package.json: udone.proxy %q: target is the origin, a string such as \"http://127.0.0.1:8080\"", prefix)
	}
	for _, key := range []string{"changeOrigin", "ws"} {
		value, ok := options[key]
		if !ok {
			continue
		}
		if on := false; json.Unmarshal(value, &on) != nil || !on {
			return "", fmt.Errorf("package.json: udone.proxy %q: %s is %s: %s; take it out", prefix, key, bytes.TrimSpace(value), viteOptions[key])
		}
	}
	return origin, nil
}

// reverseProxy sends requests to target with their path and query, as Vite's
// server.proxy does with changeOrigin: Host is target's, and the page's goes
// in X-Forwarded-Host. A WebSocket upgrade passes through.
func reverseProxy(prefix string, target *url.URL, log *slog.Logger) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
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
