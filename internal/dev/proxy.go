package dev

import (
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

// newProxy reads udone.proxy, which maps path prefixes to origins. An origin
// written "$NAME" is the environment variable NAME, as getenv gives it; when
// it is unset or empty, its prefix is not proxied.
func newProxy(declared map[string]string, getenv func(string) string, log *slog.Logger) (proxy, error) {
	var p proxy
	for _, prefix := range slices.Sorted(maps.Keys(declared)) {
		origin := declared[prefix]
		if !strings.HasPrefix(prefix, "/") {
			return nil, fmt.Errorf("package.json: udone.proxy %q: a prefix is a path, starting with /", prefix)
		}
		for _, own := range ownPaths {
			if strings.HasPrefix(own, prefix) || strings.HasPrefix(prefix, own) {
				return nil, fmt.Errorf("package.json: udone.proxy %q: udone dev serves %s itself; proxy paths outside %s", prefix, own, strings.Join(ownPaths, " and "))
			}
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
