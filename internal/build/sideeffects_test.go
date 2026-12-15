package build

import (
	"crypto/sha512"
	"encoding/base64"
	"os"
	"regexp"
	"testing"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// withoutDelegated drops a call of delegateEvents() for events the page has
// delegated, because Solid never forgets one: its set of delegated events
// only grows. This holds of the @solidjs/web that the Solid demo locks, whose
// file testdata has.
func TestDelegatedEvents_OnlyGrow(t *testing.T) {
	const file = "@solidjs/web@2.0.5/dist/web.js"
	record, err := importmap.Read("../../demos/solid/js.importmap.json")
	require.NoError(t, err)
	locked, ok := record.Production.Integrity[file]
	require.True(t, ok, "the demo locks another @solidjs/web: check that its delegated events only grow, and update testdata")
	source, err := os.ReadFile("testdata/" + file)
	require.NoError(t, err)
	sum := sha512.Sum384(source)
	require.Equal(t, locked, "sha384-"+base64.StdEncoding.EncodeToString(sum[:]), "testdata has the locked file")

	uses := regexp.MustCompile(`\bdelegatedEvents\b(\.\w+)?`).FindAllStringSubmatch(string(source), -1)
	require.NotEmpty(t, uses)
	for _, use := range uses {
		assert.Contains(t, []string{"", ".has", ".add", ".forEach"}, use[1], "only the declaration reads or adds to the set")
	}
}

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
		"makes Solid's templates, which its compiler marks pure": {
			code:     "import { template as t } from \"@solidjs/web\";\nvar p = /* @__PURE__ */ t(\"<p>\");\nexport const C = () => p();\n",
			expected: true,
		},
		"calls what it imports, unmarked": {
			code:     "import { template as t } from \"@solidjs/web\";\nvar p = t(\"<p>\");\nexport const C = () => p();\n",
			expected: false,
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
		"calls another package's delegateEvents()": {
			code:     "import { delegateEvents as d } from \"solid-js/web\";\nd([\"click\"]);\n",
			expected: false,
		},
		"calls a function": {
			code:     "import { setup } from \"./setup.ts\";\nsetup();\n",
			expected: false,
		},
		"reads the type of a binding it imports": {
			code:     "import { a } from \"./a.ts\";\nexport const kind = typeof a;\n",
			expected: false,
		},
		"imports a module for its side effects": {
			code:     "import \"./setup.ts\";\nexport const b = 1;\n",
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

			quiet := quietCode(code)

			assert.Equal(t, tt.expected, quiet)
		})
	}
}
