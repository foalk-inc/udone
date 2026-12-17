package lab

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foalk-inc/udone/bench/internal/browser"
)

func TestQuantile(t *testing.T) {
	tests := map[string]struct {
		sorted []float64
		q      float64
		want   float64
	}{
		"one value":      {sorted: []float64{7}, q: 0.5, want: 7},
		"min":            {sorted: []float64{1, 2, 3, 4}, q: 0, want: 1},
		"max":            {sorted: []float64{1, 2, 3, 4}, q: 1, want: 4},
		"median of even": {sorted: []float64{1, 2, 3, 4}, q: 0.5, want: 2.5},
		"first quartile": {sorted: []float64{10, 20, 30, 40, 50}, q: 0.25, want: 20},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.InDelta(t, tt.want, quantile(tt.sorted, tt.q), 1e-9)
		})
	}
}

func TestMedian_DoesNotSort(t *testing.T) {
	v := []float64{3, 1, 2}
	assert.Equal(t, 2.0, median(v))
	assert.Equal(t, []float64{3, 1, 2}, v)
}

func TestSummarize(t *testing.T) {
	assert.Equal(t, Stats{Median: 100, P25: 100, P75: 100, CV: 0, Max: 100}, Summarize([]float64{100, 100, 100, 100}))
	assert.Equal(t, Stats{Median: 5, P25: 5, P75: 5, CV: 0, Max: 5}, Summarize([]float64{5}), "one run has no spread")

	got := Summarize([]float64{2, 4, 4, 4, 5, 5, 7, 9})
	assert.Equal(t, 9.0, got.Max)
	assert.InDelta(t, 4.5, got.Median, 1e-9)
	assert.InDelta(t, 42.76, got.CV, 0.01) // sample standard deviation 2.138 over the mean 5
}

func TestBootstrapDifference(t *testing.T) {
	slow := []float64{100, 101, 99, 100, 102, 98, 100, 101, 99, 100}
	fast := []float64{50, 51, 49, 50, 52, 48, 50, 51, 49, 50}

	low, high := bootstrapDifference(slow, fast)
	assert.Less(t, high, 0.0, "the interval of a clear gain excludes 0")
	assert.Less(t, low, high)

	low, high = bootstrapDifference(slow, slow)
	assert.LessOrEqual(t, low, 0.0, "the same runs against themselves include 0")
	assert.GreaterOrEqual(t, high, 0.0)
}

func TestMetrics(t *testing.T) {
	a := []browser.Sample{{Ready: 1000, LCP: 1200, Requests: 65, Bytes: 845000, Waves: 10}, {Ready: 1000, LCP: 1200, Requests: 65, Bytes: 845000, Waves: 10}}
	b := []browser.Sample{{Ready: 500, LCP: 600, Requests: 65, Bytes: 854000, Waves: 1}, {Ready: 500, LCP: 600, Requests: 65, Bytes: 854000, Waves: 1}}

	byName := map[string]Metric{}
	for _, m := range metrics(a, b) {
		byName[m.Name] = m
	}
	require.Len(t, byName, 5)
	assert.InDelta(t, -50, byName["ready"].Change, 1e-9)
	assert.InDelta(t, -50, byName["lcp"].Change, 1e-9)
	assert.InDelta(t, 0, byName["requests"].Change, 1e-9)
	assert.InDelta(t, 1.065, byName["transferred"].Change, 0.001)
	assert.InDelta(t, -90, byName["roundTrips"].Change, 1e-9)
	assert.Equal(t, "ms", byName["ready"].Unit)

	assert.Empty(t, metrics(a, nil), "a variant whose every load stalled has nothing to compare")
}

func TestMetrics_Interactive(t *testing.T) {
	a := []browser.Sample{{Ready: 1000, LCP: 1200, Interactive: 1100}, {Ready: 1000, LCP: 1200, Interactive: 1100}}
	b := []browser.Sample{{Ready: 1000, LCP: 300, Interactive: 1210}, {Ready: 1000, LCP: 300, Interactive: 1210}}

	got := metrics(a, b)

	require.Len(t, got, 6)
	assert.Equal(t, "interactive", got[2].Name, "after the times to content")
	assert.Equal(t, "ms", got[2].Unit)
	assert.InDelta(t, 10, got[2].Change, 1e-9)
}

func TestPercentOf(t *testing.T) {
	assert.Equal(t, 50.0, percentOf(1, 2))
	assert.Equal(t, 0.0, percentOf(1, 0), "JSON has no infinity")
}

func TestReport_JSON(t *testing.T) {
	r := Report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Runs: 3, A: "plain", B: "preload", Stalled: map[string]int{"preload": 1},
		Metrics: []Metric{{Name: "ready", Unit: "ms", A: Stats{Median: 2}, B: Stats{Median: 1}, Change: -50}}}

	data, err := json.Marshal(r)
	require.NoError(t, err)
	// The site reads these names.
	assert.JSONEq(t, `{"date":"","browser":"Chrome/1","protocol":"h2","rttMs":50,"mbps":20,"runs":3,"a":"plain","b":"preload","stalled":{"preload":1},
		"metrics":[{"name":"ready","unit":"ms","a":{"median":2,"p25":0,"p75":0,"cv":0,"max":0},
		"b":{"median":1,"p25":0,"p75":0,"cv":0,"max":0},"change":-50,"low":0,"high":0}]}`, string(data))
}

func TestReport_String(t *testing.T) {
	r := Report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Runs: 3, A: "plain", B: "preload", Stalled: map[string]int{},
		Metrics: []Metric{{Name: "ready", A: Stats{Median: 886}, B: Stats{Median: 604}, Change: -31.9, Low: -32.8, High: -30.9}}}

	out := r.String()
	assert.Contains(t, out, "h2, rtt 50 ms, 20 Mbit/s, first visit, 3 runs per variant")
	assert.Contains(t, out, "preload (median")
	assert.Contains(t, out, "-31.9% [-32.8%, -30.9%]")
}

// script is a script long enough to compress.
var script = strings.Repeat("export const a = 1;\n", 100)

// testSite writes an app below root and a package tree below tree, as the
// benchmarks lay them out.
func testSite(tb testing.TB) (root, tree string) {
	tb.Helper()
	root, tree = tb.TempDir(), tb.TempDir()
	files := map[string]string{
		filepath.Join(root, "vite", "index.html"):                 "<!doctype html><script type=module src=./assets/a.js></script>",
		filepath.Join(root, "vite", "assets", "a.js"):             script,
		filepath.Join(root, "udone", "src", "main.1a2b3c4d.js"):   script,
		filepath.Join(root, "udone", "src", "plain.js"):           script,
		filepath.Join(root, "udone", "src", "style.1a2b3c4d.css"): "p{color:red}",
		filepath.Join(tree, "react", "index.js"):                  "export default 'react';",
		filepath.Join(tree, "@scope", "pkg", "dist", "m.js"):      "export const m = 1;",
	}
	for name, body := range files {
		require.NoError(tb, os.MkdirAll(filepath.Dir(name), 0o755))
		require.NoError(tb, os.WriteFile(name, []byte(body), 0o644))
	}
	return root, tree
}

func TestSite_ServeHTTP(t *testing.T) {
	root, tree := testSite(t)
	s, err := load(root, tree, false)
	require.NoError(t, err)
	const (
		js   = "text/javascript; charset=utf-8"
		app  = "no-cache"
		year = "public, max-age=31536000, immutable"
	)
	tests := map[string]struct {
		path   string
		gzip   bool
		status int
		body   string
		typ    string
		cache  string
	}{
		"app script, gzipped": {path: "/udone/src/plain.js", gzip: true, status: http.StatusOK,
			body: script, typ: js, cache: app},
		"app script, plain": {path: "/udone/src/plain.js", status: http.StatusOK,
			body: script, typ: js, cache: app},
		"script named by its hash": {path: "/udone/src/main.1a2b3c4d.js", gzip: true, status: http.StatusOK,
			body: script, typ: js, cache: year},
		"style sheet named by its hash": {path: "/udone/src/style.1a2b3c4d.css", status: http.StatusOK,
			body: "p{color:red}", typ: "text/css", cache: year},
		"vite asset": {path: "/vite/assets/a.js", gzip: true, status: http.StatusOK,
			body: script, typ: js, cache: year},
		"page by name, with no redirect": {path: "/vite/index.html", gzip: true, status: http.StatusOK,
			body: "<!doctype html><script type=module src=./assets/a.js></script>", typ: "text/html", cache: app},
		"page by its directory": {path: "/vite/", gzip: true, status: http.StatusOK,
			body: "<!doctype html><script type=module src=./assets/a.js></script>", typ: "text/html", cache: app},
		"package": {path: "/npm/react@19.2.0/index.js", gzip: true, status: http.StatusOK,
			body: "export default 'react';", typ: js, cache: year},
		"scoped package": {path: "/npm/@scope/pkg@1.0.0/dist/m.js", gzip: true, status: http.StatusOK,
			body: "export const m = 1;", typ: js, cache: year},
		"missing page":    {path: "/vite/assets/b.js", gzip: true, status: http.StatusNotFound},
		"missing package": {path: "/npm/react@19.2.0/missing.js", gzip: true, status: http.StatusNotFound},
		"dot-dot stays inside root": {path: "/../udone/src/plain.js", gzip: true, status: http.StatusOK,
			body: script, typ: js, cache: app},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.URL.Path = tt.path
			if tt.gzip {
				req.Header.Set("Accept-Encoding", "gzip, deflate, br")
			}
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
			if tt.status != http.StatusOK {
				return
			}
			assert.True(t, strings.HasPrefix(rec.Header().Get("Content-Type"), tt.typ), rec.Header().Get("Content-Type"))
			assert.Equal(t, tt.cache, rec.Header().Get("Cache-Control"))
			assert.Equal(t, "Accept-Encoding", rec.Header().Get("Vary"))
			if !tt.gzip {
				assert.Empty(t, rec.Header().Get("Content-Encoding"))
				assert.Equal(t, tt.body, rec.Body.String())
				return
			}
			assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
			assert.Equal(t, tt.body, gunzip(t, rec.Body.Bytes()))
		})
	}
}

func TestSite_ServeHTTP_Brotli(t *testing.T) {
	root, tree := testSite(t)
	tests := map[string]struct {
		br       bool // the site serves brotli
		accept   string
		encoding string
	}{
		"brotli to a browser that accepts it":    {br: true, accept: "gzip, deflate, br, zstd", encoding: "br"},
		"gzip to a browser that accepts only it": {br: true, accept: "gzip", encoding: "gzip"},
		"plain to a browser that accepts none":   {br: true, accept: "", encoding: ""},
		"a coding with a weight":                 {br: true, accept: "gzip;q=0.5, br;q=1.0", encoding: "br"},
		"not a coding that only contains br":     {br: true, accept: "gzip, xbr", encoding: "gzip"},
		"gzip from a site that does not serve brotli, whatever the browser accepts": {
			br: false, accept: "gzip, deflate, br, zstd", encoding: "gzip"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s, err := load(root, tree, tt.br)
			require.NoError(t, err)
			bodies := map[string]string{"/udone/src/plain.js": script, "/npm/react@19.2.0/index.js": "export default 'react';"}
			for p, body := range bodies {
				req := httptest.NewRequest(http.MethodGet, p, nil)
				req.Header.Set("Accept-Encoding", tt.accept)
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, req)

				require.Equal(t, http.StatusOK, rec.Code)
				assert.Equal(t, tt.encoding, rec.Header().Get("Content-Encoding"), p)
				assert.Equal(t, "Accept-Encoding", rec.Header().Get("Vary"))
				assert.Equal(t, body, decode(t, tt.encoding, rec.Body.Bytes()), p)
			}
		})
	}
}

func TestLoad_Brotli(t *testing.T) {
	root, tree := testSite(t)

	gz, err := load(root, tree, false)
	require.NoError(t, err)
	br, err := load(root, tree, true)
	require.NoError(t, err)

	for p, f := range gz.pages {
		assert.Nil(t, f.brotli, "a gzip site compresses nothing with brotli: %s", p)
		assert.Equal(t, f.gzipped, br.pages[p].gzipped, "the same gzip either way: %s", p)
	}
	plain := br.pages["/udone/src/plain.js"]
	assert.Less(t, len(plain.brotli), len(plain.plain), "text is smaller with brotli")
}

func TestSite_ServeHTTP_NotModified(t *testing.T) {
	root, tree := testSite(t)
	s, err := load(root, tree, false)
	require.NoError(t, err)

	first := httptest.NewRecorder()
	s.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/udone/src/plain.js", nil))
	modified := first.Header().Get("Last-Modified")
	require.NotEmpty(t, modified, "a no-cache file is revalidated by its date")

	req := httptest.NewRequest(http.MethodGet, "/udone/src/plain.js", nil)
	req.Header.Set("If-Modified-Since", modified)
	req.Header.Set("Accept-Encoding", "gzip")
	again := httptest.NewRecorder()
	s.ServeHTTP(again, req)
	assert.Equal(t, http.StatusNotModified, again.Code)
	assert.Empty(t, again.Body.Bytes())
}

func TestLoad_NoTree(t *testing.T) {
	root, _ := testSite(t)
	s, err := load(root, "", false)
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/npm/react@19.2.0/index.js", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestLoad_MissingRoot(t *testing.T) {
	_, err := load(filepath.Join(t.TempDir(), "missing"), "", false)
	assert.Error(t, err)
}

func TestServe(t *testing.T) {
	root, tree := testSite(t)
	cert, _, err := Certificate()
	require.NoError(t, err)
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	require.NoError(t, err)
	pool := x509.NewCertPool()
	pool.AddCert(leaf)

	tests := map[string]struct {
		http1 bool
		proto string
	}{
		"HTTP/2":        {http1: false, proto: "HTTP/2.0"},
		"HTTP/1.1 only": {http1: true, proto: "HTTP/1.1"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			port := freePort(t)
			srv, err := Serve(root, tree, port, tt.http1, false, cert)
			require.NoError(t, err)
			defer func() { _ = srv.Close() }() // not actionable: the test is over

			client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}, ForceAttemptHTTP2: true}}
			req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://127.0.0.1:%d/npm/react@19.2.0/index.js", port), nil)
			require.NoError(t, err)
			req.Header.Set("Accept-Encoding", "gzip") // set by hand, so the client leaves the body as sent
			resp, err := client.Do(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }() // not actionable: the body is read
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			assert.Equal(t, tt.proto, resp.Proto)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Equal(t, "gzip", resp.Header.Get("Content-Encoding"))
			assert.Equal(t, "export default 'react';", gunzip(t, body))
		})
	}
}

// freePort is a port nothing listens on, for a server that takes a number.
func freePort(tb testing.TB) int {
	tb.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(tb, err)
	port := ln.Addr().(*net.TCPAddr).Port
	require.NoError(tb, ln.Close())
	return port
}

func gunzip(tb testing.TB, b []byte) string {
	tb.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(b))
	require.NoError(tb, err)
	got, err := io.ReadAll(zr)
	require.NoError(tb, err)
	return string(got)
}

// decode is body as it was before it was sent with encoding: "gzip", "br" or
// "" for none.
func decode(tb testing.TB, encoding string, body []byte) string {
	tb.Helper()
	switch encoding {
	case "gzip":
		return gunzip(tb, body)
	case "br":
		got, err := io.ReadAll(brotli.NewReader(bytes.NewReader(body)))
		require.NoError(tb, err)
		return string(got)
	}
	return string(body)
}

func TestServeDeploy(t *testing.T) {
	before, after := t.TempDir(), t.TempDir()
	for dir, body := range map[string]string{before: "old", after: "new"} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "vite"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "vite", "index.html"), []byte(body), 0o644))
	}
	cert, _, err := Certificate()
	require.NoError(t, err)
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	require.NoError(t, err)
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	port := freePort(t)
	srv, deploy, err := ServeDeploy(before, after, port, false, false, cert)
	require.NoError(t, err)
	defer func() { _ = srv.Close() }() // not actionable: the test is over
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}, ForceAttemptHTTP2: true}}
	page := func() string {
		resp, err := client.Get(fmt.Sprintf("https://127.0.0.1:%d/vite/", port))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }() // not actionable: the body is read
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.Equal(t, "no-cache", resp.Header.Get("Cache-Control"), "served as Serve serves it")
		return string(body)
	}

	assert.Equal(t, "old", page(), "the first build until the release")
	deploy.Release()
	assert.Equal(t, "new", page(), "the same URL, on the same connection, after it")
	deploy.Rollback()
	assert.Equal(t, "old", page())
}

func TestServeDeploy_MissingAfter(t *testing.T) {
	root, _ := testSite(t)
	cert, _, err := Certificate()
	require.NoError(t, err)

	_, _, err = ServeDeploy(root, filepath.Join(t.TempDir(), "missing"), freePort(t), false, false, cert)
	assert.Error(t, err)
}

func TestReport_Changed(t *testing.T) {
	r := Report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Repeat: true, Changed: true, Runs: 3, A: "vite", B: "udone", Stalled: map[string]int{}}

	assert.Contains(t, r.String(), "returning visit after a change")
	data, err := json.Marshal(r)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"repeat":true,"changed":true`, "the site reads these names")
}

func TestReport_Brotli(t *testing.T) {
	r := Report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Encoding: "br", Runs: 3, A: "vite", B: "udone", Stalled: map[string]int{}}

	assert.Contains(t, r.String(), "h2, br, rtt 50 ms")
	data, err := json.Marshal(r)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"encoding":"br"`, "the site reads this name")

	r.Encoding = ""
	data, err = json.Marshal(r)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "encoding", "a gzip row keeps its shape")
}

func TestContentType(t *testing.T) {
	tests := map[string]string{
		"a.js":  "text/javascript; charset=utf-8",
		"a.mjs": "text/javascript; charset=utf-8",
		"a.css": "text/css; charset=utf-8",
	}
	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, want, contentType(name, nil))
		})
	}
}
