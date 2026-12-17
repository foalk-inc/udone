// Package lab compares how two builds of a page load in headless Chrome, over
// an emulated network, for the benchmarks.
package lab

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"math/big"
	mathrand "math/rand/v2"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/andybalholm/brotli"

	"github.com/foalk-inc/udone/bench/internal/browser"
)

// maxStreams is how many requests a browser may have in flight on one
// HTTP/2 connection. CDNs differ: on 2026-12-10 their SETTINGS frames said
// 256 for Cloudflare, 128 for CloudFront, 100 for Fastly and Google Cloud
// Storage. Take the middle one, which is also nginx's default, not Go's 250.
const maxStreams = 128

// Serve serves the directories below root at /<name>/ and the packages of
// tree at /npm/<name>@<version>/, over HTTP/2 (or only HTTP/1.1), with no
// delay of its own. It caches as a static host and a CDN commonly do: the
// pages' files are revalidated on every use, but a file whose name carries
// its hash (see hashed) and a package, whose URL names its version, are kept
// for a year. Text is gzipped when the browser accepts
// it, or with br, brotli when the browser accepts that: browsers accept both,
// so which one is served is the caller's choice. It answers over TLS with
// cert, which the browser must trust: see Certificate.
//
// Every file is read and compressed once, before Serve returns, so the time a
// load takes is the build's and not the disk's or the compressor's: an
// output of a thousand files would otherwise pay for both a thousand times.
func Serve(root, tree string, port int, http1, br bool, cert tls.Certificate) (*http.Server, error) {
	s, err := load(root, tree, br)
	if err != nil {
		return nil, err
	}
	return listen(s, port, http1, cert)
}

// Deploy is two builds of the pages served at the same URLs, as a host serves
// them before and after a deploy: before until Release, after from then on.
type Deploy struct {
	before, after site
	live          atomic.Pointer[site]
}

// ServeDeploy serves the directories below before as Serve does, and those
// below after in their place once the Deploy it returns is released.
func ServeDeploy(before, after string, port int, http1, br bool, cert tls.Certificate) (*http.Server, *Deploy, error) {
	d := &Deploy{}
	var err error
	if d.before, err = load(before, "", br); err != nil {
		return nil, nil, err
	}
	if d.after, err = load(after, "", br); err != nil {
		return nil, nil, err
	}
	d.Rollback()
	srv, err := listen(d, port, http1, cert)
	return srv, d, err
}

// Release serves the later build.
func (d *Deploy) Release() { d.live.Store(&d.after) }

// Rollback serves the first build again.
func (d *Deploy) Rollback() { d.live.Store(&d.before) }

// ServeHTTP answers from the build that is live.
func (d *Deploy) ServeHTTP(w http.ResponseWriter, r *http.Request) { d.live.Load().ServeHTTP(w, r) }

// listen serves h over TLS on port until the server returned is closed.
func listen(h http.Handler, port int, http1 bool, cert tls.Certificate) (*http.Server, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	protocols.SetHTTP2(!http1)
	srv := &http.Server{
		Handler:           h,
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{cert}},
		Protocols:         &protocols,
		HTTP2:             &http.HTTP2Config{MaxConcurrentStreams: maxStreams},
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		// ServeTLS returns http.ErrServerClosed once srv.Close ends it; there is no other caller to tell.
		_ = srv.ServeTLS(ln, "", "") // not actionable: the server only ends with srv.Close
	}()
	return srv, nil
}

// file is one file as served: as it is, gzipped, and compressed with brotli
// if the site serves brotli.
type file struct {
	plain, gzipped, brotli []byte
	contentType            string
	modTime                time.Time
}

// site is the files Serve serves: pages by their URL path, and packages by
// <name>/<path> in the tree, since a package's URL also names its version.
type site struct {
	pages, packages map[string]file
	br              bool // brotli to a browser that accepts it, before gzip
}

// brotliQuality is that of the brotli command, and of a host that compresses
// its static files once, ahead of serving them, as this server does: the
// slowest and smallest. A host that compresses each response as it sends it
// uses a lower one, and so sends more.
const brotliQuality = brotli.BestCompression

// hashed matches the paths of files named by their content, which a host can
// keep for good: udone's scripts and style sheets (main.1a2b3c4d.js,
// style.1a2b3c4d.css), the package files below a directory named by theirs
// (udone/npm/1a2b3c4d/, @udone/npm/1a2b3c4d/ before 0.5.0), and whatever Vite writes below assets/, whose names
// all carry a hash.
var hashed = regexp.MustCompile(`(/assets/[^/]+|\.[0-9a-f]{8}\.(js|css)|/@?udone/npm/[0-9a-f]{8}/.+)$`)

var packageURL = regexp.MustCompile(`^/npm/((?:@[^/]+/)?[^/@]+)@[^/]+/(.*)$`)

// load reads and gzips every file below root and tree, and if br, compresses
// it with brotli as well. tree may be "".
func load(root, tree string, br bool) (site, error) {
	s := site{pages: map[string]file{}, packages: map[string]file{}, br: br}
	if err := readAll(root, s.pages, "/", false, br); err != nil {
		return site{}, err
	}
	if tree == "" {
		return s, nil
	}
	if err := readAll(tree, s.packages, "", true, br); err != nil {
		return site{}, err
	}
	return s, nil
}

// readAll adds every file below dir to files, at prefix and its slashed path.
// Packages are all served as scripts, as a CDN serves their modules.
func readAll(dir string, files map[string]file, prefix string, packages, br bool) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var zipped bytes.Buffer
		zw := gzip.NewWriter(&zipped)
		if _, err := zw.Write(data); err != nil {
			return err
		}
		if err := zw.Close(); err != nil {
			return err
		}
		f := file{plain: data, gzipped: zipped.Bytes(), contentType: contentType(rel, data), modTime: info.ModTime()}
		if br {
			if f.brotli, err = compressBrotli(data); err != nil {
				return err
			}
		}
		if packages {
			f.contentType = "text/javascript; charset=utf-8"
		}
		files[prefix+filepath.ToSlash(rel)] = f
		return nil
	})
}

// compressBrotli is data compressed with brotli at brotliQuality.
func compressBrotli(data []byte) ([]byte, error) {
	var out bytes.Buffer
	w := brotli.NewWriterLevel(&out, brotliQuality)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// contentType is what http.FileServer would send for name, but text/javascript
// for a script whatever the system's table of types says (Windows' may say
// text/plain).
func contentType(name string, data []byte) string {
	ext := filepath.Ext(name)
	if ext == ".js" || ext == ".mjs" { // Windows' table has .mjs as text/plain
		return "text/javascript; charset=utf-8"
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	return http.DetectContentType(data)
}

// ServeHTTP answers with a file, gzipped when the browser accepts gzip, or
// compressed with brotli when the site serves it and the browser accepts it,
// and
// with 304 to a revalidation of a file that has not changed. A path that ends
// in / is its index.html.
func (s site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Cache-Control", "no-cache")
	p := r.URL.Path
	if strings.HasSuffix(p, "/") {
		p += "index.html"
	}
	if hashed.MatchString(p) {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	f, ok := s.pages[path.Clean(p)]
	if m := packageURL.FindStringSubmatch(p); m != nil && len(s.packages) > 0 {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
		f, ok = s.packages[path.Join(m[1], m[2])]
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	h.Set("Content-Type", f.contentType)
	h.Set("Vary", "Accept-Encoding")
	body := f.plain
	accept := r.Header.Get("Accept-Encoding")
	switch {
	case s.br && accepts(accept, "br"):
		h.Set("Content-Encoding", "br")
		body = f.brotli
	case strings.Contains(accept, "gzip"):
		h.Set("Content-Encoding", "gzip")
		body = f.gzipped
	}
	http.ServeContent(w, r, "", f.modTime, bytes.NewReader(body))
}

// accepts reports whether an Accept-Encoding header names coding. Browsers
// weigh none of theirs.
func accepts(header, coding string) bool {
	for part := range strings.SplitSeq(header, ",") {
		name, _, _ := strings.Cut(part, ";")
		if strings.EqualFold(strings.TrimSpace(name), coding) {
			return true
		}
	}
	return false
}

// Certificate makes a certificate for 127.0.0.1 for one run, and the flag
// that has Chrome trust it by its key. Chrome caches nothing from a host it
// does not trust, so --ignore-certificate-errors would spoil a returning
// visit; trusted by its key, the host is cached like any other.
func Certificate() (cert tls.Certificate, chromeFlag string, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "udone bench"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	sum := sha256.Sum256(spki)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key},
		"--ignore-certificate-errors-spki-list=" + base64.StdEncoding.EncodeToString(sum[:]), nil
}

// stalled is how long a load may take before it counts as stuck, not slow.
const stalled = 10 * time.Second

// Variant is one of the two pages compared.
type Variant struct {
	Name string
	URL  string
}

// Report is what a comparison found, and what the benchmarks write as JSON.
type Report struct {
	Date     string         `json:"date"`
	Commit   string         `json:"commit,omitempty"`
	Browser  string         `json:"browser"`
	Protocol string         `json:"protocol"`
	RTT      int            `json:"rttMs"`
	Mbps     float64        `json:"mbps"`               // 0: unlimited
	Repeat   bool           `json:"repeat,omitempty"`   // a returning visit
	Changed  bool           `json:"changed,omitempty"`  // returning after the app changed and was deployed again
	Encoding string         `json:"encoding,omitempty"` // "br": text was sent with brotli; "": with gzip
	Runs     int            `json:"runs"`               // per variant, stalled ones included
	A        string         `json:"a"`                  // the variant the changes are against
	B        string         `json:"b"`
	Stalled  map[string]int `json:"stalled"`
	Metrics  []Metric       `json:"metrics"`
}

// Metric compares one measure of the two variants. Change is that of the
// median of B against A, in percent, and Low and High bound it at 95%.
type Metric struct {
	Name   string  `json:"name"`
	Unit   string  `json:"unit"`
	A      Stats   `json:"a"`
	B      Stats   `json:"b"`
	Change float64 `json:"change"`
	Low    float64 `json:"low"`
	High   float64 `json:"high"`
}

// Stats summarizes the runs of one variant.
type Stats struct {
	Median float64 `json:"median"`
	P25    float64 `json:"p25"`
	P75    float64 `json:"p75"`
	CV     float64 `json:"cv"` // percent
	Max    float64 `json:"max"`
}

// Network is the emulated connection, and the protocol and compression the
// server offers.
type Network struct {
	RTT    int     // ms; 0 with Mbps 0: no emulation
	Mbps   float64 // 0: unlimited
	HTTP1  bool
	Brotli bool // text is sent with brotli, not gzip
	Repeat bool // measure a returning visit, with the cache of a first one
	// Deploy, if set, makes the returning visit come after a deploy: the
	// first visit gets its first build, the second its later one.
	Deploy *Deploy
	// Interactive also measures when the page answers a click on the first
	// button in #root, as "interactive".
	Interactive bool
}

// Compare loads a and b runs times each, in fresh contexts and in an order
// that alternates at random, so slow drifts of the machine hit both. A load
// that takes longer than stalled, or never ends, is counted and left out.
func Compare(ctx context.Context, b *browser.Browser, a, other Variant, runs int, n Network) (Report, error) {
	emulation := browser.Network{Latency: n.RTT, BytesPerSecond: n.Mbps * 1e6 / 8, Click: n.Interactive}
	if n.Mbps == 0 {
		emulation.BytesPerSecond = -1 // the protocol's "no limit"
	}
	load := b.Load
	switch {
	case n.Deploy != nil:
		load = func(ctx context.Context, url string, e browser.Network) (browser.Sample, error) {
			n.Deploy.Rollback()
			return b.RevisitAfter(ctx, url, e, n.Deploy.Release)
		}
	case n.Repeat:
		load = b.Revisit
	}
	variants := []Variant{a, other}
	// One load of each, thrown away: the first start of Chrome is slow.
	for _, v := range variants {
		if _, err := load(ctx, v.URL, emulation); err != nil {
			return Report{}, fmt.Errorf("%s: %w", v.Name, err)
		}
	}
	results := map[string][]browser.Sample{}
	stuck := map[string]int{}
	for range runs {
		order := slices.Clone(variants)
		if mathrand.IntN(2) == 0 {
			slices.Reverse(order)
		}
		for _, v := range order {
			s, err := load(ctx, v.URL, emulation)
			if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
				stuck[v.Name]++ // never finished within Load's own limit
				continue
			}
			if err != nil {
				return Report{}, fmt.Errorf("%s: %w", v.Name, err)
			}
			if time.Duration(s.Ready*float64(time.Millisecond)) > stalled {
				stuck[v.Name]++
				continue
			}
			results[v.Name] = append(results[v.Name], s)
		}
	}
	r := Report{
		Date: time.Now().UTC().Format(time.DateOnly), Browser: b.Version, Protocol: "h2",
		RTT: n.RTT, Mbps: n.Mbps, Repeat: n.Repeat || n.Deploy != nil, Changed: n.Deploy != nil, Runs: runs, A: a.Name, B: other.Name, Stalled: stuck,
		Metrics: metrics(results[a.Name], results[other.Name]),
	}
	if n.HTTP1 {
		r.Protocol = "http/1.1"
	}
	if n.Brotli {
		r.Encoding = "br"
	}
	return r, nil
}

func metrics(a, b []browser.Sample) []Metric {
	column := func(samples []browser.Sample, f func(browser.Sample) float64) []float64 {
		out := make([]float64, len(samples))
		for i, s := range samples {
			out[i] = f(s)
		}
		return out
	}
	measures := []struct {
		name, unit string
		f          func(browser.Sample) float64
	}{
		{"ready", "ms", func(s browser.Sample) float64 { return s.Ready }},
		{"lcp", "ms", func(s browser.Sample) float64 { return s.LCP }},
		{"requests", "", func(s browser.Sample) float64 { return float64(s.Requests) }},
		{"transferred", "kB", func(s browser.Sample) float64 { return s.Bytes / 1000 }},
		{"roundTrips", "", func(s browser.Sample) float64 { return float64(s.Waves) }},
	}
	var out []Metric
	if len(a) == 0 || len(b) == 0 {
		return out // every load of one variant stalled: nothing to compare
	}
	if interactive := func(s browser.Sample) bool { return s.Interactive > 0 }; slices.ContainsFunc(a, interactive) && slices.ContainsFunc(b, interactive) {
		measures = slices.Insert(measures, 2, struct {
			name, unit string
			f          func(browser.Sample) float64
		}{"interactive", "ms", func(s browser.Sample) float64 { return s.Interactive }})
	}
	for _, m := range measures {
		x, y := column(a, m.f), column(b, m.f)
		low, high := bootstrapDifference(x, y)
		base := median(x)
		out = append(out, Metric{
			Name: m.name, Unit: m.unit, A: Summarize(x), B: Summarize(y),
			Change: percentOf(median(y)-base, base), Low: percentOf(low, base), High: percentOf(high, base),
		})
	}
	return out
}

// String is the table the benchmarks print.
func (r Report) String() string {
	var w strings.Builder
	visit := "first visit"
	if r.Repeat {
		visit = "returning visit"
	}
	if r.Changed {
		visit = "returning visit after a change"
	}
	protocol := r.Protocol
	if r.Encoding != "" {
		protocol += ", " + r.Encoding
	}
	fmt.Fprintf(&w, "%s, %s, rtt %d ms, %.0f Mbit/s, %s, %d runs per variant, stalled %v\n", r.Browser, protocol, r.RTT, r.Mbps, visit, r.Runs, r.Stalled)
	fmt.Fprintf(&w, "\n%-12s %36s %36s  %s\n", "", r.A+" (median [p25 p75] cv max)", r.B+" (median [p25 p75] cv max)", "change of the median, 95% interval")
	cell := func(s Stats) string {
		return fmt.Sprintf("%.0f [%.0f %.0f] %.1f%% %.0f", s.Median, s.P25, s.P75, s.CV, s.Max)
	}
	for _, m := range r.Metrics {
		fmt.Fprintf(&w, "%-12s %36s %36s  %+.1f%% [%+.1f%%, %+.1f%%]\n", m.Name, cell(m.A), cell(m.B), m.Change, m.Low, m.High)
	}
	fmt.Fprintln(&w, "\nA change is real only if its interval excludes 0.")
	return w.String()
}

// percentOf is part over whole in percent, and 0 when whole is: JSON has no
// infinity, and a measure that is 0 in every run has nothing to compare.
func percentOf(part, whole float64) float64 {
	if whole == 0 {
		return 0
	}
	return 100 * part / whole
}

// Summarize is the median, quartiles, spread and maximum of v, which must
// not be empty.
func Summarize(v []float64) Stats {
	s := slices.Clone(v)
	slices.Sort(s)
	mean := 0.0
	for _, x := range s {
		mean += x
	}
	mean /= float64(len(s))
	variance := 0.0
	for _, x := range s {
		variance += (x - mean) * (x - mean)
	}
	cv := 0.0
	if len(s) > 1 {
		cv = percentOf(math.Sqrt(variance/float64(len(s)-1)), mean)
	}
	return Stats{Median: median(s), P25: quantile(s, 0.25), P75: quantile(s, 0.75), CV: cv, Max: s[len(s)-1]}
}

func median(v []float64) float64 {
	s := slices.Clone(v)
	slices.Sort(s)
	return quantile(s, 0.5)
}

// quantile of a sorted slice, by interpolation.
func quantile(s []float64, q float64) float64 {
	pos := q * float64(len(s)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	return s[lo] + (s[hi]-s[lo])*(pos-float64(lo))
}

// bootstrapDifference is the 95% interval of the difference of the medians
// of b and a, from resamples with replacement.
func bootstrapDifference(a, b []float64) (low, high float64) {
	resample := func(v []float64) float64 {
		r := make([]float64, len(v))
		for i := range r {
			r[i] = v[mathrand.IntN(len(v))]
		}
		return median(r)
	}
	diffs := make([]float64, 4000)
	for i := range diffs {
		diffs[i] = resample(b) - resample(a)
	}
	slices.Sort(diffs)
	return quantile(diffs, 0.025), quantile(diffs, 0.975)
}
