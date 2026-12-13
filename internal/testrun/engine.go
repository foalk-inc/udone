package testrun

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/testapi"
	"modernc.org/quickjs"
	"modernc.org/quickjs/intl"
)

// engineJS is what the engine has besides the language, and its event loop.
//
//go:embed engine.js
var engineJS string

// maxStack bounds the engine's stack: the default, 256 KiB, is too little
// for deep recursion that a browser allows.
const maxStack = 8 << 20

// engine runs test files in QuickJS (modernc.org/quickjs, translated to Go:
// no cgo, no second runtime), one fresh VM per file. It loads the modules
// from the server of udone test, by the page's import map, as the browser
// does, and keeps each module it fetched: the app does not change while the
// tests run.
type engine struct {
	origin  string // the server's URL, with no slash at the end
	client  *http.Client
	imports map[string]string // the import map
	scripts []string          // the classic scripts the page runs first

	mu      sync.Mutex
	modules map[string]*fetched // by path
}

type fetched struct {
	once sync.Once
	code string
	err  error
}

var (
	importMap = regexp.MustCompile(`(?s)<script type="importmap">(.*?)</script>`)
	script    = regexp.MustCompile(`(?s)<script>(.*?)</script>`)
)

// newEngine reads the import map and the scripts the page of the server at
// origin has in its head.
func newEngine(ctx context.Context, origin string) (*engine, error) {
	e := &engine{origin: origin, client: &http.Client{}, modules: map[string]*fetched{}}
	head, err := e.get(ctx, dev.HeadPath)
	if err != nil {
		return nil, err
	}
	m := importMap.FindStringSubmatch(head)
	if m == nil {
		return nil, fmt.Errorf("the head of the test page has no import map: %q", head)
	}
	var parsed struct {
		Imports map[string]string `json:"imports"`
	}
	if err := json.Unmarshal([]byte(m[1]), &parsed); err != nil {
		return nil, fmt.Errorf("the import map of the test page: %w", err)
	}
	e.imports = parsed.Imports
	for _, s := range script.FindAllStringSubmatch(head, -1) {
		e.scripts = append(e.scripts, s[1])
	}
	return e, nil
}

// get fetches path from the server.
func (e *engine) get(ctx context.Context, path string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.origin+path, nil)
	if err != nil {
		return "", err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close() //nolint:errcheck // read in full or failed either way
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s: %s", path, resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), nil
}

// module is the code of the module at path, fetched once.
func (e *engine) module(ctx context.Context, path string) (string, error) {
	e.mu.Lock()
	f, ok := e.modules[path]
	if !ok {
		f = &fetched{}
		e.modules[path] = f
	}
	e.mu.Unlock()
	f.once.Do(func() {
		f.code, f.err = e.get(ctx, path)
		if f.err == nil && strings.HasSuffix(path, ".json") {
			// A JSON module, as import ... with { type: "json" } loads one.
			f.code = "export default " + f.code + ";"
		} else if f.err == nil {
			// QuickJS gives a module an empty import.meta: the URL is the
			// module's, as in the page, for new URL("./logo.svg",
			// import.meta.url), which an import of a file compiles to.
			f.code = strings.ReplaceAll(f.code, "import.meta.url", quote(e.origin+path))
			f.code, f.err = lowerUsing(path, f.code)
		}
	})
	return f.code, f.err
}

// lowerUsing rewrites the using declarations of code, the module at path,
// which QuickJS cannot parse, as esbuild does for a browser that lacks them.
// engine.js gives Symbol.dispose the value esbuild's helpers look for.
func lowerUsing(path, code string) (string, error) {
	if !strings.Contains(code, "using ") {
		return code, nil
	}
	result := api.Transform(code, api.TransformOptions{
		Loader: api.LoaderJS, Format: api.FormatESModule, Sourcefile: path,
		Supported: map[string]bool{"using": false},
		LogLevel:  api.LogLevelSilent,
	})
	if len(result.Errors) > 0 {
		m := result.Errors[0]
		if m.Location != nil {
			return "", fmt.Errorf("%s:%d:%d: %s", path, m.Location.Line, m.Location.Column+1, m.Text)
		}
		return "", fmt.Errorf("%s: %s", path, m.Text)
	}
	return string(result.Code), nil
}

// resolve resolves specifier, imported by the module at the URL base, as the
// page's import map would, to a URL of the server.
func (e *engine) resolve(base, specifier string) (string, error) {
	if strings.HasPrefix(specifier, "/") || strings.HasPrefix(specifier, "./") || strings.HasPrefix(specifier, "../") {
		b, err := url.Parse(base)
		if err != nil || !b.IsAbs() {
			b, _ = url.Parse(e.origin + "/")
		}
		u, err := b.Parse(specifier)
		if err != nil {
			return "", fmt.Errorf("import %q: %w", specifier, err)
		}
		if mapped, ok := e.mapped(u.Path); ok {
			return e.origin + mapped, nil
		}
		return u.String(), nil
	}
	if mapped, ok := e.mapped(specifier); ok {
		if strings.HasPrefix(mapped, "/") {
			return e.origin + mapped, nil
		}
		return mapped, nil
	}
	return "", fmt.Errorf("import %q: the import map has no such package", specifier)
}

// mapped looks key up in the import map: as a whole, then by the longest
// prefix ending in a slash.
func (e *engine) mapped(key string) (string, bool) {
	if to, ok := e.imports[key]; ok {
		return to, true
	}
	best := ""
	for k := range e.imports {
		if strings.HasSuffix(k, "/") && strings.HasPrefix(key, k) && len(k) > len(best) {
			best = k
		}
	}
	if best == "" {
		return "", false
	}
	return e.imports[best] + strings.TrimPrefix(key, best), true
}

// run runs the tests of file, those whose names match pattern, that do not
// ask for the browser, giving report what the harness says. A test that asks
// for the browser is reported as a browser event. It returns an error when
// the engine itself fails, not when a test does.
func (e *engine) run(ctx context.Context, file, pattern string, report func(testapi.Event)) (err error) {
	vm, err := quickjs.NewVM()
	if err != nil {
		return fmt.Errorf("start the engine: %w", err)
	}
	defer func() { err = errors.Join(err, vm.Close()) }()
	vm.SetMaxStackSize(maxStack)
	if err := vm.RegisterHostFunc("__udoneReport", func(args []any) (any, error) {
		text, _ := args[0].(string)
		var ev testapi.Event
		if err := json.Unmarshal([]byte(text), &ev); err != nil {
			return nil, fmt.Errorf("the harness said %q: %w", text, err)
		}
		report(ev)
		return quickjs.Undefined{}, nil
	}); err != nil {
		return err
	}
	if err := vm.RegisterHostFunc("__udoneParseURL", func(args []any) (any, error) {
		input, _ := args[0].(string)
		base, _ := args[1].(string)
		return parseURL(input, base)
	}); err != nil {
		return err
	}
	if _, err := vm.Eval(engineJS, quickjs.EvalGlobal); err != nil {
		return fmt.Errorf("engine.js: %w", err)
	}
	// Intl.DateTimeFormat and Intl.NumberFormat, in en-US, which is what the
	// browser of udone test speaks too.
	if err := intl.Register(vm); err != nil {
		return fmt.Errorf("start Intl in the engine: %w", err)
	}
	for _, s := range e.scripts {
		if _, err := vm.Eval(s, quickjs.EvalGlobal); err != nil {
			return fmt.Errorf("a script of the test page: %w", err)
		}
	}
	vm.SetModuleLoader(
		func(_ *quickjs.VM, name string) (string, error) {
			u, err := url.Parse(name)
			if err != nil || u.Scheme+"://"+u.Host != e.origin {
				return "", fmt.Errorf("%s is not served by udone test", name)
			}
			return e.module(ctx, u.Path)
		},
		func(_ *quickjs.VM, base, name string) (string, error) { return e.resolve(base, name) },
	)
	stop := context.AfterFunc(ctx, vm.Interrupt)
	defer stop()
	main := `import { runEngine } from "udone:test";
globalThis.__udoneMain = () => runEngine(` + quote(file) + `, ` + quote(pattern) + `, ` + quote(e.origin+"/"+file) + `, __udoneReport);`
	if _, err := vm.Eval(main, quickjs.EvalModule); err != nil {
		return e.failed(ctx, err)
	}
	if _, err := vm.Eval("__udoneStart(__udoneMain)", quickjs.EvalGlobal); err != nil {
		return e.failed(ctx, err)
	}
	for {
		if _, err := vm.ExecutePendingJobs(); err != nil {
			return e.failed(ctx, err)
		}
		turn, err := vm.Eval("__udoneTurn()", quickjs.EvalGlobal)
		if err != nil {
			return e.failed(ctx, err)
		}
		wait, _ := turn.(int)
		if f, ok := turn.(float64); ok {
			wait = int(f)
		}
		switch {
		case wait == -1:
			return nil
		case wait == -2:
			return errors.New("the tests never ended: they wait on a promise that nothing is left to settle")
		case wait > 0:
			t := time.NewTimer(time.Duration(wait) * time.Millisecond)
			select {
			case <-t.C:
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			}
		}
	}
}

// failed is err, or why ctx ended if that interrupted the engine.
func (e *engine) failed(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// quote renders s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}
