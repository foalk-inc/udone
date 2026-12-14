package build

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuietCode(t *testing.T) {
	// As esbuild prints a module; the page has delegated click.
	tests := map[string]struct {
		code     string
		expected bool
	}{
		"declares functions and values": {
			code:     "import { a } from \"./a.ts\";\nexport function f() {\n  return a;\n}\nexport const o = { n: 1, g: () => a };\nexport class C {\n}\n",
			expected: true,
		},
		"makes Solid's templates": {
			code:     "import { template as t } from \"@solidjs/web\";\nvar p = t(\"<p>\");\nexport const C = () => p();\n",
			expected: true,
		},
		"re-exports": {
			code:     "export { a } from \"./a.ts\";\nexport * from \"./b.ts\";\nexport * as c from \"./c.ts\";\n",
			expected: true,
		},
		"delegates events the page has delegated": {
			code:     "import { delegateEvents as d } from \"@solidjs/web\";\nexport const C = 1;\nd([\"click\"]);\n",
			expected: true,
		},
		"delegates an event the page has not": {
			code:     "import { delegateEvents as d } from \"@solidjs/web\";\nd([\"click\", \"input\"]);\n",
			expected: false,
		},
		"calls another package's template()": {
			code:     "import { template as t } from \"solid-js/web\";\nvar p = t(\"<p>\");\n",
			expected: false,
		},
		"calls another package's delegateEvents()": {
			code:     "import { delegateEvents as d } from \"solid-js/web\";\nd([\"click\"]);\n",
			expected: false,
		},
		"calls a function": {
			code:     "import { setup } from \"./setup.ts\";\nsetup();\n",
			expected: false,
		},
		"keeps a binding it imports, which its module may change": {
			code:     "import { a } from \"./a.ts\";\nexport const b = a;\n",
			expected: false,
		},
		"builds on a class it imports": {
			code:     "import { Base } from \"./base.ts\";\nexport class C extends Base {\n}\n",
			expected: false,
		},
		"imports a name esbuild knows as a global": {
			code:     "import { Map } from \"./map.ts\";\nexport const m = Map;\n",
			expected: false,
		},
		"writes a global": {
			code:     "window.app = 1;\n",
			expected: false,
		},
		"reads a property": {
			code:     "export const w = window.innerWidth;\n",
			expected: false,
		},
		"awaits": {
			code:     "export const a = await 1;\n",
			expected: false,
		},
		"starts an import()": {
			code:     "import(\"./a.ts\");\n",
			expected: false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code := withoutDelegated(tt.code, map[string]bool{"click": true})

			quiet := quietCode(code, knownGlobals(importedNames(code)))

			assert.Equal(t, tt.expected, quiet)
		})
	}
}

func TestKnownGlobals(t *testing.T) {
	tests := map[string]struct {
		names    []string
		expected map[string]bool
	}{
		"in one bundle": {
			names:    []string{"Map", "a", "window", "createSignal", "a"},
			expected: map[string]bool{"Map": true, "a": false, "window": true, "createSignal": false},
		},
		"a name that breaks the bundle": {
			names:    []string{"Map", "yield", "a"},
			expected: map[string]bool{"Map": true, "yield": false, "a": false},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			known := knownGlobals(tt.names)

			assert.Equal(t, tt.expected, known)
		})
	}
}
