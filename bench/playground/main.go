// Command playground benchmarks browser-native playground engines (udone,
// udone-solid, StackBlitz WebContainer, and CodeSandbox Sandpack) in headless
// Chrome on the same Counter app.
package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/foalk-inc/udone/bench/internal/browser"
	"github.com/foalk-inc/udone/bench/internal/lab"
)

type config struct {
	workerPath    string
	wasmPath      string
	wasmExecPath  string
	solidWasmPath string
	wasiPath      string
	chromePath    string
	runs          int
	edits         int
	only          string
	timeout       time.Duration
	commit        string
	jsonPath      string
	verbose       bool
}

type sample struct {
	ColdMS        float64   `json:"cold_ms"`
	WarmMS        float64   `json:"warm_ms"`
	EditMS        []float64 `json:"edit_ms"`
	Requests      int       `json:"requests"`
	TransferBytes int64     `json:"transfer_bytes"`
	JSHeapBytes   float64   `json:"js_heap_bytes"`
}

type stat struct {
	Median float64 `json:"median"`
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
}

type engineReport struct {
	Name       string   `json:"name"`
	COOPCOEP   bool     `json:"coop_coep_required"`
	ColdMS     stat     `json:"cold_ms"`
	WarmMS     stat     `json:"warm_ms"`
	EditMS     stat     `json:"edit_ms"`
	Requests   stat     `json:"requests"`
	TransferMB stat     `json:"transfer_mb"`
	JSHeapMB   stat     `json:"js_heap_mb"`
	Samples    []sample `json:"samples"`
	Error      string   `json:"error,omitempty"`
}

type report struct {
	Date      string         `json:"date"`
	Commit    string         `json:"commit,omitempty"`
	Browser   string         `json:"browser"`
	Machine   string         `json:"machine"`
	Runs      int            `json:"runs"`
	Edits     int            `json:"edits"`
	Timestamp string         `json:"timestamp"`
	Engines   []engineReport `json:"engines"`
}

func main() {
	var cfg config
	flag.StringVar(&cfg.workerPath, "worker", "play/src/compiler.worker.js", "path to compiler.worker.js")
	flag.StringVar(&cfg.wasmPath, "wasm", "play/src/wasm/udone.wasm", "path to udone.wasm")
	flag.StringVar(&cfg.wasmExecPath, "wasm-exec", "play/src/wasm/wasm_exec.js", "path to wasm_exec.js")
	flag.StringVar(&cfg.solidWasmPath, "solid-wasm", "play/src/wasm/udone-solid.wasm", "path to udone-solid.wasm")
	flag.StringVar(&cfg.wasiPath, "wasi", "play/src/wasm/wasi.js", "path to wasi.js")
	flag.StringVar(&cfg.chromePath, "chrome", browser.DefaultPath(), "path to Chrome")
	flag.IntVar(&cfg.runs, "n", 3, "runs per engine")
	flag.IntVar(&cfg.edits, "edits", 5, "live edits per run")
	flag.StringVar(&cfg.only, "only", "udone,udone-solid,webcontainer,sandpack", "comma-separated engines")
	flag.DurationVar(&cfg.timeout, "timeout", 120*time.Second, "per-run timeout")
	flag.StringVar(&cfg.commit, "commit", "", "revision of udone, for the report")
	flag.StringVar(&cfg.jsonPath, "json", "", "write JSON report to path")
	flag.BoolVar(&cfg.verbose, "v", false, "print per-stage progress")
	flag.Parse()

	if cfg.chromePath == "" {
		log.Fatal("chrome binary not found; pass -chrome")
	}
	if err := run(context.Background(), cfg); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, cfg config) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer func() { _ = ln.Close() }()

	srv := &http.Server{
		Handler:           gzipped(newHandler(cfg)),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("playground server: %v", err)
		}
	}()
	defer func() { _ = srv.Close() }()

	baseURL := fmt.Sprintf("http://localhost:%d", ln.Addr().(*net.TCPAddr).Port)

	chrome, err := startChrome(ctx, cfg.chromePath)
	if err != nil {
		return err
	}
	defer chrome.close()

	type engineSpec struct {
		name     string
		path     string
		expect   string
		coopCoep bool
	}
	allEngines := []engineSpec{
		{name: "udone", path: "/udone/", expect: "udone + React", coopCoep: false},
		{name: "udone-solid", path: "/udone-solid/", expect: "udone + Solid", coopCoep: false},
		{name: "webcontainer", path: "/webcontainer/", expect: "udone + React", coopCoep: true},
		{name: "sandpack", path: "/sandpack/", expect: "udone + React", coopCoep: false},
	}

	selected := map[string]bool{}
	for _, s := range strings.Split(cfg.only, ",") {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			selected[trimmed] = true
		}
	}

	now := time.Now().UTC()
	rep := report{
		Date:      now.Format(time.DateOnly),
		Commit:    cfg.commit,
		Browser:   chrome.b.Version,
		Machine:   lab.Machine(),
		Runs:      cfg.runs,
		Edits:     cfg.edits,
		Timestamp: now.Format(time.RFC3339),
	}

	for _, eng := range allEngines {
		if !selected[eng.name] {
			continue
		}
		fmt.Printf("Benchmarking %s (%d runs, %d edits)...\n", eng.name, cfg.runs, cfg.edits)
		er := engineReport{Name: eng.name, COOPCOEP: eng.coopCoep}
		for i := range cfg.runs {
			s, err := measureRun(ctx, chrome, baseURL+eng.path, eng.expect, cfg.edits, cfg.timeout, cfg.verbose)
			if err != nil {
				er.Error = err.Error()
				fmt.Printf("  run %d error: %v\n", i+1, err)
				break
			}
			er.Samples = append(er.Samples, s)
			fmt.Printf("  run %d: cold=%.0fms warm=%.0fms edit_med=%.0fms req=%d xfer=%.2fMB heap=%.1fMB\n",
				i+1, s.ColdMS, s.WarmMS, summarize(s.EditMS).Median, s.Requests,
				float64(s.TransferBytes)/(1024*1024), s.JSHeapBytes/(1024*1024))
		}
		if len(er.Samples) > 0 {
			var colds, warms, edits, reqs, xfers, heaps []float64
			for _, s := range er.Samples {
				colds = append(colds, s.ColdMS)
				warms = append(warms, s.WarmMS)
				edits = append(edits, s.EditMS...)
				reqs = append(reqs, float64(s.Requests))
				xfers = append(xfers, float64(s.TransferBytes)/(1024*1024))
				heaps = append(heaps, s.JSHeapBytes/(1024*1024))
			}
			er.ColdMS = summarize(colds)
			er.WarmMS = summarize(warms)
			er.EditMS = summarize(edits)
			er.Requests = summarize(reqs)
			er.TransferMB = summarize(xfers)
			er.JSHeapMB = summarize(heaps)
		}
		rep.Engines = append(rep.Engines, er)
	}

	printSummary(rep)
	if cfg.jsonPath != "" {
		if err := os.MkdirAll(filepath.Dir(cfg.jsonPath), 0o755); err != nil {
			return err
		}
		data, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(cfg.jsonPath, append(data, '\n'), 0o644); err != nil {
			return err
		}
		fmt.Printf("\nwrote %s\n", cfg.jsonPath)
	}
	var failed []string
	for _, e := range rep.Engines {
		if e.Error != "" {
			failed = append(failed, fmt.Sprintf("%s: %s", e.Name, e.Error))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("benchmark failed: %s", strings.Join(failed, "; "))
	}
	return nil
}

func summarize(vals []float64) stat {
	if len(vals) == 0 {
		return stat{}
	}
	s := slices.Clone(vals)
	slices.Sort(s)
	n := len(s)
	var med float64
	if n%2 == 1 {
		med = s[n/2]
	} else {
		med = (s[n/2-1] + s[n/2]) / 2
	}
	return stat{
		Median: math.Round(med*10) / 10,
		Min:    math.Round(s[0]*10) / 10,
		Max:    math.Round(s[n-1]*10) / 10,
	}
}

func printSummary(rep report) {
	fmt.Printf("\n=== Playground Benchmark (%s) ===\n", rep.Browser)
	fmt.Printf("%-14s %-9s %-12s %-12s %-12s %-8s %-10s %-10s\n",
		"Engine", "COOP/COEP", "Cold (ms)", "Warm (ms)", "Edit (ms)", "Reqs", "Xfer (MB)", "Heap (MB)")
	for _, e := range rep.Engines {
		if e.Error != "" && len(e.Samples) == 0 {
			fmt.Printf("%-14s %-9v ERROR: %s\n", e.Name, e.COOPCOEP, e.Error)
			continue
		}
		fmt.Printf("%-14s %-9v %-12.0f %-12.0f %-12.1f %-8.0f %-10.2f %-10.1f\n",
			e.Name, e.COOPCOEP, e.ColdMS.Median, e.WarmMS.Median, e.EditMS.Median,
			e.Requests.Median, e.TransferMB.Median, e.JSHeapMB.Median)
	}
}

func newHandler(cfg config) http.Handler {
	mux := http.NewServeMux()

	serveFile := func(filePath, contentType string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("Cache-Control", "public, max-age=3600")
			http.ServeFile(w, r, filePath)
		}
	}

	mux.HandleFunc("/udone/compiler.worker.js", serveFile(cfg.workerPath, "text/javascript; charset=utf-8"))
	mux.HandleFunc("/udone/wasm/udone.wasm", serveFile(cfg.wasmPath, "application/wasm"))
	mux.HandleFunc("/udone/wasm/wasm_exec.js", serveFile(cfg.wasmExecPath, "text/javascript; charset=utf-8"))
	mux.HandleFunc("/udone/wasm/udone-solid.wasm", serveFile(cfg.solidWasmPath, "application/wasm"))
	mux.HandleFunc("/udone/wasm/wasi.js", serveFile(cfg.wasiPath, "text/javascript; charset=utf-8"))
	mux.HandleFunc("/udone/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = io.WriteString(w, udonePageHTML("react"))
	})

	mux.HandleFunc("/udone-solid/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = io.WriteString(w, udonePageHTML("solid"))
	})

	mux.HandleFunc("/webcontainer/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		_, _ = io.WriteString(w, webcontainerPageHTML)
	})

	mux.HandleFunc("/sandpack/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = io.WriteString(w, sandpackPageHTML)
	})

	return mux
}

func gzipped(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if r.Method == http.MethodHead || r.Header.Get("Range") != "" || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipWriter{ResponseWriter: w}
		defer gw.close()
		next.ServeHTTP(gw, r)
	})
}

type gzipWriter struct {
	http.ResponseWriter
	zw          *gzip.Writer
	wroteHeader bool
}

func (g *gzipWriter) WriteHeader(code int) {
	if g.wroteHeader {
		return
	}
	g.wroteHeader = true
	if code >= 200 && code != http.StatusNoContent && code != http.StatusNotModified && code != http.StatusPartialContent {
		g.Header().Set("Content-Encoding", "gzip")
		g.Header().Del("Content-Length")
		g.zw = gzip.NewWriter(g.ResponseWriter)
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipWriter) Write(b []byte) (int, error) {
	if !g.wroteHeader {
		g.WriteHeader(http.StatusOK)
	}
	if g.zw != nil {
		return g.zw.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *gzipWriter) close() {
	if g.zw != nil {
		_ = g.zw.Close()
	}
}

// ---------- CDP Client ----------

type chromeClient struct {
	b *browser.Browser

	attachMu       sync.Mutex
	attached       map[string]string // targetID -> sessionID
	networkEnabled map[string]bool   // targetID -> Network.enable sent

	logMu       sync.Mutex
	consoleLogs []string

	netMu    sync.Mutex
	counting bool
	reqs     int
	bytes    int64
}

func (c *chromeClient) appendConsoleLog(msg string) {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return
	}
	c.logMu.Lock()
	if len(c.consoleLogs) >= 15 {
		c.consoleLogs = append(c.consoleLogs[1:], msg)
	} else {
		c.consoleLogs = append(c.consoleLogs, msg)
	}
	c.logMu.Unlock()
}

func startChrome(ctx context.Context, chromePath string) (*chromeClient, error) {
	b, err := browser.Launch(ctx, chromePath, "--host-resolver-rules=MAP localhost 127.0.0.1")
	if err != nil {
		return nil, err
	}
	c := &chromeClient{
		b:              b,
		attached:       map[string]string{},
		networkEnabled: map[string]bool{},
	}
	b.SetEventHandler(c.handleEvent)
	return c, nil
}

func (c *chromeClient) close() {
	c.b.Close()
}

func (c *chromeClient) handleEvent(method, _ string, params json.RawMessage) {
	switch method {
	case "Target.attachedToTarget":
		var p struct {
			SessionID  string `json:"sessionId"`
			TargetInfo struct {
				TargetID string `json:"targetId"`
			} `json:"targetInfo"`
		}
		if json.Unmarshal(params, &p) == nil && p.SessionID != "" {
			tid, sid := p.TargetInfo.TargetID, p.SessionID
			enableNetwork := false
			c.attachMu.Lock()
			if tid != "" {
				if c.attached[tid] == "" {
					c.attached[tid] = sid
				}
				if !c.networkEnabled[tid] {
					c.networkEnabled[tid] = true
					enableNetwork = true
				}
			} else {
				enableNetwork = true
			}
			c.attachMu.Unlock()
			go func(sid string, enableNet bool) {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if enableNet {
					_ = c.call(ctx, sid, "Network.enable", nil, nil)
				}
				_ = c.call(ctx, sid, "Runtime.enable", nil, nil)
				_ = c.call(ctx, sid, "Target.setAutoAttach", map[string]any{
					"autoAttach":             true,
					"waitForDebuggerOnStart": false,
					"flatten":                true,
				}, nil)
			}(sid, enableNetwork)
		}
	case "Target.detachedFromTarget":
		var p struct {
			SessionID string `json:"sessionId"`
		}
		if json.Unmarshal(params, &p) == nil && p.SessionID != "" {
			c.attachMu.Lock()
			for tid, sid := range c.attached {
				if sid == p.SessionID {
					delete(c.attached, tid)
					delete(c.networkEnabled, tid)
				}
			}
			c.attachMu.Unlock()
		}
	case "Runtime.exceptionThrown":
		var p struct {
			ExceptionDetails struct {
				Text      string `json:"text"`
				Exception *struct {
					Description string `json:"description"`
				} `json:"exception"`
			} `json:"exceptionDetails"`
		}
		if json.Unmarshal(params, &p) == nil {
			msg := p.ExceptionDetails.Text
			if p.ExceptionDetails.Exception != nil && p.ExceptionDetails.Exception.Description != "" {
				msg = p.ExceptionDetails.Exception.Description
			}
			c.appendConsoleLog("exception: " + msg)
		}
	case "Runtime.consoleAPICalled":
		var p struct {
			Type string `json:"type"`
			Args []struct {
				Value       any    `json:"value"`
				Description string `json:"description"`
			} `json:"args"`
		}
		if json.Unmarshal(params, &p) == nil && (p.Type == "error" || p.Type == "warning") {
			parts := make([]string, 0, len(p.Args))
			for _, a := range p.Args {
				if a.Description != "" {
					parts = append(parts, a.Description)
				} else if a.Value != nil {
					parts = append(parts, fmt.Sprintf("%v", a.Value))
				}
			}
			if len(parts) > 0 {
				c.appendConsoleLog(p.Type + ": " + strings.Join(parts, " "))
			}
		}
	case "Network.loadingFinished":
		var p struct {
			EncodedDataLength float64 `json:"encodedDataLength"`
		}
		if json.Unmarshal(params, &p) == nil {
			c.netMu.Lock()
			if c.counting {
				c.reqs++
				c.bytes += int64(p.EncodedDataLength)
			}
			c.netMu.Unlock()
		}
	}
}

func (c *chromeClient) call(ctx context.Context, sessionID, method string, params, out any) error {
	return c.b.Call(ctx, sessionID, method, params, out)
}

func (c *chromeClient) eval(ctx context.Context, sessionID, expr string) (string, error) {
	var res struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	err := c.call(ctx, sessionID, "Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": true,
		"awaitPromise":  true,
	}, &res)
	if err != nil {
		return "", err
	}
	if res.ExceptionDetails != nil {
		return "", errors.New(res.ExceptionDetails.Text)
	}
	if res.Result.Value == nil {
		return "", nil
	}
	return fmt.Sprintf("%v", res.Result.Value), nil
}

func (c *chromeClient) findIframeText(ctx context.Context, expect string) (bool, string) {
	listCtx, cancelList := context.WithTimeout(ctx, 2*time.Second)
	defer cancelList()
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	if err := c.call(listCtx, "", "Target.getTargets", nil, &targets); err == nil {
		for i := len(targets.TargetInfos) - 1; i >= 0; i-- {
			ti := targets.TargetInfos[i]
			if ti.Type != "iframe" {
				continue
			}
			c.attachMu.Lock()
			sid := c.attached[ti.TargetID]
			c.attachMu.Unlock()

			if sid == "" {
				attachCtx, cancelAttach := context.WithTimeout(ctx, 2*time.Second)
				var attached struct {
					SessionID string `json:"sessionId"`
				}
				err := c.call(attachCtx, "", "Target.attachToTarget", map[string]any{
					"targetId": ti.TargetID,
					"flatten":  true,
				}, &attached)
				cancelAttach()
				if err != nil || attached.SessionID == "" {
					continue
				}
				sid = attached.SessionID
				c.attachMu.Lock()
				if c.attached[ti.TargetID] == "" {
					c.attached[ti.TargetID] = sid
				} else {
					sid = c.attached[ti.TargetID]
				}
				c.attachMu.Unlock()
			}

			evalCtx, cancelEval := context.WithTimeout(ctx, 2*time.Second)
			txt, err := c.eval(evalCtx, sid, `(document.getElementById("root")||document.body)?.innerText || ""`)
			cancelEval()
			if err != nil {
				continue
			}
			if strings.Contains(txt, expect) {
				return true, txt
			}
		}
	}
	return false, ""
}

func openTab(ctx context.Context, c *chromeClient, bctxID string) (string, string, error) {
	var target struct {
		ID string `json:"targetId"`
	}
	if err := c.call(ctx, "", "Target.createTarget", map[string]any{
		"url":              "about:blank",
		"browserContextId": bctxID,
	}, &target); err != nil {
		return "", "", err
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := c.call(ctx, "", "Target.attachToTarget", map[string]any{
		"targetId": target.ID,
		"flatten":  true,
	}, &attached); err != nil {
		return "", "", err
	}
	sid := attached.SessionID
	for _, m := range []string{"Page.enable", "Runtime.enable", "Network.enable", "Performance.enable"} {
		if err := c.call(ctx, sid, m, nil, nil); err != nil {
			return "", "", err
		}
	}
	if err := c.call(ctx, sid, "Target.setAutoAttach", map[string]any{
		"autoAttach":             true,
		"waitForDebuggerOnStart": false,
		"flatten":                true,
	}, nil); err != nil {
		return "", "", err
	}
	return target.ID, sid, nil
}

func measureRun(parentCtx context.Context, c *chromeClient, url, expect string, edits int, timeout time.Duration, verbose bool) (sample, error) {
	c.logMu.Lock()
	c.consoleLogs = nil
	c.logMu.Unlock()
	c.attachMu.Lock()
	c.attached = map[string]string{}
	c.networkEnabled = map[string]bool{}
	c.attachMu.Unlock()

	coldCtx, cancelCold := context.WithTimeout(parentCtx, timeout)
	defer cancelCold()

	var bctx struct {
		ID string `json:"browserContextId"`
	}
	if err := c.call(coldCtx, "", "Target.createBrowserContext", nil, &bctx); err != nil {
		return sample{}, err
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(parentCtx), 3*time.Second)
		defer cancel()
		_ = c.call(cleanupCtx, "", "Target.disposeBrowserContext", map[string]any{"browserContextId": bctx.ID}, nil)
	}()

	targetID, sid, err := openTab(coldCtx, c, bctx.ID)
	if err != nil {
		return sample{}, fmt.Errorf("open tab: %w", err)
	}

	waitPreview := func(ctx context.Context, curSID, marker string) error {
		for {
			if ok, _ := c.findIframeText(ctx, marker); ok {
				return nil
			}
			if errMsg, err := c.eval(ctx, curSID, `window.__benchError || ""`); err == nil && errMsg != "" {
				return errors.New(errMsg)
			}
			select {
			case <-ctx.Done():
				diagCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
				phase, _ := c.eval(diagCtx, curSID, `window.__benchPhase || ""`)
				benchLog, _ := c.eval(diagCtx, curSID, `window.__benchLog || ""`)
				cancel()
				c.logMu.Lock()
				consoleTail := strings.Join(c.consoleLogs, " | ")
				c.logMu.Unlock()
				var extra []string
				if benchLog != "" {
					extra = append(extra, fmt.Sprintf("log=%q", strings.TrimSpace(benchLog)))
				}
				if consoleTail != "" {
					extra = append(extra, fmt.Sprintf("console=%q", consoleTail))
				}
				if len(extra) > 0 {
					return fmt.Errorf("timeout waiting for %q (phase=%q, %s): %w", marker, phase, strings.Join(extra, ", "), ctx.Err())
				}
				return fmt.Errorf("timeout waiting for %q (phase=%q): %w", marker, phase, ctx.Err())
			case <-time.After(30 * time.Millisecond):
			}
		}
	}

	c.netMu.Lock()
	c.reqs = 0
	c.bytes = 0
	c.counting = true
	c.netMu.Unlock()

	coldStart := time.Now()
	if err := c.call(coldCtx, sid, "Page.navigate", map[string]any{"url": url}, nil); err != nil {
		return sample{}, fmt.Errorf("cold load: %w", err)
	}
	if err := waitPreview(coldCtx, sid, "count is 0"); err != nil {
		return sample{}, fmt.Errorf("cold load: %w", err)
	}
	if err := waitPreview(coldCtx, sid, expect); err != nil {
		return sample{}, fmt.Errorf("cold load: %w", err)
	}
	coldMS := float64(time.Since(coldStart).Microseconds()) / 1000.0
	if verbose {
		fmt.Printf("  [stage] cold=%.0fms\n", coldMS)
	}

	c.netMu.Lock()
	c.counting = false
	reqs := c.reqs
	xfer := c.bytes
	c.netMu.Unlock()

	var metrics struct {
		Metrics []struct {
			Name  string  `json:"name"`
			Value float64 `json:"value"`
		} `json:"metrics"`
	}
	var heap float64
	if err := c.call(coldCtx, sid, "Performance.getMetrics", nil, &metrics); err == nil {
		for _, m := range metrics.Metrics {
			if m.Name == "JSHeapUsedSize" {
				heap = m.Value
				break
			}
		}
	}

	editMS := make([]float64, 0, edits)
	for i := 1; i <= edits; i++ {
		marker := fmt.Sprintf("BenchEdit-%d", i)
		editStart := time.Now()
		if _, err := c.eval(coldCtx, sid, fmt.Sprintf(`window.__benchEdit(%q)`, marker)); err != nil {
			return sample{}, fmt.Errorf("edit %d: %w", i, err)
		}
		if err := waitPreview(coldCtx, sid, marker); err != nil {
			return sample{}, fmt.Errorf("edit %d: %w", i, err)
		}
		ms := float64(time.Since(editStart).Microseconds()) / 1000.0
		editMS = append(editMS, ms)
		if verbose {
			fmt.Printf("  [stage] edit %d=%.0fms\n", i, ms)
		}
	}

	teardownCtx, cancelTeardown := context.WithTimeout(parentCtx, 3*time.Second)
	_, _ = c.eval(teardownCtx, sid, `window.__benchTeardown ? window.__benchTeardown() : null`)
	_ = c.call(teardownCtx, "", "Target.closeTarget", map[string]any{"targetId": targetID}, nil)
	cancelTeardown()

	c.attachMu.Lock()
	c.attached = map[string]string{}
	c.networkEnabled = map[string]bool{}
	c.attachMu.Unlock()
	waitClosedCtx, cancelClosed := context.WithTimeout(parentCtx, 2*time.Second)
	for waitClosedCtx.Err() == nil {
		var targets struct {
			TargetInfos []struct {
				TargetID string `json:"targetId"`
			} `json:"targetInfos"`
		}
		if err := c.call(waitClosedCtx, "", "Target.getTargets", nil, &targets); err != nil {
			break
		}
		stillOpen := false
		for _, ti := range targets.TargetInfos {
			if ti.TargetID == targetID {
				stillOpen = true
				break
			}
		}
		if !stillOpen {
			break
		}
		select {
		case <-waitClosedCtx.Done():
		case <-time.After(20 * time.Millisecond):
		}
	}
	cancelClosed()

	warmCtx, cancelWarm := context.WithTimeout(parentCtx, timeout)
	defer cancelWarm()

	_, warmSID, err := openTab(warmCtx, c, bctx.ID)
	if err != nil {
		return sample{}, fmt.Errorf("warm reload: open tab: %w", err)
	}

	warmStart := time.Now()
	if err := c.call(warmCtx, warmSID, "Page.navigate", map[string]any{"url": url}, nil); err != nil {
		return sample{}, fmt.Errorf("warm reload: %w", err)
	}
	if err := waitPreview(warmCtx, warmSID, expect); err != nil {
		return sample{}, fmt.Errorf("warm reload: %w", err)
	}
	warmMS := float64(time.Since(warmStart).Microseconds()) / 1000.0
	if verbose {
		fmt.Printf("  [stage] warm=%.0fms\n", warmMS)
	}

	return sample{
		ColdMS:        math.Round(coldMS*10) / 10,
		WarmMS:        math.Round(warmMS*10) / 10,
		EditMS:        editMS,
		Requests:      reqs,
		TransferBytes: xfer,
		JSHeapBytes:   heap,
	}, nil
}

// ---------- Harness Pages ----------

func udonePageHTML(framework string) string {
	appCode := `import { Counter } from "./components/Counter.tsx";
export default function App() {
  return <main className="app"><h1>udone + React</h1><Counter /></main>;
}`
	mainCode := `import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./App.tsx";
createRoot(document.getElementById("root")!).render(<StrictMode><App /></StrictMode>);`
	counterCode := `import { useState } from "react";
export function Counter() {
  const [count, setCount] = useState(0);
  return <button type="button" onClick={() => setCount((c) => c + 1)}>count is {count}</button>;
}`
	if framework == "solid" {
		appCode = `import { Counter } from "./components/Counter.tsx";
export default function App() {
  return <main class="app"><h1>udone + Solid</h1><Counter /></main>;
}`
		mainCode = `import { render } from "@solidjs/web";
import App from "./App.tsx";
render(() => <App />, document.getElementById("root")!);`
		counterCode = `import { createSignal } from "solid-js";
export function Counter() {
  const [count, setCount] = createSignal(0);
  return <button type="button" onClick={() => setCount((c) => c + 1)}>count is {count()}</button>;
}`
	}
	filesJSON, err := json.Marshal(map[string]string{
		"index.html":                 `<!doctype html><html><head><meta charset="utf-8"><link rel="stylesheet" href="/src/style.css"><!-- importmap --></head><body><div id="root"></div><script type="module" src="/src/main.tsx"></script></body></html>`,
		"src/main.tsx":               mainCode,
		"src/App.tsx":                appCode,
		"src/components/Counter.tsx": counterCode,
		"src/style.css":              `body{font-family:system-ui;margin:2rem;}`,
	})
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf(`<!doctype html>
<html>
<head><meta charset="utf-8"><title>bench udone %s</title></head>
<body>
<iframe id="preview" sandbox="allow-scripts" style="width:100%%;height:400px;border:0"></iframe>
<script type="module">
const framework = %q;
const files = %s;
const worker = new Worker("/udone/compiler.worker.js", { type: "module" });
const iframe = document.getElementById("preview");
let nextId = 1;
const pending = new Map();
worker.onmessage = (e) => {
  if (e.data.type !== "result") return;
  const fn = pending.get(e.data.id);
  if (fn) { pending.delete(e.data.id); fn(e.data.result); }
};
function compile() {
  const id = nextId++;
  return new Promise((resolve) => {
    pending.set(id, resolve);
    worker.postMessage({ id, req: { framework, files } });
  });
}
async function run() {
  window.__benchPhase = "compiling";
  const res = await compile();
  if (!res.ok) { window.__benchError = res.error; return; }
  window.__benchPhase = "rendering";
  iframe.srcdoc = res.html;
}
window.__benchEdit = async (marker) => {
  files["src/App.tsx"] = files["src/App.tsx"].replace(/<h1>[^<]*<\/h1>/, "<h1>" + marker + "</h1>");
  await run();
};
run().catch((e) => { window.__benchError = String(e); });
</script>
</body>
</html>`, framework, framework, filesJSON)
}

const webcontainerPageHTML = `<!doctype html>
<html>
<head><meta charset="utf-8"><title>bench webcontainer</title></head>
<body>
<iframe id="preview" style="width:100%;height:400px;border:0"></iframe>
<script type="module">
let wc;
let devProc;
let appTSX = "import { Counter } from './components/Counter.tsx';\nexport default function App() {\n  return <main className='app'><h1>udone + React</h1><Counter /></main>;\n}\n";
window.__benchLog = "";
function appendLog(chunk) {
  window.__benchLog = (window.__benchLog + chunk).slice(-1500);
}
function drainOutput(proc) {
  if (!proc?.output) return;
  proc.output.pipeTo(new WritableStream({ write(chunk) { appendLog(chunk); } })).catch(() => {});
}
window.addEventListener("unhandledrejection", (e) => {
  window.__benchError = "rejection: " + String(e.reason);
});
window.__benchTeardown = () => {
  try { devProc?.kill(); } catch {}
  try { wc?.teardown(); } catch {}
};
async function start() {
  window.__benchPhase = "importing";
  const { WebContainer } = await import("https://cdn.jsdelivr.net/npm/@webcontainer/api/+esm");

  const pkg = JSON.stringify({
  name: "bench-react",
  private: true,
  type: "module",
  scripts: { dev: "vite --port 3100" },
  dependencies: { react: "^19.0.0", "react-dom": "^19.0.0" },
  devDependencies: { vite: "^6.2.0" }
}, null, 2);

const viteConfig = "export default { esbuild: { jsx: 'automatic' } };\n";
const indexHTML = "<!doctype html><html><head><meta charset=\"utf-8\"><link rel=\"stylesheet\" href=\"/src/style.css\"></head><body><div id=\"root\"></div><script type=\"module\" src=\"/src/main.tsx\"><\/script></body></html>\n";
const mainTSX = "import { StrictMode } from 'react';\nimport { createRoot } from 'react-dom/client';\nimport App from './App.tsx';\ncreateRoot(document.getElementById('root')).render(<StrictMode><App /></StrictMode>);\n";
const counterTSX = "import { useState } from 'react';\nexport function Counter() {\n  const [count, setCount] = useState(0);\n  return <button type='button' onClick={() => setCount((c) => c + 1)}>count is {count}</button>;\n}\n";

  window.__benchPhase = "booting";
  wc = await WebContainer.boot();
  wc.on("error", (err) => {
    window.__benchError = "wc error: " + (err?.message || String(err));
  });
  window.__benchPhase = "mounting";
  await wc.mount({
    "package.json": { file: { contents: pkg } },
    "vite.config.js": { file: { contents: viteConfig } },
    "index.html": { file: { contents: indexHTML } },
    src: {
      directory: {
        "main.tsx": { file: { contents: mainTSX } },
        "App.tsx": { file: { contents: appTSX } },
        "style.css": { file: { contents: "body{font-family:system-ui;margin:2rem;}\n" } },
        components: {
          directory: {
            "Counter.tsx": { file: { contents: counterTSX } }
          }
        }
      }
    }
  });
  window.__benchPhase = "npm-install";
  const install = await wc.spawn("npm", ["install", "--no-audit", "--no-fund"]);
  drainOutput(install);
  const code = await install.exit;
  if (code !== 0) { window.__benchError = "npm install exited " + code + ": " + window.__benchLog.slice(-500); return; }
  window.__benchPhase = "vite-dev";
  wc.on("server-ready", (_port, url) => {
    window.__benchPhase = "server-ready:" + url;
    document.getElementById("preview").src = url;
  });
  devProc = await wc.spawn("npm", ["run", "dev"]);
  drainOutput(devProc);
  devProc.exit.then((c) => {
    if (c !== 0) window.__benchError = "vite exited " + c + ": " + window.__benchLog.slice(-500);
  });
}
window.__benchEdit = async (marker) => {
  appTSX = appTSX.replace(/<h1>[^<]*<\/h1>/, "<h1>" + marker + "</h1>");
  await wc.fs.writeFile("src/App.tsx", appTSX);
};
start().catch((e) => { window.__benchError = String(e); });
</script>
</body>
</html>`

const sandpackPageHTML = `<!doctype html>
<html>
<head><meta charset="utf-8"><title>bench sandpack</title></head>
<body>
<iframe id="preview" style="width:100%;height:400px;border:0"></iframe>
<script type="module">
import { loadSandpackClient } from "https://cdn.jsdelivr.net/npm/@codesandbox/sandpack-client/+esm";

const files = {
  "/package.json": {
    code: JSON.stringify({
      dependencies: { react: "^19.0.0", "react-dom": "^19.0.0" }
    })
  },
  "/index.html": {
    code: "<!doctype html><html><body><div id='root'></div></body></html>"
  },
  "/index.tsx": {
    code: "import { StrictMode } from 'react';\nimport { createRoot } from 'react-dom/client';\nimport App from './App';\ncreateRoot(document.getElementById('root')).render(<StrictMode><App /></StrictMode>);"
  },
  "/App.tsx": {
    code: "import { Counter } from './components/Counter';\nexport default function App() {\n  return <main className='app'><h1>udone + React</h1><Counter /></main>;\n}"
  },
  "/components/Counter.tsx": {
    code: "import { useState } from 'react';\nexport function Counter() {\n  const [count, setCount] = useState(0);\n  return <button type='button' onClick={() => setCount((c) => c + 1)}>count is {count}</button>;\n}"
  }
};

let client;
async function start() {
  window.__benchPhase = "loading-sandpack";
  client = await loadSandpackClient(
    document.getElementById("preview"),
    { files, entry: "/index.tsx", template: "create-react-app" },
    { showOpenInCodeSandbox: false, showErrorScreen: true }
  );
  window.__benchPhase = "ready";
}
window.__benchEdit = async (marker) => {
  files["/App.tsx"] = {
    code: files["/App.tsx"].code.replace(/<h1>[^<]*<\/h1>/, "<h1>" + marker + "</h1>")
  };
  client.updateSandbox({ files, entry: "/index.tsx", template: "create-react-app" });
};
start().catch((e) => { window.__benchError = String(e); });
</script>
</body>
</html>`
