package importmap

import (
	"errors"
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrict(t *testing.T) {
	tests := map[string]struct {
		source string
		want   bool
	}{
		"directive":              {source: `"use strict"; exports.a = 1;`, want: true},
		"single quotes":          {source: `'use strict'`, want: true},
		"after a license header": {source: "/**\n * @license x\n */\n\"use strict\";", want: true},
		"after line comments":    {source: "// a\n// b\n\"use strict\";", want: true},
		"after a hashbang":       {source: "#!/usr/bin/env node\n'use strict';", want: true},
		"none":                   {source: `exports.a = 1; "use strict";`, want: false},
		"empty":                  {source: ``, want: false},
		"unclosed comment":       {source: `/* "use strict"`, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, Strict([]byte(tt.source)))
		})
	}
}

// testModulesMap is a map of CommonJS files: strict ones, a sloppy one, and
// a strict one that requires the sloppy one, with their code.
func testModulesMap() (Map, map[string]string) {
	made := Map{
		Requires: map[string]map[string]string{
			"a@1.0.0/index.js":       {"./util": "a@1.0.0/util.js", "es": "es@1.0.0/index.mjs", "./data.json": "a@1.0.0/data.json"},
			"a@1.0.0/util.js":        {},
			"old@1.0.0/index.js":     {"a": "a@1.0.0/index.js"},
			"old@1.0.0/uses-old.js":  {"old": "old@1.0.0/index.js"},
			"old@1.0.0/style.css.js": {},
		},
	}
	sources := map[string]string{
		"a@1.0.0/index.js":       "/** @license */\n\"use strict\";\nexports.util = require(\"./util\");",
		"a@1.0.0/util.js":        `'use strict'; module.exports = 1;`,
		"old@1.0.0/index.js":     `module.exports = require("a");`,
		"old@1.0.0/uses-old.js":  `"use strict"; module.exports = require("old");`,
		"old@1.0.0/style.css.js": `"use strict";`,
	}
	return made, sources
}

func TestMap_Modules(t *testing.T) {
	made, sources := testModulesMap()

	got, err := made.Modules(func(file string) ([]byte, error) { return []byte(sources[file]), nil })

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"a@1.0.0/index.js": true, "a@1.0.0/util.js": true, "old@1.0.0/style.css.js": true}, got,
		"a file that is not strict, or requires one, runs through the loader")
}

func TestMap_Modules_Error(t *testing.T) {
	made, _ := testModulesMap()
	unreadable := errors.New("unreadable")

	_, err := made.Modules(func(string) ([]byte, error) { return nil, unreadable })

	assert.ErrorIs(t, err, unreadable)
}

func TestMap_Module(t *testing.T) {
	made, sources := testModulesMap()
	url := func(file string) string { return "/x/" + file }

	got, err := made.Module("a@1.0.0/index.js", []byte(sources["a@1.0.0/index.js"]), "development", url)

	require.NoError(t, err)
	first, _, _ := strings.Cut(got, "\n")
	assert.Equal(t, "function __udone_code(module, exports, require, process) {/** @license */", first,
		"the code starts on the first line, keeping its line numbers")
	for _, line := range []string{
		`import __udone_import_0 from "/x/a@1.0.0/data.json" with { type: "json" };`,
		`import { r as __udone_import_1 } from "/x/a@1.0.0/util.js";`,
		`import * as __udone_import_2 from "/x/es@1.0.0/index.mjs";`,
		`case "./data.json": return __udone_import_0;`,
		`case "./util": return __udone_import_1();`,
		`case "es": return __udone_import_2;`,
		`from " + "a@1.0.0/index.js");`,
		`{ env: { NODE_ENV: "development" } }`,
		"export function r() {",
	} {
		assert.Contains(t, got, line)
	}
	result := api.Transform(got, api.TransformOptions{Format: api.FormatESModule, LogLevel: api.LogLevelSilent})
	assert.Empty(t, result.Errors, "an ES module")
}

func TestMap_ModuleWrapper(t *testing.T) {
	made := Map{
		Imports:  map[string]string{"a": "a@1.0.0/index.js", "old": "old@1.0.0/index.js"},
		CommonJS: []string{"a", "old"},
		Exports:  map[string][]string{"a@1.0.0/index.js": {"util"}},
	}
	modules := map[string]bool{"a@1.0.0/index.js": true}
	url := func(file string) string { return "/x/" + file }
	tests := map[string]struct {
		specifier string
		want      []string
	}{
		"a module": {specifier: "a", want: []string{
			`import { r } from "/x/a@1.0.0/index.js";`, "const m = r();", `export { _0 as util };`,
		}},
		"through the loader": {specifier: "old", want: []string{
			`import { load } from "../cjs.js";`, `const m = await load("old@1.0.0/index.js");`,
		}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := made.ModuleWrapper(tt.specifier, modules, url)

			require.True(t, ok)
			for _, line := range tt.want {
				assert.Contains(t, got, line)
			}
		})
	}

	_, ok := made.ModuleWrapper("greet", modules, url)
	assert.False(t, ok, "only CommonJS specifiers have a wrapper")
}

func TestMap_Module_Hashbang(t *testing.T) {
	made := Map{Requires: map[string]map[string]string{"bin@1.0.0/index.js": {}}}

	got, err := made.Module("bin@1.0.0/index.js", []byte("#!/usr/bin/env node\n'use strict';"), "development", func(file string) string { return file })

	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(got, "function __udone_code(module, exports, require, process) {///usr/bin/env node\n'use strict';"))
	result := api.Transform(got, api.TransformOptions{Format: api.FormatESModule, LogLevel: api.LogLevelSilent})
	assert.Empty(t, result.Errors, "an ES module")
}
