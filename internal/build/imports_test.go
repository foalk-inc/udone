package build

import (
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// markedSpecifier is specifier as the first pass of the bundle writes it.
func markedSpecifier(specifier string) string {
	return `"` + packageMark + specifier + `"`
}

func TestSharedNames(t *testing.T) {
	tests := map[string]struct {
		code     string
		expected map[string][]string
	}{
		"named imports": {
			code:     `import{useState as a}from` + markedSpecifier("react") + `;import{useState as b,StrictMode as c}from` + markedSpecifier("react") + `;`,
			expected: map[string][]string{"react": {"StrictMode", "useState"}},
		},
		"default imports": {
			code:     `import d from` + markedSpecifier("x") + `;import e,{a as f}from` + markedSpecifier("x") + `;`,
			expected: map[string][]string{"x": {"a", "default"}},
		},
		"imports to run": {
			code:     `import` + markedSpecifier("x") + `;import{a as b}from` + markedSpecifier("x") + `;`,
			expected: map[string][]string{"x": {"a"}},
		},
		"import()": {
			code:     `import{a as b}from` + markedSpecifier("x") + `;import(` + markedSpecifier("x") + `).then(f);`,
			expected: map[string][]string{"x": {"a"}},
		},
		"a namespace import": {
			code:     `import{a as b}from` + markedSpecifier("x") + `;import*as n from` + markedSpecifier("x") + `;import{c as d}from` + markedSpecifier("y") + `;`,
			expected: map[string][]string{"y": {"c"}},
		},
		"a re-export": {
			code:     `import{a as b}from` + markedSpecifier("x") + `;export{a}from` + markedSpecifier("x") + `;`,
			expected: map[string][]string{},
		},
		"a require": {
			code:     `import{a as b}from` + markedSpecifier("x") + `;require(` + markedSpecifier("x") + `);`,
			expected: map[string][]string{},
		},
		"a quoted name": {
			code:     `import{"a-b" as c}from` + markedSpecifier("x") + `;`,
			expected: map[string][]string{},
		},
		"a name that holds import": {
			code:     `import{importNode as a}from` + markedSpecifier("x") + `;`,
			expected: map[string][]string{},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.expected, sharedNames(tt.code))
		})
	}
}

func TestShareImports(t *testing.T) {
	options := api.BuildOptions{
		Platform: api.PlatformBrowser, Format: api.FormatESModule, Charset: api.CharsetUTF8,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true,
	}
	code := `import{useState as a}from` + markedSpecifier("react") + `;console.log(a(1));` +
		`import{useState as b,StrictMode as c}from` + markedSpecifier("react") + `;console.log(b(2),c);` +
		`import*as n from` + markedSpecifier("ns") + `;console.log(n);` +
		`import(` + markedSpecifier("lazy") + `);import"./style.css";` +
		`import j from"./データ.json"with{type:"json"};console.log(j);`

	shared, err := shareImports(code, options)

	require.NoError(t, err)
	assert.NotContains(t, shared, packageMark)
	assert.Equal(t, 1, strings.Count(shared, `from"react"`), "react is imported once")
	assert.Regexp(t, `import\{StrictMode as (\w+),useState as (\w+)\}from"react";import\*as \w+ from"ns";`, shared,
		"the packages run in the order they did")
	assert.Contains(t, shared, `import("lazy")`)
	assert.Contains(t, shared, `import"./style.css"`, "what is not a package's stays")
	assert.Regexp(t, `import \w+ from"\./データ\.json"with\{type:"json"\}`, shared)
}

func TestShareImports_NoPackages(t *testing.T) {
	code := `console.log(1);`

	shared, err := shareImports(code, api.BuildOptions{})

	require.NoError(t, err)
	assert.Equal(t, code, shared)
}
