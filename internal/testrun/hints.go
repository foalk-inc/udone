package testrun

import (
	"regexp"
	"strings"
	"sync"

	"github.com/foalk-inc/udone/internal/testapi"
	"github.com/foalk-inc/udone/internal/tsgo/bundled"
	"github.com/foalk-inc/udone/internal/tsgo/vfs/osvfs"
)

// notDefined matches QuickJS's error for a name that is not defined.
var notDefined = regexp.MustCompile(`^ReferenceError: '?([\p{L}\p{N}_$]+)'? is not defined`)

// browserGlobal is a global that TypeScript's lib.dom.d.ts declares, such as
// document, AudioContext or navigator, or one of the language that udone's
// engine lacks, such as Intl: what a browser has and the engine does not.
var browserGlobal = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{
		"Intl": true, "DisposableStack": true, "AsyncDisposableStack": true, "SuppressedError": true,
	}
	dom, ok := bundled.WrapFS(osvfs.FS()).ReadFile(bundled.LibPath() + "/lib.dom.d.ts")
	if !ok {
		return names
	}
	for line := range strings.SplitSeq(dom, "\n") {
		for _, prefix := range []string{"declare var ", "declare function ", "declare namespace "} {
			if rest, ok := strings.CutPrefix(line, prefix); ok {
				end := strings.IndexAny(rest, ":(<{ ")
				if end > 0 {
					names[rest[:end]] = true
				}
			}
		}
	}
	return names
})

// browserHint adds to e, an event from udone's engine, what to do when it
// failed because a browser API is not defined there: mark the test
// browser: true, or, for a module that uses one as it is imported, name the
// module. origin is the server's URL.
func browserHint(e testapi.Event, origin string) testapi.Event {
	if e.Error == nil || (e.Type != "fail" && e.Type != "load" && e.Type != "uncaught") {
		return e
	}
	m := notDefined.FindStringSubmatch(e.Error.Message)
	if m == nil || !browserGlobal()[m[1]] {
		return e
	}
	name := m[1]
	hint := name + " is not defined in udone's engine: mark this test browser: true"
	if e.Type == "load" {
		hint = name + " is not defined in udone's engine, and the file uses it as it is imported"
		if where := firstFrame(e.Error.Stack, origin); where != "" {
			hint = name + " is not defined in udone's engine, and " + where + " uses it as it is imported"
		}
		hint += ": move that into a function the tests call, or run the tests in the browser with -all-browser"
	}
	described := *e.Error
	described.Message = hint + "\n" + described.Message
	e.Error = &described
	return e
}

// frame is a place in a stack: a URL, a line and a column, in parentheses
// as QuickJS writes it, or after "at " as V8 does.
var frame = regexp.MustCompile(`(?:\(|at )([^()\s]+):(\d+):\d+\)?\s*$`)

// firstFrame is the file and line of the innermost frame of stack that is
// the server's, without origin, such as "src/audio/output.ts:3".
func firstFrame(stack, origin string) string {
	for l := range strings.SplitSeq(stack, "\n") {
		m := frame.FindStringSubmatch(l)
		if m == nil || !strings.HasPrefix(m[1], origin+"/") || strings.HasPrefix(m[1], origin+"/@udone/") {
			continue
		}
		return strings.TrimPrefix(m[1], origin+"/") + ":" + m[2]
	}
	return ""
}
