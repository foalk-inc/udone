// Package wasm runs udone-solid.wasm, the Rust helper that resolves npm
// packages and compiles Solid TSX, inside wazero.
package wasm

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	goruntime "runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// Helper is the compiled module. Resolve starts a short-lived instance per
// call; Compile talks to one long-lived instance, one file at a time.
//
// The module is compiled when either is first called, so that a command that
// needs neither, as a build of a React app whose resolution is kept, does not
// pay for it. Until the module's machine code is in the cache, a quick
// Resolve runs the module in wazero's interpreter instead, which compiles no
// machine code: making the machine code of the whole module takes seconds,
// while a request without packuments runs little of it. Once cached, the
// machine code loads sooner than the interpreter starts.
type Helper struct {
	ctx      context.Context
	binary   []byte
	cacheDir string
	log      *slog.Logger
	id       string

	once    sync.Once
	loadErr error // why the module is not loaded, once once has run
	runtime wazero.Runtime
	cache   wazero.CompilationCache
	module  wazero.CompiledModule

	quickOnce    sync.Once
	quickErr     error // why the interpreted module is not loaded, once quickOnce has run
	quickRuntime wazero.Runtime
	quickModule  wazero.CompiledModule

	mu     sync.Mutex // guards the long-lived compile instance
	closed bool
	stdin  io.WriteCloser
	stdout *bufio.Reader
	done   chan struct{} // closed when the compile instance has exited
}

// errClosed is why a closed helper refuses work.
var errClosed = errors.New("compiler closed")

// New returns the helper for the module binary, which it compiles on first
// use, caching the machine code in cacheDir when it is not empty. The compile
// instance is started on first Compile. Close releases them.
func New(ctx context.Context, binary []byte, cacheDir string, log *slog.Logger) *Helper {
	sum := sha256.Sum256(binary)
	return &Helper{ctx: ctx, binary: binary, cacheDir: cacheDir, log: log, id: hex.EncodeToString(sum[:])}
}

// ID names the module: two helpers with the same ID answer alike.
func (h *Helper) ID() string { return h.id }

// load compiles the module, once.
func (h *Helper) load() error {
	h.once.Do(func() { h.loadErr = h.compileModule() })
	return h.loadErr
}

func (h *Helper) compileModule() error {
	start := time.Now()
	if h.cacheDir != "" {
		runtime, cache, module, err := h.compileCached()
		if err == nil {
			h.log.Debug("wasm loaded", "took", time.Since(start).Round(time.Millisecond))
			h.runtime, h.cache, h.module = runtime, cache, module
			// not actionable: without it, only a cache with another module's marker falls back to the interpreter
			_ = os.WriteFile(h.cachedMark(), nil, 0o644)
			return nil
		}
		// The cache is only a cache: a load does not fail because it cannot
		// be read or written. On Windows, writing it fails while another
		// process writes or reads the same entry, since a file that is open
		// cannot be replaced.
		h.log.Debug("wasm cache not used", "error", err)
	}
	runtime := wazero.NewRuntimeWithConfig(h.ctx, wazero.NewRuntimeConfig())
	module, err := compile(h.ctx, runtime, h.binary)
	if err != nil {
		return errors.Join(fmt.Errorf("compile wasm: %w", err), runtime.Close(h.ctx))
	}
	h.log.Debug("wasm loaded", "took", time.Since(start).Round(time.Millisecond))
	h.runtime, h.module = runtime, module
	return nil
}

// compileCached compiles the module with its machine code cached in
// cacheDir, reading it from there when it is cached already.
func (h *Helper) compileCached() (wazero.Runtime, wazero.CompilationCache, wazero.CompiledModule, error) {
	cache, err := wazero.NewCompilationCacheWithDir(h.cacheDir)
	if err != nil {
		return nil, nil, nil, err
	}
	runtime := wazero.NewRuntimeWithConfig(h.ctx, wazero.NewRuntimeConfig().WithCompilationCache(cache))
	module, err := compile(h.ctx, runtime, h.binary)
	if err != nil {
		return nil, nil, nil, errors.Join(err, runtime.Close(h.ctx), cache.Close(h.ctx))
	}
	return runtime, cache, module, nil
}

// cachedMark is the file that says the machine code of the module is in the
// cache. It is in the cache's directory, so that it goes with the cache.
func (h *Helper) cachedMark() string {
	return filepath.Join(h.cacheDir, h.id+".cached")
}

// machineCodeCached tells whether the machine code of the module has been
// cached for this wazero version and platform, and so loads soon.
//
// A cache directory without any .cached marker (for example, a copied cache
// directory) still counts as cached when wazero's directory already holds a
// compiled entry; loading it then writes this module's marker. A marker for
// another module ID without this module's marker means this binary has not
// been compiled yet.
func (h *Helper) machineCodeCached() bool {
	if h.cacheDir == "" || !h.hasWazeroCacheEntry() {
		return false
	}
	entries, err := os.ReadDir(h.cacheDir)
	if err != nil {
		return false
	}
	want := h.id + ".cached"
	hasOther := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".cached") {
			continue
		}
		if e.Name() == want {
			return true
		}
		hasOther = true
	}
	return !hasOther
}

// wazeroCacheDir is the version- and platform-specific directory wazero writes
// compiled modules into.
func (h *Helper) wazeroCacheDir() string {
	ver := "dev"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/tetratelabs/wazero" && dep.Version != "" && dep.Version != "(devel)" {
				ver = dep.Version
				break
			}
		}
	}
	return filepath.Join(h.cacheDir, "wazero-"+ver+"-"+goruntime.GOARCH+"-"+goruntime.GOOS)
}

// hasWazeroCacheEntry reports whether wazero's compilation cache directory
// holds at least one completed cache file (a 64-character hex filename,
// ignoring in-progress .tmp files).
func (h *Helper) hasWazeroCacheEntry() bool {
	entries, err := os.ReadDir(h.wazeroCacheDir())
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() || len(e.Name()) != sha256.Size*2 {
			continue
		}
		if _, err := hex.DecodeString(e.Name()); err == nil {
			return true
		}
	}
	return false
}

// loadQuick readies the module for the interpreter, once.
func (h *Helper) loadQuick() error {
	h.quickOnce.Do(func() {
		runtime := wazero.NewRuntimeWithConfig(h.ctx, wazero.NewRuntimeConfigInterpreter())
		start := time.Now()
		module, err := compile(h.ctx, runtime, h.binary)
		if err != nil {
			h.quickErr = errors.Join(fmt.Errorf("compile wasm: %w", err), runtime.Close(h.ctx))
			return
		}
		h.log.Debug("wasm loaded for the interpreter", "took", time.Since(start).Round(time.Millisecond))
		h.quickRuntime, h.quickModule = runtime, module
	})
	return h.quickErr
}

func (h *Helper) startServe() {
	if h.stdin != nil {
		return
	}
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	done := make(chan struct{})
	h.stdin, h.stdout, h.done = stdinW, bufio.NewReader(stdoutR), done
	go func() {
		defer close(done)
		// The instance runs until its stdin closes, or the runtime does.
		_, err := h.runtime.InstantiateModule(h.ctx, h.module, wazero.NewModuleConfig().WithName("").
			WithArgs("udone-solid", "serve").WithStdin(stdinR).WithStdout(stdoutW).WithStderr(os.Stderr))
		exited := errors.New("compiler exited")
		if err != nil {
			exited = fmt.Errorf("compiler exited: %w", err)
		}
		stdoutW.CloseWithError(exited)
		stdinR.CloseWithError(exited)
	}()
}

func compile(ctx context.Context, runtime wazero.Runtime, binary []byte) (wazero.CompiledModule, error) {
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, runtime); err != nil {
		return nil, err
	}
	// wazero lowers each function on its own, so the machine code is made on
	// every CPU; the interpreter takes no notice.
	return runtime.CompileModule(experimental.WithCompilationWorkers(ctx, goruntime.GOMAXPROCS(0)), binary)
}

// Close stops the compile instance and releases the runtime, if they were
// started; a helper never used has nothing to release. Either way it refuses
// work after. The instance ends at the end of its input; it is only stopped
// by force when ctx is done first, since closing the runtime under a running
// instance races with it.
func (h *Helper) Close(ctx context.Context) error {
	h.once.Do(func() { h.loadErr = errClosed })
	h.quickOnce.Do(func() { h.quickErr = errClosed })
	h.mu.Lock()
	h.closed = true
	stdin, done := h.stdin, h.done
	h.mu.Unlock()
	var err error
	if h.quickRuntime != nil {
		err = h.quickRuntime.Close(context.WithoutCancel(ctx))
	}
	if h.runtime == nil {
		return err
	}
	if stdin != nil {
		err = errors.Join(err, stdin.Close())
		select {
		case <-done:
		case <-ctx.Done():
		}
	}
	err = errors.Join(err, h.runtime.Close(context.WithoutCancel(ctx)))
	if done != nil {
		<-done
	}
	if h.cache != nil {
		err = errors.Join(err, h.cache.Close(context.WithoutCancel(ctx)))
	}
	return err
}

// Resolve runs the resolver on one JSON request and returns its JSON answer.
// quick says that the request holds no packuments, so that little of the
// resolver runs: it then runs in the interpreter, unless the module's machine
// code is cached. A request with packuments parses them, which the
// interpreter does many times slower.
func (h *Helper) Resolve(ctx context.Context, request []byte, quick bool) ([]byte, error) {
	var runtime wazero.Runtime
	var module wazero.CompiledModule
	if quick && !h.machineCodeCached() {
		if err := h.loadQuick(); err != nil {
			return nil, err
		}
		runtime, module = h.quickRuntime, h.quickModule
	} else {
		if err := h.load(); err != nil {
			return nil, err
		}
		runtime, module = h.runtime, h.module
	}
	var out, errOut bytes.Buffer
	mod, err := runtime.InstantiateModule(ctx, module, wazero.NewModuleConfig().WithName("").
		WithArgs("udone-solid", "resolve").WithStdin(bytes.NewReader(request)).
		WithStdout(&out).WithStderr(&errOut))
	if mod != nil {
		err = errors.Join(err, mod.Close(ctx))
	}
	if err != nil {
		return nil, fmt.Errorf("resolve: %w: %s", err, errOut.String())
	}
	return out.Bytes(), nil
}

// Compile turns Solid TSX into browser JavaScript for development: with dev
// checks and the code that hot module replacement needs.
func (h *Helper) Compile(ctx context.Context, name string, source []byte) (string, error) {
	return h.compileSource(ctx, name, source, false)
}

// Production compiles for production: no dev checks and no hot module code,
// and the output is minified.
type Production struct{ helper *Helper }

// Production returns the helper as a compiler for production.
func (h *Helper) Production() Production { return Production{h} }

// Compile turns Solid TSX into minified browser JavaScript.
func (p Production) Compile(ctx context.Context, name string, source []byte) (string, error) {
	return p.helper.compileSource(ctx, name, source, true)
}

// CacheKey is all that Compile's output depends on besides the file's name
// and source and the version of esbuild: the module, by the hash of its
// bytes, and the options esbuild minifies its output with. The development
// compiler has none: a dev server compiles each file when it is asked for.
func (p Production) CacheKey() string {
	return fmt.Sprintf("solid %s production %#v", p.helper.id, transformOptions("x.tsx", true))
}

// compileSource sends one file to the compiler. A file already sent is not
// abandoned on cancellation, since its answer must still be read before the
// next file.
func (h *Helper) compileSource(ctx context.Context, name string, source []byte, production bool) (string, error) {
	if strings.ContainsAny(name, "\t\n\r") {
		return "", fmt.Errorf("invalid source name %q", name)
	}
	if !utf8.Valid(source) {
		return "", fmt.Errorf("%s: invalid UTF-8", name)
	}
	if err := h.load(); err != nil {
		return "", err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return "", errClosed
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	h.startServe()
	mode := ""
	if production {
		mode = "\tproduction"
	}
	if _, err := fmt.Fprintf(h.stdin, "%s\t%d%s\n%s", name, len(source), mode, source); err != nil {
		return "", err
	}
	header, err := h.stdout.ReadString('\n')
	if err != nil {
		return "", err
	}
	status, size, _ := strings.Cut(strings.TrimSuffix(header, "\n"), "\t")
	n, err := strconv.Atoi(size)
	if err != nil {
		return "", err
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(h.stdout, body); err != nil {
		return "", err
	}
	if status != "ok" {
		return "", errors.New(string(body))
	}
	result := api.Transform(string(body), transformOptions(name, production))
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	return string(result.Code), nil
}

// transformOptions are the esbuild options that the module's output for name
// is finished with: its types dropped and, for production, minified.
func transformOptions(name string, production bool) api.TransformOptions {
	return api.TransformOptions{
		Loader: api.LoaderTS, Format: api.FormatDefault, Sourcefile: name,
		MinifyWhitespace: production, MinifyIdentifiers: production, MinifySyntax: production,
	}
}
