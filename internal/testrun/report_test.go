package testrun

import (
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/testapi"
	"github.com/stretchr/testify/assert"
)

const testOrigin = "http://127.0.0.1:5000"

func TestReport(t *testing.T) {
	failure := &testapi.Error{
		Message: "Error: expected 5, got 4",
		Stack: "Error: expected 5, got 4\n" +
			"    at Object.fn (" + testOrigin + "/src/a_test.ts:4:3)\n" +
			"    at run (" + testOrigin + "/@udone/test.js:61:13)",
	}
	tests := map[string]struct {
		r       fileResult
		verbose bool
		want    string
		passed  bool
	}{
		"passing": {
			r: fileResult{events: []testapi.Event{
				{Type: "start", Name: "a"}, {Type: "console", Level: "log", Text: "quiet"}, {Type: "pass", Name: "a"}, {Type: "done"}, {Type: "closed"},
			}},
			want:   "ok  \tsrc/a_test.ts\t0.250s\n",
			passed: true,
		},
		"failing, with what it logged and its stack": {
			r: fileResult{events: []testapi.Event{
				{Type: "start", Name: "a"}, {Type: "console", Level: "log", Text: "about to fail"},
				{Type: "fail", Name: "a", Ms: 10, Error: failure}, {Type: "done"},
			}},
			want: "--- FAIL: a (0.01s)\n    about to fail\n    Error: expected 5, got 4\n        at Object.fn (src/a_test.ts:4:3)\n" +
				"FAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"a failing step, indented": {
			r: fileResult{events: []testapi.Event{
				{Type: "start", Name: "a"}, {Type: "start", Name: "a/b"}, {Type: "fail", Name: "a/b", Error: &testapi.Error{Message: "Error: no"}},
				{Type: "fail", Name: "a", Error: &testapi.Error{Message: "a step failed"}}, {Type: "done"},
			}},
			want: "    --- FAIL: a/b (0.00s)\n        Error: no\n--- FAIL: a (0.00s)\n    a step failed\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"verbose": {
			r: fileResult{events: []testapi.Event{
				{Type: "start", Name: "a"}, {Type: "console", Level: "warn", Text: "careful"}, {Type: "pass", Name: "a", Ms: 20},
				{Type: "ignore", Name: "b"}, {Type: "done"},
			}},
			verbose: true,
			want: "=== RUN   a\nconsole.warn: careful\n--- PASS: a (0.02s)\n--- SKIP: b (0.00s)\n" +
				"ok  \tsrc/a_test.ts\t0.250s\n",
			passed: true,
		},
		"no test matched": {
			r:      fileResult{events: []testapi.Event{{Type: "done"}}},
			want:   "ok  \tsrc/a_test.ts\t0.250s [no tests to run]\n",
			passed: true,
		},
		"a console error outside any test": {
			r:      fileResult{events: []testapi.Event{{Type: "console", Level: "error", Text: "at " + testOrigin + "/src/a.ts:1:1"}, {Type: "start", Name: "a"}, {Type: "pass", Name: "a"}, {Type: "done"}}},
			want:   "console.error: at src/a.ts:1:1\nok  \tsrc/a_test.ts\t0.250s\n",
			passed: true,
		},
		"uncaught": {
			r:    fileResult{events: []testapi.Event{{Type: "uncaught", Error: &testapi.Error{Message: "Uncaught boom"}}, {Type: "done"}}},
			want: "uncaught error, outside any test:\n    Uncaught boom\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"did not load": {
			r:    fileResult{events: []testapi.Event{{Type: "load", Error: &testapi.Error{Message: `Could not resolve "x"`}}, {Type: "done"}}},
			want: "the file did not load:\n    Could not resolve \"x\"\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"only": {
			r: fileResult{events: []testapi.Event{{Type: "start", Name: "a"}, {Type: "pass", Name: "a"}, {Type: "only"}, {Type: "done"}}},
			want: `a test has "only", so the others did not run; remove it before committing` + "\n" +
				"FAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"timed out in a test": {
			r:    fileResult{events: []testapi.Event{{Type: "start", Name: "a"}, {Type: "closed"}}, ended: "timed out after 1m0s"},
			want: "timed out after 1m0s\n    running a\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"timed out waiting for timers": {
			r: fileResult{events: []testapi.Event{
				{Type: "start", Name: "a"}, {Type: "pass", Name: "a"}, {Type: "timers", Count: 2}, {Type: "closed"},
			}, ended: "timed out after 1m0s"},
			want: "timed out after 1m0s\n    waiting for 2 timers the tests started; clear them, or give the test sanitizeOps: false\n" +
				"FAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"an error after done": {
			r: fileResult{events: []testapi.Event{
				{Type: "start", Name: "a"}, {Type: "pass", Name: "a"}, {Type: "done"},
				{Type: "uncaught", Error: &testapi.Error{Message: "Error: late"}}, {Type: "closed"},
			}},
			want: "uncaught error, outside any test:\n    Error: late\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"a pattern the browser does not read": {
			r: fileResult{events: []testapi.Event{
				{Type: "run", Error: &testapi.Error{Message: "SyntaxError: Invalid regular expression: /(?i)a/: Invalid group"}}, {Type: "done"},
			}},
			want: "-run: the browser does not read the pattern; use the syntax Go and JavaScript share:\n" +
				"    SyntaxError: Invalid regular expression: /(?i)a/: Invalid group\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"requests that failed": {
			r: fileResult{events: []testapi.Event{
				{Type: "start", Name: "a"}, {Type: "fail", Name: "a", Error: &testapi.Error{Message: "TypeError: Failed to fetch dynamically imported module: " + testOrigin + "/src/b.ts"}},
				{Type: "done"},
			}, requests: []string{testOrigin + "/src/b.ts: net::ERR_CONNECTION_RESET"}},
			want: "--- FAIL: a (0.00s)\n    TypeError: Failed to fetch dynamically imported module: " + testOrigin + "/src/b.ts\n" +
				"requests that failed in the browser:\n    src/b.ts: net::ERR_CONNECTION_RESET\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
		"requests that failed, of a file that passed": {
			r:      fileResult{events: []testapi.Event{{Type: "start", Name: "a"}, {Type: "pass", Name: "a"}, {Type: "done"}}, requests: []string{testOrigin + "/x: net::ERR_FAILED"}},
			want:   "ok  \tsrc/a_test.ts\t0.250s\n",
			passed: true,
		},
		"the page closed": {
			r:    fileResult{events: []testapi.Event{{Type: "start", Name: "a"}, {Type: "closed"}}},
			want: "the page closed before its tests ended\nFAIL\tsrc/a_test.ts\t0.250s\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tt.r.file, tt.r.elapsed = "src/a_test.ts", 250*time.Millisecond

			got, passed := report(tt.r, testOrigin, tt.verbose)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.passed, passed)
		})
	}
}

func TestErrorText(t *testing.T) {
	tests := map[string]struct {
		e    testapi.Error
		want string
	}{
		"no stack":                           {e: testapi.Error{Message: "Uncaught 1"}, want: "Uncaught 1"},
		"stack that begins with the message": {e: testapi.Error{Message: "Error: x", Stack: "Error: x\n    at f (" + testOrigin + "/src/a.ts:1:2)"}, want: "Error: x\n    at f (src/a.ts:1:2)"},
		"stack of another message":           {e: testapi.Error{Message: "Error: y", Stack: "Error: x\n    at f"}, want: "Error: y\nError: x\n    at f"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, errorText(tt.e, testOrigin))
		})
	}
}
