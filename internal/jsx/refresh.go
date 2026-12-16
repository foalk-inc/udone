package jsx

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// React Fast Refresh, without Babel: esbuild prints every top-level statement
// of a module at the start of a line, so the components of a module, top-level
// functions with a capitalized name, can be found line by line. Each is
// registered with react-refresh's runtime, under the module's URL and its
// name, so that a new version of the module updates the components on the
// page instead of mounting new ones. The page's refresh script (see
// internal/dev) does the rest.

var (
	// function Name(, export function Name(, export default function Name(
	declared = regexp.MustCompile(`^(?:export (?:default )?)?(?:async )?function\*? ?([A-Z][\w$]*)\s*\(`)
	// const Name = (…) =>, = x =>, = function, = async …, = memo(…), = forwardRef(…)
	assignedFunction = regexp.MustCompile(`^(?:export )?(?:const|let|var) ([A-Z][\w$]*) = (?:\(|async\b|function\b|[\w$]+ =>|(?:React\.)?(?:memo|forwardRef)\()`)
	// export default (...) =>, export default async (...) =>, export default function(
	anonymousDefault = regexp.MustCompile(`^export default (?:async\b\s*)?(?:\(|function\s*\(|[\w$]+\s*=>|(?:React\.)?(?:memo|forwardRef)\()`)
	// A call of a hook: use(…), useState(…), React.useRef(…)
	hookCall = regexp.MustCompile(`\buse(?:[A-Z0-9][\w$]*)?\s*\(`)
)

// components are the names of the module's top-level components, as code,
// printed by esbuild, declares them.
func components(code string) (names []string, hasAnonymousDefault bool) {
	for line := range strings.Lines(code) {
		m := declared.FindStringSubmatch(line)
		if m == nil {
			m = assignedFunction.FindStringSubmatch(line)
		}
		if m != nil && !slices.Contains(names, m[1]) {
			names = append(names, m[1])
		} else if anonymousDefault.MatchString(line) {
			hasAnonymousDefault = true
		}
	}
	return names, hasAnonymousDefault
}

// signature is the hooks the module calls, in order. When it changes between
// two versions, the runtime mounts the module's components again rather than
// keep state that no longer matches their hooks. It is one for the whole
// module, so a hook of a component and a hook in a custom hook of the same
// module both count.
func signature(code string) string {
	var hooks []string
	for _, call := range hookCall.FindAllString(code, -1) {
		hooks = append(hooks, strings.TrimRight(call, " \t\n("))
	}
	return strings.Join(hooks, ",")
}

// refreshRuntime is react-refresh's runtime, which withRefresh imports.
const refreshRuntime = "react-refresh/runtime"

// withRefresh appends to code, a module compiled for React, the registration
// of its components with react-refresh's runtime. A module with none is left
// as it is, and so reloads the page when it changes. The runtime is a package
// like any other: the app's import map loads it in the page.
func withRefresh(code string) string {
	names, hasAnonymousDefault := components(code)
	if len(names) == 0 && !hasAnonymousDefault {
		return code
	}
	var b strings.Builder
	b.WriteString(code)
	fmt.Fprintf(&b, "import __udoneRuntime from %q;\n", refreshRuntime)
	fmt.Fprintf(&b, "const __udoneRefresh = globalThis.__udoneRefresh(__udoneRuntime, import.meta.url, %s);\n", quote(signature(code)))
	for _, name := range names {
		// typeof: a line of a multi-line string may look like a declaration.
		fmt.Fprintf(&b, "if (typeof %s !== \"undefined\") __udoneRefresh.register(%[1]s, %s);\n", name, quote(name))
	}
	b.WriteString("if (import.meta.hot) __udoneRefresh.accept(import.meta.hot);\n")
	return b.String()
}

// quote renders s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}
