// Command pageload measures how fast a built app loads in headless Chrome,
// with and without the modulepreload links that build writes.
//
// It serves the build over HTTP/2 (a throwaway certificate, accepted only by
// the Chrome it starts), with the packages from the local tree the cache
// holds, and has Chrome emulate the network: a round trip time and a
// bandwidth. Every load is a new browser context, so no cache survives.
//
// Make the build, which holds its packages:
//
//	udone build -cache C -out /tmp/dist site
//	go run ./bench/pageload -dist /tmp/dist -tree C/trees/<lock id>
//
// A build of udone before 0.4.0 loads its packages from -cdn, which must then
// be https://127.0.0.1:8443/npm/ for the server to serve them from -tree.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"

	"github.com/foalk-inc/udone/bench/internal/browser"
	"github.com/foalk-inc/udone/bench/internal/lab"
)

func main() {
	dist := flag.String("dist", "", "output of build")
	tree := flag.String("tree", "", "the unpacked packages, <cache>/trees/<lock id>")
	port := flag.Int("port", 8443, "port of the server")
	chrome := flag.String("chrome", browser.DefaultPath(), "Chrome or Edge")
	runs := flag.Int("n", 20, "runs per variant")
	rtt := flag.Int("rtt", 50, "round trip time to emulate, in ms")
	mbps := flag.Float64("mbps", 20, "bandwidth to emulate, in megabit/s; with -rtt 0, no emulation")
	http1 := flag.Bool("http1", false, "serve HTTP/1.1 only, as an old host would")
	repeat := flag.Bool("repeat", false, "measure a returning visit, with the cache of a first one")
	commit := flag.String("commit", "", "revision of udone that made the build, for the report")
	jsonPath := flag.String("json", "", "write the report here as JSON")
	flag.Parse()
	if *dist == "" || *tree == "" || *chrome == "" {
		flag.Usage()
		os.Exit(2)
	}
	n := lab.Network{RTT: *rtt, Mbps: *mbps, HTTP1: *http1, Repeat: *repeat}
	if err := run(context.Background(), *dist, *tree, *port, *chrome, *runs, n, *commit, *jsonPath); err != nil {
		log.Fatal(err)
	}
}

var preloadLink = regexp.MustCompile(`<link rel="modulepreload"[^>]*>`)

func run(ctx context.Context, dist, tree string, port int, chromePath string, runs int, n lab.Network, commit, jsonPath string) error {
	// The same files twice; only the page differs.
	root, err := os.MkdirTemp("", "udone-pageload-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(root) }() // not actionable: a temporary directory
	for _, variant := range []string{"preload", "plain"} {
		if err := os.CopyFS(filepath.Join(root, variant), os.DirFS(dist)); err != nil {
			return err
		}
	}
	page := filepath.Join(root, "plain", "index.html")
	html, err := os.ReadFile(page)
	if err != nil {
		return err
	}
	stripped := preloadLink.ReplaceAll(html, nil)
	if len(stripped) == len(html) {
		return errors.New("the build has no modulepreload links; build with a udone that writes them")
	}
	if err := os.WriteFile(page, stripped, 0o644); err != nil {
		return err
	}

	cert, trust, err := lab.Certificate()
	if err != nil {
		return err
	}
	srv, err := lab.Serve(root, tree, port, n.HTTP1, n.Brotli, cert)
	if err != nil {
		return err
	}
	defer func() { _ = srv.Close() }() // not actionable: the run is over

	chrome, err := browser.Launch(ctx, chromePath, trust)
	if err != nil {
		return err
	}
	defer chrome.Close()

	url := func(variant string) lab.Variant {
		return lab.Variant{Name: variant, URL: fmt.Sprintf("https://127.0.0.1:%d/%s/index.html", port, variant)}
	}
	r, err := lab.Compare(ctx, chrome, url("plain"), url("preload"), runs, n)
	if err != nil {
		return err
	}
	r.Commit = commit
	fmt.Print(r)
	if jsonPath == "" {
		return nil
	}
	data, err := json.MarshalIndent(r, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(jsonPath, append(data, '\n'), 0o644)
}
